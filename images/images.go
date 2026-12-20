package images

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/corona10/goimagehash"
	_ "golang.org/x/image/webp"
)

// Retrieves all files in given directory
func RetrieveFiles(directory string) ([]os.DirEntry, []os.DirEntry, error) {
	unfilteredFiles, err := os.ReadDir(directory)

	if err != nil {
		return unfilteredFiles, nil, fmt.Errorf("failed to retrieve the files in the directory -- %w ", err)
	}

	filteredFiles := FilterFiles(unfilteredFiles)
	return unfilteredFiles, filteredFiles, nil
}

// Filters out files with unsupported formats
func FilterFiles(unfilteredFiles []os.DirEntry) []os.DirEntry {
	var supportedFormats = []string{".jpg", ".jpeg", ".gif", ".webp", ".png"}
	filteredFiles := []os.DirEntry{}

	for _, file := range unfilteredFiles {
		fileFormat := filepath.Ext(file.Name())

		if slices.Contains(supportedFormats, strings.ToLower(fileFormat)) && !file.IsDir() {
			filteredFiles = append(filteredFiles, file)
		}
	}
	return filteredFiles
}

// Calculates perceputal hashes of given images
func RetrieveImageHashes(filteredFiles []os.DirEntry, directory string) (map[string]*goimagehash.ImageHash, map[string]string) {
	hashes := make(map[string]*goimagehash.ImageHash)
	failedImages := make(map[string]string)
	for _, file := range filteredFiles {
		fullPath := filepath.Join(directory, file.Name())
		openedFile, err := os.Open(fullPath)

		if err != nil {
			failedImages[fullPath] = err.Error()
		}

		decodedImage, _, err := image.Decode(openedFile)

		if err != nil {
			openedFile.Close()
			failedImages[fullPath] = err.Error()
		}

		hash, err := goimagehash.PerceptionHash(decodedImage)

		if err != nil {
			openedFile.Close()
			failedImages[fullPath] = err.Error()
		}

		hashes[fullPath] = hash
		openedFile.Close()
	}
	return hashes, failedImages
}

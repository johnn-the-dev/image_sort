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
	"sync"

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

// Creates Go routines and calls ProcessImage() to retrieve the hash concurrently
func RetrieveImageHashes(filteredFiles []os.DirEntry, directory string) (map[string]*goimagehash.ImageHash, map[string]string) {
	hashes := make(map[string]*goimagehash.ImageHash)
	failedImages := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup
	workerCount := 16
	jobs := make(chan string)

	for i := 0; i < workerCount; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for fullPath := range jobs {
				hash, err := ProcessImage(fullPath)

				if err != nil {
					mu.Lock()
					failedImages[fullPath] = err.Error()
					mu.Unlock()
					continue
				}

				mu.Lock()
				hashes[fullPath] = hash
				mu.Unlock()
			}
		}()
	}

	for _, file := range filteredFiles {
		fullPath := filepath.Join(directory, file.Name())
		jobs <- fullPath
	}

	close(jobs)
	wg.Wait()
	return hashes, failedImages
}

// Decodes an image and returns a perceptual hash
func ProcessImage(fullPath string) (*goimagehash.ImageHash, error) {
	openedFile, err := os.Open(fullPath)

	if err != nil {
		return nil, err
	}

	defer openedFile.Close()
	decodedImage, _, err := image.Decode(openedFile)

	if err != nil {
		return nil, err
	}

	hash, err := goimagehash.PerceptionHash(decodedImage)

	if err != nil {
		return nil, err
	}

	return hash, nil
}

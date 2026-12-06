package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/corona10/goimagehash"
	_ "golang.org/x/image/webp"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("No directory provided")
	}

	//retrieves the directory, files inside of it, and filters them
	var directory string = os.Args[1]

	//printing the directory for testing
	fmt.Println(directory)

	files, err := retrieveFiles(directory)

	//early exit if retreiving files fails
	if err != nil {
		log.Fatal(err)
	}

	//printing filtered files for testing
	fmt.Println("Filtered files: ")
	for i, file := range files {
		fmt.Printf("%d, %s\n", i, file)
	}

	hashes, err := retrieveImageHashes(files, directory)

	if err != nil {
		log.Fatal(err)
	}

	//printing hashes and files for testing
	fmt.Println("Hashes and images: ")
	for image, hash := range hashes {
		fmt.Printf("image: %s, hash: %v\n", image, hash.GetHash())
	}

}

// reads files in given directory, calls for the filterFiles function which filters files for only those we support
// and then returns a list of support files in the directory
func retrieveFiles(directory string) ([]os.DirEntry, error) {
	files, err := os.ReadDir(directory)

	//if cannot retrieve files from directory return early with an error
	if err != nil {
		return files, err
	}
	//printing unflitered files for testing
	fmt.Println("Unfiltered files: ")
	for i, file := range files {
		fmt.Printf("%d, %s\n", i, file)
	}

	//filter files to contain only supported formats
	filteredFiles := filterFiles(files)

	return filteredFiles, nil

}

// filters files for only the ones we support
func filterFiles(files []os.DirEntry) []os.DirEntry {
	var supportedFormats = []string{".jpg", ".jpeg", ".gif", ".webp", ".png"}
	filteredFiles := []os.DirEntry{}

	for _, file := range files {
		fileFormat := filepath.Ext(file.Name())

		//we keep once that are supported and not directories
		if slices.Contains(supportedFormats, strings.ToLower(fileFormat)) && !file.IsDir() {
			filteredFiles = append(filteredFiles, file)
		}
	}
	return filteredFiles
}

// goes through each file, opens it, decodes it, and creates a perceptual hash which is returned in a map with the file it belongs to
func retrieveImageHashes(files []os.DirEntry, directory string) (map[string]*goimagehash.ImageHash, error) {
	hashes := make(map[string]*goimagehash.ImageHash)
	for _, file := range files {
		fullPath := filepath.Join(directory, file.Name())
		openedFile, err := os.Open(fullPath)

		if err != nil {
			return hashes, err
		}

		decodedImage, _, err := image.Decode(openedFile)

		if err != nil {
			openedFile.Close()
			return hashes, err
		}

		hash, err := goimagehash.PerceptionHash(decodedImage)

		if err != nil {
			openedFile.Close()
			return hashes, err
		}

		hashes[fullPath] = hash
		openedFile.Close()
	}
	return hashes, nil
}

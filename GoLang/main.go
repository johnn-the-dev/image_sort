package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("No directory provided")
	}

	//retrieves the directory, files inside of it, and filters them
	var directory string = os.Args[1]
	files, err := retrieveFiles(directory)

	//early exit if retreiving files fails
	if err != nil {
		log.Fatal(err)
	}

	//printing the directory for testing
	fmt.Println(directory)

	//printing filtered files for testing
	fmt.Println("Filtered files: ")
	for i, file := range files {
		fmt.Printf("%d, %s\n", i, file)
	}

}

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

func filterFiles(files []os.DirEntry) []os.DirEntry {
	var aFormats = []string{".jpg", ".jpeg", ".gif", ".webp", ".png"}
	filteredFiles := []os.DirEntry{}

	for _, file := range files {
		fileFormat := filepath.Ext(file.Name())

		//we keep once that are supported and not directories
		if slices.Contains(aFormats, strings.ToLower(fileFormat)) && !file.IsDir() {
			filteredFiles = append(filteredFiles, file)
		}
	}
	return filteredFiles
}

package main

import (
	"encoding/json"
	"errors"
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
	"time"

	"github.com/corona10/goimagehash"
	_ "golang.org/x/image/webp"
)

const resultFileName string = "result.json"

type Performance struct {
	StartTime     time.Time          `json:"start_time"`
	EndTime       time.Time          `json:"end_time"`
	TotalRuntime  float64            `json:"total_runtime_ms"`
	StageRuntimes map[string]float64 `json:"stage_runtimes_ms"`
}

type Node struct {
	Hash     *goimagehash.ImageHash `json:"hash"`
	Paths    []string               `json:"paths"`
	Children map[int]*Node          `json:"children"`
}

type Result struct {
	Directory       string      `json:"directory"`
	UnfilteredFiles int         `json:"unfiltered_files"`
	FilteredFiles   int         `json:"filtered_files"`
	RetrievedHashes int         `json:"retrieved_hashes"`
	Performance     Performance `json:"performance"`
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("No directory provided")
	}

	//program timer
	var programStart = time.Now()
	stageRuntimes := make(map[string]float64)

	var directory string = os.Args[1]

	//filtering stage timer
	var filteringStageStart = time.Now()

	//retrieve unfiltered and filtered files
	unfliteredFiles, filteredFiles, err := retrieveFiles(directory)

	stageRuntimes["file_retrieval"] = float64(time.Since(filteringStageStart).Nanoseconds()) / 1e6

	//early exit if retreiving files fails
	if err != nil {
		log.Fatal(err)
	}

	//hashing stage timer
	var hashingStageStart = time.Now()

	//retrieves the hashes of images, hashes is a map of image path: hash
	hashes, err := retrieveImageHashes(filteredFiles, directory)

	stageRuntimes["hash_creation"] = float64(time.Since(hashingStageStart).Nanoseconds()) / 1e6

	if err != nil {
		log.Fatal(err)
	}

	//bk tree stage timer
	var treeStageStart = time.Now()

	//compare hashes and create a bk tree
	root, err := compareHashes(hashes)

	stageRuntimes["tree_creation"] = float64(time.Since(treeStageStart).Nanoseconds()) / 1e6

	if err != nil {
		log.Fatal(err)
	}

	//placeholder for now
	fmt.Println("End of File: ", root)

	programEnd := time.Now()
	totalDuration := float64(programEnd.Sub(programStart).Nanoseconds()) / 1e6

	performance := createPerformanceStruct(programStart, programEnd, totalDuration, stageRuntimes)

	result := createResult(directory, unfliteredFiles, filteredFiles, hashes, performance)
	jsonData, err := formatResultToJson(result)

	if err != nil {
		log.Fatal(err)
	}

	err = WriteToFile(jsonData, resultFileName)

	if err != nil {
		log.Fatal(err)
	}

}

// reads files in given directory, calls for the filterFiles function which filters files for only those we support
// and then returns a list of support files in the directory
func retrieveFiles(directory string) ([]os.DirEntry, []os.DirEntry, error) {
	unfilteredFiles, err := os.ReadDir(directory)

	//if cannot retrieve files from directory return early with an error
	if err != nil {
		return unfilteredFiles, nil, errors.New("func retrieveFiles Error: Failed to retrieve files from the directory.")
	}

	//filter files to contain only supported formats
	filteredFiles := filterFiles(unfilteredFiles)

	return unfilteredFiles, filteredFiles, nil

}

// filters files for only the ones we support
func filterFiles(unfilteredFiles []os.DirEntry) []os.DirEntry {
	var supportedFormats = []string{".jpg", ".jpeg", ".gif", ".webp", ".png"}
	filteredFiles := []os.DirEntry{}

	for _, file := range unfilteredFiles {
		fileFormat := filepath.Ext(file.Name())

		//we keep once that are supported and not directories
		if slices.Contains(supportedFormats, strings.ToLower(fileFormat)) && !file.IsDir() {
			filteredFiles = append(filteredFiles, file)
		}
	}
	return filteredFiles
}

// goes through each file, opens it, decodes it, and creates a perceptual hash which is returned in a map with the file it belongs to
func retrieveImageHashes(filteredFiles []os.DirEntry, directory string) (map[string]*goimagehash.ImageHash, error) {
	hashes := make(map[string]*goimagehash.ImageHash)
	for _, file := range filteredFiles {
		fullPath := filepath.Join(directory, file.Name())
		openedFile, err := os.Open(fullPath)

		if err != nil {
			return hashes, errors.New("func retrieveImageHashes Error: Failed to open an image.")
		}

		decodedImage, _, err := image.Decode(openedFile)

		if err != nil {
			openedFile.Close()
			return hashes, errors.New("func retrieveImageHashes Error: Failed decoding an image.")
		}

		hash, err := goimagehash.PerceptionHash(decodedImage)

		if err != nil {
			openedFile.Close()
			return hashes, errors.New("func retrieveImageHashes Error: Failed to calculate a hash.")
		}

		hashes[fullPath] = hash
		openedFile.Close()
	}
	return hashes, nil
}

// creates a bk tree based on distances (similarity) of hashes
func compareHashes(hashes map[string]*goimagehash.ImageHash) (*Node, error) {
	var root *Node
	for path, hash := range hashes {
		//create the root node
		if root == nil {
			root = &Node{
				Hash:     hash,
				Paths:    []string{path},
				Children: make(map[int]*Node),
			}
			continue
		}
		current := root

		for {
			distance, err := current.Hash.Distance(hash)

			if err != nil {
				return root, errors.New("func compareHashes Error: Failed to calculate distance of hashes.")
			}

			if distance == 0 {
				current.Paths = append(current.Paths, path)
				break
			}

			child, exists := current.Children[distance]
			if exists {
				current = child
			} else {
				//otherwise we create a node at it's distance from the current node
				current.Children[distance] = &Node{
					Hash:     hash,
					Paths:    []string{path},
					Children: make(map[int]*Node),
				}
				break

			}
		}
	}
	return root, nil
}

func createPerformanceStruct(programStart time.Time, programEnd time.Time, totalDuration float64, stageRuntimes map[string]float64) Performance {

	return Performance{
		StartTime:     programStart,
		EndTime:       programEnd,
		TotalRuntime:  totalDuration,
		StageRuntimes: stageRuntimes,
	}
}

func createResult(directory string, unfilteredFiles []os.DirEntry, filteredFiles []os.DirEntry, hashes map[string]*goimagehash.ImageHash, Performance Performance) Result {
	//amount of unfiltered files
	foundFiles := len(unfilteredFiles)

	//amount of filtered files
	filesAfterFiltering := len(filteredFiles)

	//amount of hashes, useful for comparison with filtered files if hash creation fails
	retrievedHashes := len(hashes)

	result := Result{
		Directory:       directory,
		UnfilteredFiles: foundFiles,
		FilteredFiles:   filesAfterFiltering,
		RetrievedHashes: retrievedHashes,
		Performance:     Performance,
	}

	return result
}

// output results to json, for both dry run and full run
func formatResultToJson(data Result) ([]byte, error) {
	jsonData, err := json.MarshalIndent(data, "", "	")

	if err != nil {
		return nil, errors.New("func outputResultsToJson Error: Failed to format data")
	}

	return jsonData, nil
}

func WriteToFile(jsonData []byte, fileName string) error {
	err := os.WriteFile(fileName, jsonData, 0644)

	if err != nil {
		return errors.New("func WriteToFile Error: Failed to write results into file.")
	}
	return nil
}

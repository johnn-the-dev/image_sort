package main

import (
	"image-sorter/bktree"
	"image-sorter/filehandler"
	"image-sorter/images"
	"image-sorter/report"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"
	"time"

	_ "golang.org/x/image/webp"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("No directory provided")
	}

	//dryrun configuration
	dryRun := len(os.Args) == 3 && os.Args[2] == "dryrun"

	//program timer
	var programStart = time.Now()
	stageRuntimes := make(map[string]float64)

	var directory string = os.Args[1]

	//filtering stage timer
	var filteringStageStart = time.Now()

	unfliteredFiles, filteredFiles, err := images.RetrieveFiles(directory)

	stageRuntimes["file_retrieval"] = float64(time.Since(filteringStageStart).Nanoseconds()) / 1e6

	if err != nil {
		log.Fatal(err)
	}

	//hashing stage timer
	var hashingStageStart = time.Now()

	hashes, failedImages := images.RetrieveImageHashes(filteredFiles, directory)
	totalFailedImages := len(failedImages)
	stageRuntimes["hash_creation"] = float64(time.Since(hashingStageStart).Nanoseconds()) / 1e6

	//bk tree stage timer
	var treeStageStart = time.Now()

	root, err := bktree.CompareHashes(hashes)

	stageRuntimes["tree_creation"] = float64(time.Since(treeStageStart).Nanoseconds()) / 1e6

	if err != nil {
		log.Fatal(err)
	}

	//bk tree stage timer
	var searchingStageStart = time.Now()

	connections := make(map[string][]string)
	for path, hash := range hashes {
		matches, err := bktree.Search(root, hash, bktree.Threshold)

		if err != nil {
			log.Fatal(err)
		}

		for _, matchedPath := range matches {
			if matchedPath != path {
				connections[path] = append(connections[path], matchedPath)
			}
		}
	}

	stageRuntimes["searching_stage"] = float64(time.Since(searchingStageStart).Nanoseconds()) / 1e6

	//grouping stage timer
	var groupingStageStart = time.Now()

	groups := bktree.Grouping(connections)
	totalGroups := len(groups)

	stageRuntimes["grouping_images"] = float64(time.Since(groupingStageStart).Nanoseconds()) / 1e6

	//moving stage timer
	var movingStageStart = time.Now()

	if !dryRun {
		err = bktree.MoveGroups(groups, directory)

		if err != nil {
			log.Fatal(err)
		}
	}

	stageRuntimes["moving_images"] = float64(time.Since(movingStageStart).Nanoseconds()) / 1e6

	//end of program
	programEnd := time.Now()
	totalDuration := float64(programEnd.Sub(programStart).Nanoseconds()) / 1e6

	//exporting results to json
	performance := report.CreatePerformanceStruct(programStart, programEnd, totalDuration, stageRuntimes)
	result := report.CreateResult(dryRun, directory, unfliteredFiles, filteredFiles, hashes, totalGroups, totalFailedImages, failedImages, performance)
	jsonData, err := report.FormatResultToJson(result)

	if err != nil {
		log.Fatal(err)
	}

	//write result
	err = filehandler.WriteToFile(jsonData, filehandler.ResultFileName)

	if err != nil {
		log.Fatal(err)
	}

}

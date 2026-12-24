package report

import (
	"encoding/json"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"time"

	"github.com/corona10/goimagehash"
	_ "golang.org/x/image/webp"
)

// A struct for measuring performance of image sorting
type Performance struct {
	StartTime     time.Time          `json:"start_time"`
	EndTime       time.Time          `json:"end_time"`
	TotalRuntime  float64            `json:"total_runtime_ms"`
	StageRuntimes map[string]float64 `json:"stage_runtimes_ms"`
}

// A struct for exporting the final result
type Result struct {
	DryRun            bool              `json:"dry_run"`
	Directory         string            `json:"directory"`
	UnfilteredFiles   int               `json:"unfiltered_files"`
	FilteredFiles     int               `json:"filtered_files"`
	RetrievedHashes   int               `json:"retrieved_hashes"`
	TotalGroups       int               `json:"total_groups"`
	TotalFailedImages int               `json:"total_failed_images"`
	FailedImages      map[string]string `json:"failed_files"`
	Performance       Performance       `json:"performance"`
}

// Creates the performance struct
func CreatePerformanceStruct(programStart time.Time, programEnd time.Time, totalDuration float64, stageRuntimes map[string]float64) Performance {
	return Performance{
		StartTime:     programStart,
		EndTime:       programEnd,
		TotalRuntime:  totalDuration,
		StageRuntimes: stageRuntimes,
	}
}

// Creates the final result
func CreateResult(dryRun bool, directory string, unfilteredFiles []os.DirEntry, filteredFiles []os.DirEntry, hashes map[string]*goimagehash.ImageHash, totalGroups int,
	totalFailedImages int, failedImages map[string]string, Performance Performance) Result {

	//amount of unfiltered files
	foundFiles := len(unfilteredFiles)

	//amount of filtered files
	filesAfterFiltering := len(filteredFiles)

	//amount of hashes, useful for comparison with filtered files if hash creation fails
	retrievedHashes := len(hashes)

	result := Result{
		DryRun:            dryRun,
		Directory:         directory,
		UnfilteredFiles:   foundFiles,
		FilteredFiles:     filesAfterFiltering,
		RetrievedHashes:   retrievedHashes,
		TotalGroups:       totalGroups,
		TotalFailedImages: totalFailedImages,
		FailedImages:      failedImages,
		Performance:       Performance,
	}

	return result
}

// Formats the final result into the json format
func FormatResultToJson(data Result) ([]byte, error) {
	jsonData, err := json.MarshalIndent(data, "", "	")

	if err != nil {
		return nil, fmt.Errorf("failed to format the final result -- %w ", err)
	}

	return jsonData, nil
}

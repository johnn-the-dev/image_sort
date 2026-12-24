package tests

import (
	"encoding/json"
	"image-sorter/report"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/corona10/goimagehash"
	_ "golang.org/x/image/webp"
)

func TestCreatePerformanceStruct(t *testing.T) {
	programStart := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	programEnd := programStart.Add(time.Second)
	stageRuntimes := make(map[string]float64)
	stageRuntimes["first"] = 111.1111
	stageRuntimes["second"] = 222.1111
	stageRuntimes["third"] = 333.1111
	totalDuration := 1000.0000

	performance := report.CreatePerformanceStruct(programStart, programEnd, totalDuration, stageRuntimes)

	if !performance.StartTime.Equal(programStart) {
		t.Errorf("start time = %v, want %v", performance.StartTime, programStart)
	}

	if !performance.EndTime.Equal(programEnd) {
		t.Errorf("end time = %v, want %v", performance.EndTime, programEnd)
	}

	if performance.TotalRuntime != totalDuration {
		t.Errorf("total runtime = %v, want %v", performance.TotalRuntime, totalDuration)
	}

	if !maps.Equal(performance.StageRuntimes, stageRuntimes) {
		t.Errorf("stage runtimes = %v, want %v", performance.StageRuntimes, stageRuntimes)
	}
}

func TestCreateResult(t *testing.T) {
	dryRun := false
	directory := filepath.Join("..", "testdata")
	unfilteredFiles := make([]os.DirEntry, 14)
	filteredFiles := make([]os.DirEntry, 12)
	hashes := map[string]*goimagehash.ImageHash{
		"a.jpg": goimagehash.NewImageHash(0, goimagehash.PHash),
	}
	totalGroups := 2
	totalFailedImages := 3
	failedImages := map[string]string{
		"b.jpg": "decoding failed",
		"c.jpg": "unsupported format",
		"d.jpg": "failed to open file",
	}

	programStart := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	programEnd := programStart.Add(time.Second)
	totalDuration := 1000.0000
	stageRuntimes := make(map[string]float64)
	stageRuntimes["first"] = 111.1111
	stageRuntimes["second"] = 222.1111
	stageRuntimes["third"] = 333.1111

	performance := report.Performance{
		StartTime:     programStart,
		EndTime:       programEnd,
		TotalRuntime:  totalDuration,
		StageRuntimes: stageRuntimes,
	}

	report := report.CreateResult(dryRun, directory, unfilteredFiles, filteredFiles, hashes, totalGroups, totalFailedImages, failedImages, performance)

	if report.Directory != directory {
		t.Errorf("report directory = %v, want %v", report.Directory, directory)
	}

	if report.UnfilteredFiles != len(unfilteredFiles) {
		t.Errorf("unfiltered file count = %v, want %v", report.UnfilteredFiles, len(unfilteredFiles))
	}

	if report.FilteredFiles != len(filteredFiles) {
		t.Errorf("filtered file count = %v, want %v", report.FilteredFiles, len(filteredFiles))
	}

	if report.RetrievedHashes != len(hashes) {
		t.Errorf("retrieved hash count = %v, want %v", report.RetrievedHashes, len(hashes))
	}

	if report.TotalGroups != totalGroups {
		t.Errorf("total groups = %d, want %d", report.TotalGroups, totalGroups)
	}

	if report.TotalFailedImages != totalFailedImages {
		t.Errorf("total failed images = %d, want %d", report.TotalFailedImages, totalFailedImages)
	}

	if len(report.FailedImages) != len(failedImages) {
		t.Errorf("failed image entries = %d, want %d", len(report.FailedImages), len(failedImages))
	}

	if !report.Performance.StartTime.Equal(programStart) {
		t.Errorf("start time = %v, want %v", report.Performance.StartTime, programStart)
	}

	if !report.Performance.EndTime.Equal(programEnd) {
		t.Errorf("end time = %v, want %v", report.Performance.EndTime, programEnd)
	}

	if report.Performance.TotalRuntime != totalDuration {
		t.Errorf("total runtime = %v, want %v", report.Performance.TotalRuntime, totalDuration)
	}

	if !maps.Equal(report.Performance.StageRuntimes, stageRuntimes) {
		t.Errorf("stage runtimes = %v, want %v", report.Performance.StageRuntimes, stageRuntimes)
	}
}

func TestFormatResultToJson(t *testing.T) {
	result := report.Result{
		Directory:     "testdata",
		FilteredFiles: 12,
	}

	jsonData, err := report.FormatResultToJson(result)

	if err != nil {
		t.Errorf("format report as JSON: %v", err)
	}

	if !json.Valid(jsonData) {
		t.Errorf("report contains invalid JSON: %q", jsonData)
	}

	var decoded map[string]any
	err = json.Unmarshal(jsonData, &decoded)

	if err != nil {
		t.Fatalf("decode report JSON")
	}

	if decoded["directory"] != "testdata" {
		t.Errorf("report JSON field %q = %#v, want %q", "directory", decoded["directory"], "testdata")
	}

	if decoded["filtered_files"] != float64(12) {
		t.Errorf("report JSON field %q = %#v, want 12", "filtered_files", decoded["filtered_files"])
	}
}

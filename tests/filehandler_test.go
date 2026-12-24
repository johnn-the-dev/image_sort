package tests

import (
	"bytes"
	"image-sorter/filehandler"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteToFile(t *testing.T) {
	fileName := filepath.Join(t.TempDir(), filehandler.ResultFileName)
	data := []byte(`{"total_groups": 5}`)

	err := filehandler.WriteToFile(data, fileName)

	if err != nil {
		t.Fatalf("write result file %q: %v", fileName, err)
	}

	writtenData, err := os.ReadFile(fileName)

	if err != nil {
		t.Fatalf("read result file %q: %v", fileName, err)
	}

	if !bytes.Equal(data, writtenData) {
		t.Errorf("result file contents differ from the input data")
	}
}

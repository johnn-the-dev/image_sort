package filehandler

import (
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"

	_ "golang.org/x/image/webp"
)

// A constant variable for the result file, for now hardcoded
const ResultFileName string = "result.json"

// Writes the final result into a json file with read/write privilages
func WriteToFile(jsonData []byte, fileName string) error {
	err := os.WriteFile(fileName, jsonData, 0644)

	if err != nil {
		return fmt.Errorf("failed to create the final result file -- %w ", err)
	}
	return nil
}

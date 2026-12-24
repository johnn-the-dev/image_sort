package tests

import (
	"image-sorter/bktree"
	"image-sorter/images"
	"os"
	"path/filepath"
	"testing"
)

func TestRetrieveFiles(t *testing.T) {
	directory := filepath.Join("..", "testdata")

	unfliteredFiles, filteredFiles, err := images.RetrieveFiles(directory)

	if err != nil {
		t.Fatalf("retrieve files from %q: %v", directory, err)
	}

	if len(unfliteredFiles) != 15 {
		t.Errorf("unfiltered file count = %d, want 15", len(unfliteredFiles))
	}

	if len(filteredFiles) != 13 {
		t.Errorf("filtered file count = %d, want 13", len(filteredFiles))
	}
}

func TestRetrieveInvalidDirectory(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "nonexistent")

	unfliteredFiles, filteredFiles, err := images.RetrieveFiles(directory)

	if unfliteredFiles != nil || filteredFiles != nil {
		t.Errorf("file lists for %q: unfiltered = %#v, filtered = %#v, want both nil", directory, unfliteredFiles, filteredFiles)
	}

	if err == nil {
		t.Fatalf("retrieving files from %q returned no error, want an error for a nonexistent directory", directory)
	}
}

func TestProcessImage(t *testing.T) {
	fullPath := filepath.Join("..", "testdata", "city.jpg")
	hash, err := images.ProcessImage(fullPath)

	if err != nil {
		t.Fatalf("process image %q: %v", fullPath, err)
	}

	if hash == nil {
		t.Errorf("hash for %q is nil, want a hash", fullPath)
	}
}

func TestProcessCorruptedImage(t *testing.T) {
	fullPath := filepath.Join("..", "testdata", "corruptedFile.webp")
	_, err := os.Stat(fullPath)

	if err != nil {
		t.Fatalf("check corrupt image fixture %q: %v", fullPath, err)
	}

	hash, err := images.ProcessImage(fullPath)

	if err == nil {
		t.Fatalf("processing %q returned no error, want an error for a corrupt image", fullPath)
	}

	if hash != nil {
		t.Errorf("hash for corrupt image %q = %v, want nil", fullPath, hash)
	}
}

func TestDuplicateImages(t *testing.T) {
	firstImagePath := filepath.Join("..", "testdata", "coffeeCup.jpg")
	secondImagePath := filepath.Join("..", "testdata", "coffeeCupCopy.jpg")

	firstHash, err := images.ProcessImage(firstImagePath)

	if err != nil {
		t.Fatalf("process image %q: %v", firstImagePath, err)
	}

	secondHash, err := images.ProcessImage(secondImagePath)

	if err != nil {
		t.Fatalf("process image %q: %v", secondImagePath, err)
	}

	distance, err := firstHash.Distance(secondHash)

	if err != nil {
		t.Fatalf("hash distance between %q and %q: %v", firstImagePath, secondImagePath, err)
	}

	if distance != 0 {
		t.Errorf("hash distance between %q and %q = %d, want 0", firstImagePath, secondImagePath, distance)
	}
}

func TestNonidenticalImages(t *testing.T) {
	firstImagePath := filepath.Join("..", "testdata", "coffeeCup.jpg")
	secondImagePath := filepath.Join("..", "testdata", "catOnBed.jpg")

	firstHash, err := images.ProcessImage(firstImagePath)

	if err != nil {
		t.Fatalf("process image %q: %v", firstImagePath, err)
	}

	secondHash, err := images.ProcessImage(secondImagePath)

	if err != nil {
		t.Fatalf("process image %q: %v", secondImagePath, err)
	}

	distance, err := firstHash.Distance(secondHash)

	if err != nil {
		t.Fatalf("hash distance between %q and %q: %v", firstImagePath, secondImagePath, err)
	}

	if distance == 0 {
		t.Errorf("hash distance between %q and %q = %d, want a nonzero distance", firstImagePath, secondImagePath, distance)
	}

	if distance <= bktree.Threshold {
		t.Errorf("hash distance between the two images is at or below the similarity threshold")
	}

}

func TestRetrieveImageHashes(t *testing.T) {
	directory := filepath.Join("..", "testdata")
	unfilteredFiles, filteredFiles, err := images.RetrieveFiles(directory)

	if err != nil {
		t.Fatalf("retrieve files from the test fixture directory")
	}

	if len(unfilteredFiles) != 15 {
		t.Errorf("unfiltered file count differs from the expected 15")
	}

	if len(filteredFiles) != 13 {
		t.Errorf("filtered file count differs from the expected 13")
	}

	corruptedImage := filepath.Join("..", "testdata", "corruptedFile.webp")
	hashes, failedImages := images.RetrieveImageHashes(filteredFiles, directory)

	if len(failedImages) != 1 {
		t.Errorf("failed image count = %v, want %v", len(failedImages), 1)
	}

	_, exists := failedImages[corruptedImage]
	if !exists {
		t.Errorf("failed image list is missing %q", corruptedImage)
	}

	_, exists = hashes[corruptedImage]
	if exists {
		t.Errorf("hashes include the corrupt image, want it excluded")
	}

	if len(hashes) != 12 {
		t.Errorf("retrieved hash count differs from the expected 12")
	}

}

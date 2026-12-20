# Image Sorter

A command-line application written in Go that detects and groups
visually similar images using perceptual hashing and BK-tree
similarity searching.

## Features

- Automatic image discovery and filtering
- Support for JPG, JPEG, PNG, GIF and WebP
- Perceptual hash generation (pHash)
- BK-tree-based similarity searching
- Graph-based grouping of similar images
- Automatic organization into group directories
- JSON reports containing execution times and failed images
- Error handling and logging

## Usage

Clone the repository and install the dependencies:

```bash
go mod download
```

Run the application:

```bash
go run . "path/to/images"
```

Alternatively, compile the executable:

```bash
go build -o image-sorter
```

The application moves similar images into separate group directories
and generates a `result.json` report.

> **Warning:** The application moves original files. Use a copy
> of your image collection when testing.

## How It Works

1. Scan the specified directory for supported images.
2. Decode images and calculate perceptual hashes.
3. Construct a BK-tree using Hamming distances.
4. Search the tree for hashes within the similarity threshold.
5. Construct a graph of similar images.
6. Find connected components to create image groups.
7. Move grouped images into separate directories.
8. Generate a JSON report with results and performance metrics.

The default Hamming distance threshold is 10.

## Project Structure

```text
image-sorter/
├── bktree/
│   └── bktree.go        # BK-tree, similarity searching and grouping
├── filehandler/
│   └── filehandler.go   # File movement and output
├── images/
│   └── images.go        # Image filtering, decoding and hashing
├── report/
│   └── report.go        # Result and performance reporting
├── main.go                # Application entry point
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

## Performance

The Go implementation was benchmarked against a Python
implementation using brute-force similarity comparisons.

Dataset: 588 images.

| Stage                      |           Go |       Python |
| -------------------------- | -----------: | -----------: |
| File retrieval and hashing | 22,732.59 ms | 16,546.84 ms |
| Searching and grouping     |      7.62 ms |    130.76 ms |
| Moving images              |     23.13 ms |     27.15 ms |
| Total runtime              |      22.76 s |      16.71 s |
| Groups found               |           45 |           44 |

The Go implementation achieved approximately 17x faster similarity
searching and grouping in this benchmark. However, image decoding
and hashing dominated the total execution time, resulting in a
faster overall runtime for the Python implementation.

These results represent a single benchmark run. The implementations
use different hashing libraries and produce slightly different
grouping results.

## Current Limitations

- Non-recursive directory scanning
- Only the first frame of animated GIFs is analyzed
- Sequential image decoding and hashing
- Images are grouped transitively rather than requiring every image
  within a group to satisfy the similarity threshold

## Planned Improvements

- Automated unit and integration tests
- Concurrent image processing using worker pools
- Ranking grouped images by resolution
- Dry-run mode
- HTTP API
- Web interface
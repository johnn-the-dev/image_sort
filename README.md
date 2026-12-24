# Image Sorter

A command-line application written in Go that detects and groups
visually similar images using perceptual hashing and BK-tree
similarity searching.

## Features

- Automatic image discovery and filtering
- Support for JPG, JPEG, PNG, GIF and WebP
- Concurrent image decoding and perceptual hash generation (pHash) using 16 workers
- BK-tree-based similarity searching
- Graph-based grouping of similar images
- Dry-run mode for analyzing images before moving them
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

To group images and write a report while leaving the image files in place,
pass the exact positional argument `dryrun` after the directory path.

```bash
go run . "path/to/images" dryrun
```

Dry-run mode writes or replaces `result.json` in the current working
directory and sets `dry_run` to `true` in the report.

## How It Works

1. Scan the specified directory for supported images.
2. Decode images and calculate perceptual hashes concurrently using a worker pool.
3. Construct a BK-tree using Hamming distances.
4. Search the tree for hashes within the similarity threshold.
5. Construct a graph of similar images.
6. Find connected components to create image groups.
7. Move grouped images into separate directories during a normal run.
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
├── testdata/              # Test fixtures
├── tests/                 # Go tests
├── main.go                # Application entry point
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

## Performance

The Go implementation was benchmarked before and after adding concurrency,
alongside a Python implementation using brute-force similarity comparisons.

Dataset: 588 images.

| Stage                      | Go (sequential) | Go (16 workers) |       Python |
| -------------------------- | --------------: | --------------: | -----------: |
| File retrieval and hashing |    22,732.59 ms |     4,021.95 ms | 16,546.84 ms |
| Searching and grouping     |         7.62 ms |         7.66 ms |    130.76 ms |
| Moving images              |        23.13 ms |        20.10 ms |     27.15 ms |
| Total runtime              |         22.76 s |          4.05 s |      16.71 s |
| Groups found               |              45 |              45 |           44 |

With a 16-worker pool, the Go implementation completed the benchmark
approximately 5.6x faster than the sequential Go version and 4.1x faster
than the Python version. File retrieval and hashing dropped from 22.73 s
to 4.02 s, while the number of groups found by Go remained at 45.

The latest run processed all 588 images without failures. Each column
represents a single benchmark run. The Go and Python implementations
use different hashing libraries and produce slightly different
grouping results.

## Current Limitations

- Non-recursive directory scanning
- Only the first frame of animated GIFs is analyzed
- Images are grouped transitively rather than requiring every image
  within a group to satisfy the similarity threshold

## Tests

Run the test suite from the repository root.

```bash
go test ./...
```

The test suite uses the fixtures in `testdata/`.

## Project Status

Image Sorter is a standalone command-line tool. There are currently no plans
for a web interface, HTTP API, or further feature updates.

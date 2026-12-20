package bktree

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/corona10/goimagehash"
)

// Similarity threshold for matching of images, for now a hardcoded constant
const Threshold int = 10

type Node struct {
	Hash     *goimagehash.ImageHash `json:"hash"`
	Paths    []string               `json:"paths"`
	Children map[int]*Node          `json:"children"`
}

// Creates a bk tree based on distances (similarity) of hashes
func CompareHashes(hashes map[string]*goimagehash.ImageHash) (*Node, error) {
	var root *Node
	for path, hash := range hashes {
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
				return root, fmt.Errorf("failed to calculate the distance of hashes -- %w ", err)
			}

			if distance == 0 {
				current.Paths = append(current.Paths, path)
				break
			}

			child, exists := current.Children[distance]
			if exists {
				current = child
			} else {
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

// Searches through the bk tree recursively and create connections in-between similar images
func Search(root *Node, hash *goimagehash.ImageHash, threshold int) ([]string, error) {
	var group []string

	distance, err := root.Hash.Distance(hash)

	if err != nil {
		return nil, fmt.Errorf("failed to calculate the distance of hashes -- %w ", err)
	}

	if distance <= threshold {
		group = append(group, root.Paths...)
	}

	var matched []string
	for edgedistance, child := range root.Children {

		if edgedistance >= (distance-threshold) && edgedistance <= (distance+threshold) {
			matched, err = Search(child, hash, threshold)

			if err != nil {
				return nil, fmt.Errorf("failed to calculate the distance of hashes -- %w ", err)
			}

			group = append(group, matched...)
		}

	}

	return group, nil
}

// Groups connecting images
func Grouping(connections map[string][]string) map[int][]string {
	groups := make(map[int][]string)
	visited := make(map[string]bool)
	id := 0
	for path, matches := range connections {
		if visited[path] == true {
			continue
		}

		var group []string
		group = append(group, path)
		id += 1
		visited[path] = true
		stack := matches

		for i := 0; i < len(stack); i++ {
			match := stack[i]

			if visited[match] == true {
				continue
			}

			visited[match] = true
			group = append(group, match)
			for _, neighbor := range connections[match] {
				stack = append(stack, neighbor)
			}
		}
		groups[id] = group
	}

	return groups
}

// Creates the directories and moves groups of similar images into them
func MoveGroups(groups map[int][]string, directory string) error {
	var newFolder string

	for id, group := range groups {
		newFolder = fmt.Sprintf("group_%d", id)
		newFolder = filepath.Join(directory, newFolder)
		err := os.Mkdir(newFolder, 0755)

		if err != nil {
			return fmt.Errorf("failed to create a new directory -- %w ", err)
		}

		for _, image := range group {
			imageName := filepath.Base(image)
			finalPath := filepath.Join(newFolder, imageName)
			err := os.Rename(image, finalPath)

			if err != nil {
				return fmt.Errorf("failed to move an image into its new directory -- %w ", err)
			}

		}
	}
	return nil

}

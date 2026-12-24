package tests

import (
	"image-sorter/bktree"
	"slices"
	"testing"

	"github.com/corona10/goimagehash"
	_ "golang.org/x/image/webp"
)

func TestCompareHashes(t *testing.T) {
	hashes := map[string]*goimagehash.ImageHash{
		"a.jpg": goimagehash.NewImageHash(0, goimagehash.PHash),
		"b.jpg": goimagehash.NewImageHash(0, goimagehash.PHash),
	}

	root, err := bktree.CompareHashes(hashes)

	if err != nil {
		t.Fatalf("build BK-tree: %v", err)
	}

	if root == nil {
		t.Fatalf("BK-tree root is nil, want a root node")
	}

	if len(root.Children) != 0 {
		t.Errorf("root child count = %d, want 0", len(root.Children))
	}

	if len(root.Paths) != 2 {
		t.Errorf("root path count = %d, want 2", len(root.Paths))
	}

	slices.Sort(root.Paths)
	expected := []string{"a.jpg", "b.jpg"}

	if !slices.Equal(expected, root.Paths) {
		t.Errorf("root paths = %q, want %q", root.Paths, expected)
	}
}

func TestSearch(t *testing.T) {
	hashes := map[string]*goimagehash.ImageHash{
		"a.jpg": goimagehash.NewImageHash(0, goimagehash.PHash),
		"b.jpg": goimagehash.NewImageHash(0, goimagehash.PHash),
		"c.jpg": goimagehash.NewImageHash(3, goimagehash.PHash),
		"d.jpg": goimagehash.NewImageHash(7, goimagehash.PHash),
	}

	root, err := bktree.CompareHashes(hashes)

	if err != nil {
		t.Fatalf("build BK-tree: %v", err)
	}

	expected := []string{"a.jpg", "b.jpg", "c.jpg"}
	group, err := bktree.Search(root, hashes["a.jpg"], 2)

	if err != nil {
		t.Fatalf("search BK-tree for a.jpg within distance 2: %v", err)
	}

	if len(group) != 3 {
		t.Errorf("search match count = %d, want 3", len(group))
	}

	slices.Sort(expected)
	slices.Sort(group)

	if !slices.Equal(expected, group) {
		t.Errorf("search matches for a.jpg within distance 2 = %q, want %q", group, expected)
	}
}

func TestGrouping(t *testing.T) {
	connections := map[string][]string{
		"a.jpg": {"b.jpg"},
		"b.jpg": {"a.jpg", "c.jpg"},
		"c.jpg": {"b.jpg"},
		"d.jpg": {"e.jpg"},
		"e.jpg": {"d.jpg"},
	}

	groupOne := []string{"a.jpg", "b.jpg", "c.jpg"}
	groupTwo := []string{"d.jpg", "e.jpg"}

	groups := bktree.Grouping(connections)
	totalGroups := len(groups)

	if totalGroups != 2 {
		t.Errorf("group count = %d, want 2", totalGroups)
	}

	foundOne := false
	foundTwo := false

	for _, group := range groups {
		slices.Sort(group)

		if slices.Equal(group, groupOne) {
			foundOne = true
		}

		if slices.Equal(group, groupTwo) {
			foundTwo = true
		}
	}

	if !foundOne || !foundTwo {
		t.Errorf("groups = %v, want %v and %v", groups, groupOne, groupTwo)
	}
}

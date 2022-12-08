package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Dir struct {
	parent   *Dir
	children []*Dir
	size     int
}

func totalSize(dir *Dir) int {
	size := dir.size
	for _, child := range dir.children {
		size += totalSize(child)
	}
	return size
}

func flatten(dir *Dir) []*Dir {
	flat := []*Dir{dir}
	for _, child := range dir.children {
		flat = append(flat, flatten(child)...)
	}
	return flat
}

func reconstruct() *Dir {
	lines := aoc.Lines(input)
	tree := Dir{}
	var cwd *Dir

	for _, line := range lines {
		switch {
		case line[:4] == "$ cd":
			arg := line[5:]
			switch arg {
			case "/":
				cwd = &tree
			case "..":
				cwd = cwd.parent
			default:
				child := &Dir{parent: cwd}
				cwd.children = append(cwd.children, child)
				cwd = child
			}
		case line == "$ ls":
			continue
		case line[:3] == "dir":
			continue
		default:
			size := aoc.Atoi(strings.Split(line, " ")[0])
			cwd.size += size
		}
	}

	return &tree
}

func main() {
	tree := reconstruct()
	flat := flatten(tree)

	// Part 1: 1915606
	total := 0
	for _, dir := range flat {
		s := totalSize(dir)
		if s <= 100_000 {
			total += s
		}
	}
	fmt.Println(total)

	// Part 2: 5025657
	unused := 70_000_000 - totalSize(tree)
	minToDelete := 30_000_000 - unused

	allSizes := make([]int, len(flat))
	for i, dir := range flat {
		allSizes[i] = totalSize(dir)
	}

	sort.Ints(allSizes)

	for _, size := range allSizes {
		if size >= minToDelete {
			fmt.Println(size)
			break
		}
	}
}

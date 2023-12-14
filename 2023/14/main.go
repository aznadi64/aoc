package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"slices"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	grid = aoc.Grid(input)
	size = len(grid)
)

func reset() {
	grid = aoc.Grid(input)
}

func transpose() {
	t := make([][]byte, size)
	for y := 0; y < size; y++ {
		s := make([]byte, size)
		for x := 0; x < size; x++ {
			s[x] = grid[x][y]
		}
		t[y] = s
	}
	grid = t
}

func tiltLeft() {
	for y := 0; y < size; y++ {
		parts := bytes.Split(grid[y], []byte{'#'})
		for i := 0; i < len(parts); i++ {
			b := []byte(parts[i])
			slices.SortFunc(b, func(a, b byte) int { return int(b) - int(a) })
			parts[i] = b
		}
		grid[y] = bytes.Join(parts, []byte{'#'})
	}
}

func tiltRight() {
	for y := 0; y < size; y++ {
		parts := bytes.Split(grid[y], []byte{'#'})
		for i := 0; i < len(parts); i++ {
			b := []byte(parts[i])
			slices.Sort(b)
			parts[i] = b
		}
		grid[y] = bytes.Join(parts, []byte{'#'})
	}
}

func part1() {
	reset()
	transpose()
	tiltLeft()

	sum := 0

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if grid[y][x] == 'O' {
				sum += len(grid[y]) - x
			}
		}
	}

	fmt.Println(sum)
}

func key(lines [][]byte) string {
	return string(bytes.Join(lines, []byte{}))
}

func part2() {
	reset()

	seen := aoc.NewSet(key(grid))
	grids := [][][]byte{grid}
	last := 0

	for {
		last++
		transpose()
		tiltLeft()
		transpose()
		tiltLeft()
		transpose()
		tiltRight()
		transpose()
		tiltRight()

		if seen.Has(key(grid)) {
			break
		}
		seen.Add(key(grid))
		grids = append(grids, grid)
	}

	first := slices.IndexFunc(grids, func(s [][]byte) bool {
		return slices.EqualFunc(s, grid, func(a, b []byte) bool {
			return slices.Equal(a, b)
		})
	})

	i := (1_000_000_000-first)%(last-first) + first
	grid = grids[i]
	transpose()

	sum := 0

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if grid[y][x] == 'O' {
				sum += len(grid[y]) - x
			}
		}
	}

	fmt.Println(sum)
}

func main() {
	part1() // 113525
	part2() // 101292
}

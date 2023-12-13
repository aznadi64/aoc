package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"slices"
)

//go:embed input
var input []byte

var grids [][][]byte

func init() {
	chunks := bytes.Split(bytes.TrimSpace(input), []byte{'\n', '\n'})
	grids = make([][][]byte, len(chunks))

	for i, chunk := range chunks {
		grids[i] = bytes.Split(chunk, []byte{'\n'})
	}
}

func off(grid1, grid2 [][]byte) int {
	off := 0

	for y := 0; y < len(grid1); y++ {
		for x := 0; x < len(grid1[y]); x++ {
			if grid1[y][x] != grid2[y][x] {
				off++
				if off == 2 {
					return 2
				}
			}
		}
	}

	return off
}

func pointOfIncidence(grid [][]byte, smudge int) int {
	for y := 1; y < len(grid); y++ {
		above := slices.Clone(grid[:y])
		slices.Reverse(above)

		below := grid[y:]

		k := min(len(above), len(below))
		above = above[:k]

		if off(above, below) == smudge {
			return y
		}
	}

	return 0
}

func transpose(grid [][]byte) [][]byte {
	t := make([][]byte, len(grid[0]))
	for x := 0; x < len(grid[0]); x++ {
		s := make([]byte, len(grid))
		for y := 0; y < len(grid); y++ {
			s[y] = grid[y][x]
		}
		t[x] = s
	}
	return t
}

func solveWith(smudge int) {
	sum := 0

	for _, grid := range grids {
		sum += 100*pointOfIncidence(grid, smudge) + pointOfIncidence(transpose(grid), smudge)
	}

	fmt.Println(sum)
}

func main() {
	solveWith(0) // 35210
	solveWith(1) // 31974
}

package main

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	grid = aoc.Lines(input)
	size = len(grid)
)

func isValid(x, y int) bool {
	return 0 <= x && x < size && 0 <= y && y < size
}

func count1(x, y int) int {
	if grid[y][x] != 'X' {
		return 0
	}
	count := 0
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if !isValid(x+3*dx, y+3*dy) {
				continue
			}
			word := []byte{
				grid[y][x],
				grid[y+1*dy][x+1*dx],
				grid[y+2*dy][x+2*dx],
				grid[y+3*dy][x+3*dx],
			}
			if string(word) == "XMAS" {
				count++
			}
		}
	}
	return count
}

func part1() {
	sum := 0
	for x := range size {
		for y := range size {
			sum += count1(x, y)
		}
	}
	fmt.Println(sum)
}

// M.M    M.S    S.M    S.S
// .A.    .A.    .A.    .A.
// S.S    M.S    S.M    M.M
//
// MMSS   MSSM   SMMS   SSMM

func count2(x, y int) int {
	if grid[y][x] != 'A' {
		return 0
	}
	word := []byte{
		grid[y-1][x-1],
		grid[y-1][x+1],
		grid[y+1][x+1],
		grid[y+1][x-1],
	}
	if slices.Contains([]string{"MMSS", "MSSM", "SMMS", "SSMM"}, string(word)) {
		return 1
	}
	return 0
}

func part2() {
	sum := 0
	for x := 1; x < size-1; x++ {
		for y := 1; y < size-1; y++ {
			sum += count2(x, y)
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 2397
	part2() // 1824
}

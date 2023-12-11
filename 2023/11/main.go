package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Pos struct{ x, y int }

var (
	universe  = aoc.Grid(input)
	height    = len(universe)
	width     = len(universe[0])
	positions []Pos
	emptyRows []int
	emptyCols []int
)

func isEmptyCol(x int) bool {
	for y := 0; y < height; y++ {
		if universe[y][x] == '#' {
			return false
		}
	}
	return true
}

func isEmptyRow(y int) bool {
	for x := 0; x < width; x++ {
		if universe[y][x] == '#' {
			return false
		}
	}
	return true
}

func init() {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if universe[y][x] == '#' {
				positions = append(positions, Pos{x, y})
			}
		}
	}

	for y := 0; y < height; y++ {
		if isEmptyRow(y) {
			emptyRows = append(emptyRows, y)
		}
	}

	for x := 0; x < width; x++ {
		if isEmptyCol(x) {
			emptyCols = append(emptyCols, x)
		}
	}
}

func dist(p1, p2 Pos, expansion int) int {
	x1 := min(p1.x, p2.x)
	x2 := max(p1.x, p2.x)
	y1 := min(p1.y, p2.y)
	y2 := max(p1.y, p2.y)

	dx := 0
	dy := 0

	for _, emptyCol := range emptyCols {
		if x1 < emptyCol && emptyCol < x2 {
			dx += expansion - 1
		}
	}

	for _, emptyRow := range emptyRows {
		if y1 < emptyRow && emptyRow < y2 {
			dy += expansion - 1
		}
	}

	return x2 - x1 + dx + y2 - y1 + dy
}

func solveWith(expantion int) {
	sum := 0
	for i := 0; i < len(positions); i++ {
		for j := i + 1; j < len(positions); j++ {
			sum += dist(positions[i], positions[j], expantion)
		}
	}
	fmt.Println(sum)
}

func main() {
	solveWith(2)         // 9686930
	solveWith(1_000_000) // 630728425490
}

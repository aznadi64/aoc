package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Pos struct{ x, y int }

var coordinatesList [][]Pos

func init() {
	lines := aoc.Lines(input)
	coordinatesList = make([][]Pos, len(lines))

	for i := 0; i < len(lines); i++ {
		coords := strings.Split(lines[i], " -> ")
		coordinatesList[i] = make([]Pos, len(coords))

		for j := 0; j < len(coords); j++ {
			xy := strings.Split(coords[j], ",")
			coordinatesList[i][j] = Pos{
				x: aoc.Atoi(xy[0]),
				y: aoc.Atoi(xy[1]),
			}
		}
	}
}

func makeGrid(width, height int) [][]byte {
	grid := make([][]byte, height)
	for y := 0; y < height; y++ {
		grid[y] = make([]byte, width)
		for x := 0; x < width; x++ {
			grid[y][x] = '.'
		}
	}
	return grid
}

func drawRocks(grid [][]byte) {
	for _, coords := range coordinatesList {
		for i := 0; i < len(coords)-1; i++ {
			xStart, xEnd := coords[i].x, coords[i+1].x
			yStart, yEnd := coords[i].y, coords[i+1].y

			if xStart > xEnd {
				xStart, xEnd = xEnd, xStart
			}

			if yStart > yEnd {
				yStart, yEnd = yEnd, yStart
			}

			for x := xStart; x <= xEnd; x++ {
				for y := yStart; y <= yEnd; y++ {
					grid[y][x] = '#'
				}
			}
		}
	}
}

func drawSand(grid [][]byte) bool {
	x, y := 500, 0

	shouldContinue := func() bool {
		return 0 <= x && x < len(grid[0]) && 0 <= y && y < len(grid) && grid[y][x] == '.'
	}

	for y < len(grid) {
		y++
		if shouldContinue() {
			continue
		}

		x--
		if shouldContinue() {
			continue
		}

		x += 2
		if shouldContinue() {
			continue
		}

		x--
		y--
		if y != len(grid)-1 && grid[y][x] != '#' {
			grid[y][x] = 'o'
			return true
		}

		break
	}

	return false
}

func drawFloor(grid [][]byte) {
	y0 := 0

	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[0]); x++ {
			if grid[y][x] == '#' && y > y0 {
				y0 = y
			}
		}
	}

	for x := 0; x < len(grid[0]); x++ {
		grid[y0+2][x] = '#'
	}
}

func part1() {
	grid := makeGrid(1000, 1000)
	drawRocks(grid)

	units := 0

	ok := drawSand(grid)
	for ok {
		units++
		ok = drawSand(grid)
	}

	fmt.Println(units)
}

func part2() {
	grid := makeGrid(1000, 1000)
	drawRocks(grid)
	drawFloor(grid)

	units := 0

	for grid[0][500] != 'o' {
		units++
		drawSand(grid)
	}

	fmt.Println(units)
}

func main() {
	part1() // 757
	part2() // 24943
}

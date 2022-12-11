package main

import (
	"bytes"
	_ "embed"
	"fmt"
)

//go:embed input
var input []byte

var (
	trees [][]byte
	n     int
)

func parse() {
	trees = bytes.Split(bytes.TrimSpace(input), []byte{'\n'})
	n = len(trees)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			trees[y][x] -= '0'
		}
	}
}

func isValid(x, y int) bool {
	return 0 <= x && x < n && 0 <= y && y < n
}

func isVisible(x, y int, dx, dy int) bool {
	tree := trees[y][x]
	for xx, yy := x+dx, y+dy; isValid(xx, yy); xx, yy = xx+dx, yy+dy {
		if trees[yy][xx] >= tree {
			return false
		}
	}
	return true
}

func score(x, y int) int {
	tree := trees[y][x]

	scoreLeft := 0
	scoreRight := 0
	scoreUp := 0
	scoreDown := 0

	for xx := x - 1; xx >= 0; xx-- {
		scoreLeft++
		if trees[y][xx] >= tree {
			break
		}
	}

	for xx := x + 1; xx < n; xx++ {
		scoreRight++
		if trees[y][xx] >= tree {
			break
		}
	}

	for yy := y - 1; yy >= 0; yy-- {
		scoreUp++
		if trees[yy][x] >= tree {
			break
		}
	}

	for yy := y + 1; yy < n; yy++ {
		scoreDown++
		if trees[yy][x] >= tree {
			break
		}
	}

	return scoreLeft * scoreRight * scoreUp * scoreDown
}

func main() {
	parse()

	totalVisible := 0

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if isVisible(x, y, 0, -1) || isVisible(x, y, 0, 1) || isVisible(x, y, -1, 0) || isVisible(x, y, 1, 0) {
				totalVisible++
			}
		}
	}

	// Part 1: 1679
	fmt.Println(totalVisible)

	bestScore := 0

	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			s := score(x, y)
			if s > bestScore {
				bestScore = s
			}
		}
	}

	// Part 2: 536625
	fmt.Println(bestScore)
}

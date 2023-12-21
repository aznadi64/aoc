package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	grid = aoc.Grid(input)
	size = len(grid)
)

type Pos struct {
	x, y int
}

func isValid(p Pos) bool  { return 0 <= p.x && p.x < size && 0 <= p.y && p.y < size }
func move(p, dir Pos) Pos { return Pos{p.x + dir.x, p.y + dir.y} }

type PosDist struct {
	pos  Pos
	dist int
}

func part1() {
	steps := 64

	reached := aoc.Set[Pos]{}
	seen := aoc.Set[Pos]{}

	start := Pos{size / 2, size / 2}
	queue := []PosDist{{start, 0}}

	for len(queue) > 0 {
		pos := queue[0].pos
		dist := queue[0].dist
		queue = queue[1:]

		if isValid(pos) && grid[pos.y][pos.x] != '#' && !seen.Has(pos) {
			seen.Add(pos)
			if dist <= steps && dist%2 == 0 {
				reached.Add(pos)
			}
			for _, dir := range []Pos{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
				queue = append(queue, PosDist{move(pos, dir), dist + 1})
			}
		}

	}

	fmt.Println(len(reached))
}

func main() {
	part1() // 3651
}

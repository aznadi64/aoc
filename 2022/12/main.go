package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Pos struct{ x, y int }

func isValid(p Pos) bool { return 0 <= p.x && p.x < width && 0 <= p.y && p.y < height }

type Area map[Pos]struct{}

func (a Area) add(p Pos)      { a[p] = struct{}{} }
func (a Area) has(p Pos) bool { _, ok := a[p]; return ok }

var (
	grid   [][]byte
	height int
	width  int
	start  Pos
	end    Pos
	lowest []Pos
)

func init() {
	grid = aoc.Grid(input)
	height = len(grid)
	width = len(grid[0])

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			switch grid[y][x] {
			case 'S':
				start = Pos{x, y}
				lowest = append(lowest, start)
				grid[y][x] = 'a'
			case 'E':
				end = Pos{x, y}
				grid[y][x] = 'z'
			case 'a':
				lowest = append(lowest, Pos{x, y})
			}
		}
	}
}

func options(p Pos) Area {
	opts := make(Area)
	dirs := []Pos{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for _, dir := range dirs {
		opt := Pos{p.x + dir.x, p.y + dir.y}
		if isValid(opt) && int(grid[opt.y][opt.x])-int(grid[p.y][p.x]) <= 1 {
			opts.add(opt)
		}
	}

	return opts
}

// https://en.wikipedia.org/wiki/Breadth-first_search
func countSteps(current, target Pos) int {
	if current == target {
		return 0
	}

	queue := []Pos{current}
	visited := Area{}
	visited.add(current)
	steps := 0

	for len(queue) > 0 {
		steps++
		size := len(queue)

		for i := 0; i < size; i++ {
			curr := queue[0]
			queue = queue[1:]

			for next := range options(curr) {
				if next == target {
					return steps
				}
				if visited.has(next) {
					continue
				}
				queue = append(queue, next)
				visited.add(next)
			}
		}
	}

	return -1
}

func part1() {
	fmt.Println(countSteps(start, end))
}

func part2() {
	best := countSteps(lowest[0], end)

	for i := 1; i < len(lowest); i++ {
		steps := countSteps(lowest[i], end)
		if steps != -1 && steps < best {
			best = steps
		}
	}

	fmt.Println(best)
}

func main() {
	part1() // 423
	part2() // 416
}

package main

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	maze   = aoc.Grid(input)
	height = len(maze)
	width  = len(maze[0])
	start  Pos
)

type Pos struct{ x, y int }

func isValid(p Pos) bool      { return 0 <= p.x && p.x < width && 0 <= p.y && p.y < height }
func charAt(p Pos) byte       { return maze[p.y][p.x] }
func move(p Pos, dir Pos) Pos { return Pos{p.x + dir.x, p.y + dir.y} }

var (
	up    = Pos{0, -1}
	down  = Pos{0, 1}
	left  = Pos{-1, 0}
	right = Pos{1, 0}
)

var validChars = map[Pos][]byte{
	up:    {'|', '7', 'F'},
	down:  {'|', 'L', 'J'},
	left:  {'-', 'L', 'F'},
	right: {'-', 'J', '7'},
}

var validDirs = map[byte][]Pos{
	'|': {up, down},
	'-': {left, right},
	'7': {left, down},
	'F': {right, down},
	'J': {up, left},
	'L': {up, right},
}

func charAtStart(start Pos) byte {
	s := aoc.NewSet[byte]('|', '-', 'L', 'J', '7', 'F')
	for _, dir := range []Pos{up, down, left, right} {
		to := move(start, dir)
		if isValid(to) && slices.Contains(validChars[dir], charAt(to)) {
			continue
		}
		reverseDir := Pos{-dir.x, -dir.y}
		for _, char := range validChars[reverseDir] {
			delete(s, char)
		}
	}
	return s.One()
}

func init() {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if maze[y][x] == 'S' {
				start = Pos{x, y}
				maze[y][x] = charAtStart(start)
				return
			}
		}
	}
}

func neighbors(p Pos) []Pos {
	neighbors := []Pos{}
	for _, dir := range validDirs[charAt(p)] {
		to := move(p, dir)
		if isValid(to) && slices.Contains(validChars[dir], charAt(to)) {
			neighbors = append(neighbors, to)
		}
	}
	return neighbors
}

func makeLoop() aoc.Set[Pos] {
	loop := aoc.NewSet(start)
	queue := []Pos{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range neighbors(curr) {
			if !loop.Has(next) {
				loop.Add(next)
				queue = append(queue, next)
			}
		}
	}

	return loop
}

func part1() {
	fmt.Println(len(makeLoop()) / 2)
}

func part2() {
	loop := makeLoop()
	outside := maps.Clone(loop)

	for y := 0; y < height; y++ {
		within := false
		upward := false

		for x := 0; x < width; x++ {
			char := maze[y][x]
			if !loop.Has(Pos{x, y}) {
				char = '.'
			}

			if char == '|' {
				within = !within
			} else if char == 'L' {
				upward = true
			} else if char == 'F' {
				upward = false
			} else if (char == '7' && upward) || (char == 'J' && !upward) {
				within = !within
			}

			if !within {
				outside.Add(Pos{x, y})
			}
		}

	}

	fmt.Println(height*width - len(outside))
}

func main() {
	part1() // 6931
	part2() // 357
}

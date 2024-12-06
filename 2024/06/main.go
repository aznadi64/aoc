package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	grid  [][]byte
	size  int
	start Pos
)

type Pos struct {
	x, y int
}

func isValid(p Pos) bool {
	return 0 <= p.x && p.x < size && 0 <= p.y && p.y < size
}

type Dir int

const (
	up Dir = iota
	right
	down
	left
)

func move(p Pos, dir Dir) Pos {
	p.x += [4]int{0, 1, 0, -1}[dir]
	p.y += [4]int{-1, 0, 1, 0}[dir]
	return p
}

func turn(dir Dir) Dir {
	return (dir + 1) % 4
}

func init() {
	grid = aoc.Grid(input)
	size = len(grid)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if grid[y][x] == '^' {
				start = Pos{x, y}
				return
			}
		}
	}
}

func visitedPositions() aoc.Set[Pos] {
	pos := start
	dir := up
	visited := aoc.NewSet(pos)
	for {
		next := move(pos, dir)
		if !isValid(next) {
			break
		}
		if grid[next.y][next.x] == '#' {
			dir = turn(dir)
			continue
		}
		visited.Add(next)
		pos = next
	}
	return visited
}

func part1() {
	fmt.Println(len(visitedPositions()))
}

func loops(block Pos) bool {
	if block == start {
		return false
	}
	pos := start
	dir := up
	visited := make([]int, size*size) // Using this instead of a set of (pos+dir) noticeably improves speed.
	for {
		posKey := pos.y*size + pos.x
		dirBit := 1 << dir
		if visited[posKey]&dirBit != 0 {
			return true
		}
		visited[posKey] |= dirBit
		next := move(pos, dir)
		if !isValid(next) {
			return false
		}
		if next == block || grid[next.y][next.x] == '#' {
			dir = turn(dir)
			continue
		}
		pos = next
	}
}

func part2() {
	sum := 0
	for block := range visitedPositions() {
		if loops(block) {
			sum++
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 4890
	part2() // 1995
}

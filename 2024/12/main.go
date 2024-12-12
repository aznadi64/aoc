// Part 2 is absolutely disgusting!

package main

import (
	_ "embed"
	"fmt"
	"maps"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	grid = aoc.Grid(input)
	size = len(grid)
)

type Pos struct{ x, y int }

func valid(p Pos) bool { return 0 <= p.x && p.x < size && 0 <= p.y && p.y < size }
func at(p Pos) byte    { return grid[p.y][p.x] }
func up(p Pos) Pos     { return Pos{p.x, p.y - 1} }
func down(p Pos) Pos   { return Pos{p.x, p.y + 1} }
func left(p Pos) Pos   { return Pos{p.x - 1, p.y} }
func right(p Pos) Pos  { return Pos{p.x + 1, p.y} }

func similarNeighbors(p Pos) []Pos {
	out := []Pos{}
	for _, n := range []Pos{up(p), down(p), left(p), right(p)} {
		if valid(n) && at(n) == at(p) {
			out = append(out, n)
		}
	}
	return out
}

func regions() [][]Pos {
	out := [][]Pos{}
	seen := map[Pos]bool{}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			p := Pos{x, y}
			if seen[p] {
				continue
			}
			region := []Pos{}
			queue := []Pos{p}
			seen[p] = true
			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				region = append(region, curr)
				for _, n := range similarNeighbors(curr) {
					if !seen[n] {
						seen[n] = true
						queue = append(queue, n)
					}
				}
			}
			out = append(out, region)
		}
	}
	return out
}

func part1() {
	sum := 0
	for _, region := range regions() {
		perimeter := 0
		for _, p := range region {
			perimeter += 4 - len(similarNeighbors(p))
		}
		sum += len(region) * perimeter
	}
	fmt.Println(sum)
}

func cornerMap(p Pos) map[Pos]int {
	m := map[Pos]int{}
	other := func(q Pos) bool { return !valid(q) || at(q) != at(p) }

	type X struct {
		dir1      func(Pos) Pos
		dir2      func(Pos) Pos
		cornerPos Pos
	}

	xs := []X{
		{up, left, p},
		{up, right, Pos{p.x + 1, p.y}},
		{down, left, Pos{p.x, p.y + 1}},
		{down, right, Pos{p.x + 1, p.y + 1}},
	}

	for _, x := range xs {
		if other(x.dir1(p)) {
			m[x.cornerPos]++
		}
		if other(x.dir2(p)) {
			m[x.cornerPos]++
		}
		if other(x.dir1(x.dir2(p))) {
			m[x.cornerPos]--
			if m[x.cornerPos] == -1 {
				m[x.cornerPos] = 1
			}
		}
	}

	return m
}

func part2() {
	type Plot struct {
		typ       byte
		area      int
		cornerMap map[Pos]int
	}

	garden := []Plot{}

	for _, region := range regions() {
		m := map[Pos]int{}
		for _, curr := range region {
			maps.Copy(m, cornerMap(curr))
		}
		garden = append(garden, Plot{at(region[0]), len(region), m})
	}

	for i := 0; i < len(garden); i++ {
		for j := i + 1; j < len(garden); j++ {
			if garden[i].typ == garden[j].typ {
				for p := range garden[i].cornerMap {
					if _, ok := garden[j].cornerMap[p]; ok {
						garden[i].cornerMap[p]--
						garden[j].cornerMap[p]--
					}
				}
			}
		}
	}

	sum := 0
	for _, plot := range garden {
		sides := 0
		for p := range plot.cornerMap {
			sides += plot.cornerMap[p]
		}
		sum += plot.area * sides
	}
	fmt.Println(sum)
}

func main() {
	part1() // 1483212
	part2() // 897062
}

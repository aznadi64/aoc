package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Knot struct {
	x, y int
}

type Motion struct {
	dir   byte
	count int
}

type Rope struct {
	knots  []Knot
	series []Motion
}

func countVisited(r Rope) int {
	visited := map[Knot]struct{}{{0, 0}: {}}

	for _, mo := range r.series {
		for i := 0; i < mo.count; i++ {
			switch mo.dir {
			case 'U':
				r.knots[0].y++
			case 'D':
				r.knots[0].y--
			case 'L':
				r.knots[0].x--
			case 'R':
				r.knots[0].x++
			}

			for j := 1; j < len(r.knots); j++ {
				dx := r.knots[j-1].x - r.knots[j].x
				dy := r.knots[j-1].y - r.knots[j].y

				if dy == 0 && aoc.Abs(dx) > 1 {
					r.knots[j].x += aoc.Abs(dx) / dx
				} else if dx == 0 && aoc.Abs(dy) > 1 {
					r.knots[j].y += aoc.Abs(dy) / dy
				} else if aoc.Abs(dx) > 1 || aoc.Abs(dy) > 1 {
					r.knots[j].x += aoc.Abs(dx) / dx
					r.knots[j].y += aoc.Abs(dy) / dy
				}
			}

			visited[r.knots[len(r.knots)-1]] = struct{}{}
		}
	}

	return len(visited)
}

func main() {
	lines := aoc.Lines(input)

	series := make([]Motion, len(lines))
	for i, line := range lines {
		fmt.Sscanf(line, "%c %d", &series[i].dir, &series[i].count)
	}

	// Part 1: 5907
	rope2 := Rope{knots: make([]Knot, 2), series: series}
	fmt.Println(countVisited(rope2))

	// Part 2: 2303
	rope10 := Rope{knots: make([]Knot, 10), series: series}
	fmt.Println(countVisited(rope10))
}

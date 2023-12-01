package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var lines = aoc.Lines(input)

type Pos struct {
	x, y int
}

func dist(a, b Pos) int {
	return aoc.Abs(b.x-a.x) + aoc.Abs(b.y-a.y)
}

type Sensor struct {
	Pos
	radius int
}

var sensors = make([]Sensor, len(lines))

func init() {
	for i := 0; i < len(lines); i++ {
		fields := strings.Fields(lines[i])
		sensor := Pos{aoc.Atoi(fields[2][2 : len(fields[2])-1]), aoc.Atoi(fields[3][2 : len(fields[3])-1])}
		beacon := Pos{aoc.Atoi(fields[8][2 : len(fields[8])-1]), aoc.Atoi(fields[9][2:])}
		sensors[i] = Sensor{sensor, dist(sensor, beacon)}
	}
}

type Interval struct {
	start, end int
}

func mergeIntervals(y int) []Interval {
	intervals := []Interval{}

	for _, s := range sensors {
		r := s.radius - aoc.Abs(s.y-y)
		if r > 0 {
			intervals = append(intervals, Interval{s.x - r, s.x + r})
		}
	}

	slices.SortFunc(intervals, func(a, b Interval) int { return a.start - b.start })

	merged := []Interval{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		prev := merged[len(merged)-1]
		curr := intervals[i]

		if curr.start-1 > prev.end {
			merged = append(merged, curr)
		} else {
			merged[len(merged)-1].end = max(curr.end, prev.end)
		}
	}

	return merged
}

func part1() {
	y := 2_000_000

	total := 0
	for _, i := range mergeIntervals(y) {
		total += i.end - i.start
	}

	fmt.Println(total)
}

func part2() {
	yMax := 4_000_000
	tuningFreq := -1

	for y := 0; y < yMax; y++ {
		merged := mergeIntervals(y)

		merged[0].start = 0
		merged[len(merged)-1].end = yMax

		if len(merged) == 2 {
			tuningFreq = 4_000_000*(merged[0].end+1) + y
			break
		}
	}

	fmt.Println(tuningFreq)
}

func main() {
	part1() // 5525990
	part2() // 11756174628223
}

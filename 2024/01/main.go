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

var (
	n     int
	left  []int
	right []int
)

func init() {
	lines := aoc.Lines(input)
	n = len(lines)
	left = make([]int, n)
	right = make([]int, n)
	for i, line := range lines {
		f := strings.Fields(line)
		left[i] = aoc.Atoi(f[0])
		right[i] = aoc.Atoi(f[1])
	}
}

func part1() {
	slices.Sort(left)
	slices.Sort(right)
	sum := 0
	for i := 0; i < n; i++ {
		sum += aoc.Abs(left[i] - right[i])
	}
	fmt.Println(sum)
}

func part2() {
	sum := 0
	for _, x := range left {
		for _, y := range right {
			if x == y {
				sum += x
			}
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 2164381
	part2() // 20719933
}

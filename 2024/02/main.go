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

var reports [][]int

func init() {
	lines := aoc.Lines(input)
	reports = make([][]int, len(lines))
	for i, line := range lines {
		fields := strings.Fields(line)
		report := make([]int, len(fields))
		for j, f := range fields {
			report[j] = aoc.Atoi(f)
		}
		reports[i] = report
	}
}

func isSafe(report []int) bool {
	d0 := report[1] - report[0]
	for i := 1; i < len(report); i++ {
		d := report[i] - report[i-1]
		if d == 0 || aoc.Abs(d) > 3 || d*d0 < 0 {
			return false
		}
	}
	return true
}

func part1() {
	sum := 0
	for _, report := range reports {
		if isSafe(report) {
			sum++
		}
	}
	fmt.Println(sum)
}

func isSafeWithDampener(report []int) bool {
	if isSafe(report) {
		return true
	}
	for i := range report {
		if isSafe(slices.Delete(slices.Clone(report), i, i+1)) {
			return true
		}
	}
	return false
}

func part2() {
	sum := 0
	for _, report := range reports {
		if isSafeWithDampener(report) {
			sum++
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 591
	part2() // 621
}

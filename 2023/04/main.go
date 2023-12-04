package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	lines = aoc.Lines(input)
	n     = len(lines)
)

type Set map[string]struct{}

func (s Set) has(e string) bool { _, ok := s[e]; return ok }
func (s Set) add(e string)      { s[e] = struct{}{} }

func setFromSlice(slice []string) Set {
	set := make(Set)
	for _, e := range slice {
		set.add(e)
	}
	return set
}

func intersect(a, b Set) Set {
	set := make(Set)
	for e := range a {
		if b.has(e) {
			set.add(e)
		}
	}
	return set
}

func got(line string) int {
	parts := strings.Split(strings.Split(line, ":")[1], "|")
	have := setFromSlice(strings.Fields(parts[0]))
	winning := setFromSlice(strings.Fields(parts[1]))
	return len(intersect(have, winning))
}

func part1() {
	points := 0.

	for i := 0; i < n; i++ {
		got := got(lines[i])
		if got != 0 {
			points += math.Pow(2, float64(got-1))
		}
	}

	fmt.Println(points)
}

func part2() {
	copies := make([]int, n)
	sum := n

	for i := 0; i < n; i++ {
		copies[i]++
		got := got(lines[i])
		for j := 0; j < copies[i]; j++ {
			for k := 1; k <= got && i+k < n; k++ {
				copies[i+k]++
				sum++
			}
		}
	}

	fmt.Println(sum)
}

func main() {
	part1() // 25651
	part2() // 19499881
}

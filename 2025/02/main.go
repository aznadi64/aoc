package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input string

type Range struct {
	start, end int
}

var ranges []Range

func init() {
	for _, r := range strings.Split(strings.TrimSpace(input), ",") {
		start, end, _ := strings.Cut(r, "-")
		ranges = append(ranges, Range{aoc.Atoi(start), aoc.Atoi(end)})
	}
}

func invalid1(id int) bool {
	s := strconv.Itoa(id)
	return s[:len(s)/2] == s[len(s)/2:]
}

func part1() {
	ans := 0
	for _, r := range ranges {
		for id := r.start; id <= r.end; id++ {
			if invalid1(id) {
				ans += id
			}
		}
	}
	fmt.Println(ans)
}

func invalid2(id int) bool {
	s := strconv.Itoa(id)
	for n := 2; n <= len(s); n++ {
		if len(s)%n == 0 && strings.Repeat(s[:len(s)/n], n) == s {
			return true
		}
	}
	return false
}

func part2() {
	ans := 0
	for _, r := range ranges {
		for id := r.start; id <= r.end; id++ {
			if invalid2(id) {
				ans += id
			}
		}
	}
	fmt.Println(ans)
}

func main() {
	part1() // 52316131093
	part2() // 69564213293
}

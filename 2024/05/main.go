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
	rules   aoc.Set[int]
	updates [][]int
)

// Encodes that page a must be printed before page b.
func ruleKey(a, b int) int { return a*100 + b }

func init() {
	ruleLines, updateLines := aoc.Lines2(input)
	for _, line := range ruleLines {
		pages := strings.Split(line, "|")
		a := aoc.Atoi(pages[0])
		b := aoc.Atoi(pages[1])
		rules.Add(ruleKey(a, b))
	}
	updates = make([][]int, len(updateLines))
	for i, line := range updateLines {
		pages := strings.Split(line, ",")
		updates[i] = make([]int, len(pages))
		for j, p := range pages {
			updates[i][j] = aoc.Atoi(p)
		}
	}
}

func cmp(a, b int) int {
	if rules.Has(ruleKey(a, b)) {
		return -1
	}
	return 1
}

func isOrdered(u []int) bool {
	for i := 1; i < len(u); i++ {
		if cmp(u[i-1], u[i]) > 0 {
			return false
		}
	}
	return true
}

func part1() {
	sum := 0
	for _, u := range updates {
		if isOrdered(u) {
			sum += u[len(u)/2]
		}
	}
	fmt.Println(sum)
}

func part2() {
	sum := 0
	for _, u := range updates {
		if !isOrdered(u) {
			slices.SortFunc(u, cmp)
			sum += u[len(u)/2]
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 4609
	part2() // 5723
}

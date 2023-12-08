package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	directions string
	startNodes []string
	nodes      map[string][2]string
)

func init() {
	lines := aoc.Lines(input)
	directions = lines[0]
	startNodes = []string{}
	nodes = map[string][2]string{}
	for _, line := range lines[2:] {
		nodes[line[:3]] = [2]string{line[7:10], line[12:15]}
		if strings.HasSuffix(line[:3], "A") {
			startNodes = append(startNodes, line[:3])
		}
	}
}

func part1() {
	steps := 0
	current := "AAA"

	for current != "ZZZ" {
		for _, dir := range directions {
			if dir == 'L' {
				current = nodes[current][0]
			} else {
				current = nodes[current][1]
			}
			steps++
		}
	}

	fmt.Println(steps)
}

func part2() {
	stepsList := make([]int, len(startNodes))

	for i := 0; i < len(startNodes); i++ {
		current := startNodes[i]

		for !strings.HasSuffix(current, "Z") {
			for _, dir := range directions {
				if dir == 'L' {
					current = nodes[current][0]
				} else {
					current = nodes[current][1]
				}
				stepsList[i]++
			}
		}

	}

	fmt.Println(aoc.LCM(stepsList))
}

func main() {
	part1() // 13771
	part2() // 13129439557681
}

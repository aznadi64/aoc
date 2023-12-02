package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Subset map[string]int

var games [][]Subset

func parseGame(line string) []Subset {
	game := []Subset{}
	for _, parts := range strings.Split(strings.Split(line, ": ")[1], "; ") {
		colors := strings.Split(parts, ", ")
		sub := Subset{}
		game = append(game, sub)
		for _, color := range colors {
			f := strings.Fields(color)
			sub[f[1]] = aoc.Atoi(f[0])
		}
	}
	return game
}

func init() {
	lines := aoc.Lines(input)
	games = make([][]Subset, len(lines))
	for i, line := range lines {
		games[i] = parseGame(line)
	}
}

func isPossible(game []Subset) bool {
	for _, sub := range game {
		if sub["red"] > 12 || sub["green"] > 13 || sub["blue"] > 14 {
			return false
		}
	}
	return true
}

func part1() {
	result := 0
	for i, game := range games {
		if isPossible(game) {
			result += i + 1
		}
	}
	fmt.Println(result)
}

func power(game []Subset) int {
	maxRed := 0
	maxGreen := 0
	maxBlue := 0
	for _, sub := range game {
		if sub["red"] > maxRed {
			maxRed = sub["red"]
		}
		if sub["green"] > maxGreen {
			maxGreen = sub["green"]
		}
		if sub["blue"] > maxBlue {
			maxBlue = sub["blue"]
		}
	}
	return maxRed * maxGreen * maxBlue
}

func part2() {
	result := 0
	for _, game := range games {
		result += power(game)
	}
	fmt.Println(result)
}

func main() {
	part1() // 2237
	part2() // 66681
}

package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var lines = aoc.Lines(input)

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func part1() {
	sum := 0
	for _, line := range lines {
		for i := 0; i < len(line); i++ {
			if isDigit(line[i]) {
				sum += int(line[i]-'0') * 10
				break
			}
		}
		for i := len(line) - 1; i >= 0; i-- {
			if isDigit(line[i]) {
				sum += int(line[i] - '0')
				break
			}
		}
	}
	fmt.Println(sum)
}

var digits = map[string]int{
	"1":     1,
	"2":     2,
	"3":     3,
	"4":     4,
	"5":     5,
	"6":     6,
	"7":     7,
	"8":     8,
	"9":     9,
	"one":   1,
	"two":   2,
	"three": 3,
	"four":  4,
	"five":  5,
	"six":   6,
	"seven": 7,
	"eight": 8,
	"nine":  9,
}

func part2() {
	sum := 0
	for _, line := range lines {
	AdvanceRight:
		for i := 0; i < len(line); i++ {
			for k, v := range digits {
				if strings.HasPrefix(line[i:], k) {
					sum += v * 10
					break AdvanceRight
				}
			}
		}
	DvanceLeft:
		for i := len(line) - 1; i >= 0; i-- {
			for k, v := range digits {
				if strings.HasPrefix(line[i:], k) {
					sum += v
					break DvanceLeft
				}
			}
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 56042
	part2() // 55358
}

package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var lines = aoc.Lines(input)

func isDigit[T rune | byte](c T) bool {
	return '0' <= c && c <= '9'
}

func isSymbol[T rune | byte](c T) bool {
	return c != '.' && !isDigit(c)
}

func capture(line string, j int) int {
	str := string(line[j])

	for k := j + 1; k < len(line); k++ {
		c := line[k]
		if !isDigit(c) {
			break
		}
		str = str + string(c)
	}
	for k := j - 1; k >= 0; k-- {
		c := line[k]
		if !isDigit(c) {
			break
		}
		str = string(c) + str
	}

	return aoc.Atoi(str)
}

func part1() {
	sum := 0

	for i, line := range lines {
		for j, c := range line {
			if isSymbol(c) {
				for k := i - 1; k <= i+1; k++ {
					for l := j - 1; l <= j+1; l++ {
						if isDigit(lines[k][l]) && (l == j-1 || !isDigit(lines[k][l-1])) {
							sum += capture(lines[k], l)
						}
					}
				}
			}
		}
	}

	fmt.Println(sum)
}

func part2() {
	sum := 0

	for i, line := range lines {
		for j, c := range line {
			if c == '*' {
				ratio := 1
				count := 0

				for k := i - 1; k <= i+1; k++ {
					for l := j - 1; l <= j+1; l++ {
						if isDigit(lines[k][l]) && (l == j-1 || !isDigit(lines[k][l-1])) && count < 2 {
							ratio *= capture(lines[k], l)
							count++
						}
					}
				}

				if count == 2 {
					sum += ratio
				}
			}
		}
	}

	fmt.Println(sum)
}

func main() {
	part1() // 531932
	part2() // 73646890
}

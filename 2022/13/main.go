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

func lazyUnpack(line string) []string {
	output := []string{}

	line = line[1 : len(line)-1]

	current := ""
	leftBrackets := 0
	rightBrackets := 0

	for len(line) > 0 {
		switch line[:1] {
		case ",":
			if leftBrackets > 0 {
				current += line[:1]
			} else {
				if current != "" {
					output = append(output, current)
				}
				current = ""
			}
		case "[":
			leftBrackets++
			current += line[:1]
		case "]":
			rightBrackets++
			current += line[:1]
			if leftBrackets == rightBrackets {
				output = append(output, current)
				current = ""
				leftBrackets = 0
				rightBrackets = 0
			}
		default:
			current += line[:1]
		}

		line = line[1:]
	}

	if current != "" {
		output = append(output, current)
	}

	return output
}

func cmp(lineL, lineR string) int {
	left := lazyUnpack(lineL)
	right := lazyUnpack(lineR)

	for i := 0; i < len(left); i++ {
		if i >= len(right) {
			return 1
		}

		isLeftInt := !strings.HasPrefix(left[i], "[")
		isRightInt := !strings.HasPrefix(right[i], "[")

		if isLeftInt && isRightInt {
			a := aoc.Atoi(left[i])
			b := aoc.Atoi(right[i])

			if a < b {
				return -1
			} else if a > b {
				return 1
			}
		} else {
			if isLeftInt {
				left[i] = "[" + left[i] + "]"
			}

			if isRightInt {
				right[i] = "[" + right[i] + "]"
			}

			result := cmp(left[i], right[i])
			if result != 0 {
				return result
			}
		}
	}

	if len(left) < len(right) {
		return -1
	}

	return 0
}

var lines []string

func init() {
	lines = aoc.Lines(input)
}

func part1() {
	sum := 0

	for i := 0; i < len(lines); i += 3 {
		if cmp(lines[i], lines[i+1]) == -1 {
			sum += i/3 + 1
		}
	}

	fmt.Println(sum)
}

func part2() {
	packets := []string{"[[2]]", "[[6]]"}

	for _, line := range lines {
		if line != "" {
			packets = append(packets, line)
		}
	}

	slices.SortFunc(packets, cmp)

	a := slices.Index(packets, "[[2]]") + 1
	b := slices.Index(packets, "[[6]]") + 1

	fmt.Println(a * b)
}

func main() {
	part1() // 6568
	part2() // 19493
}

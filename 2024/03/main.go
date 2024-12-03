// TODO: don't use regex!

package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
)

//go:embed input
var mem string

func prod(mem string) int {
	sum := 0
	re := regexp.MustCompile(`mul\(\d{1,3},\d{1,3}\)`)
	matches := re.FindAllString(mem, -1)
	for _, match := range matches {
		var x, y int
		fmt.Sscanf(match, "mul(%d,%d)", &x, &y)
		sum += x * y
	}
	return sum
}

func part1() {
	fmt.Println(prod(mem))
}

func part2() {
	sum := 0
	for {
		start := strings.Index(mem, "don't()")
		if start == -1 {
			break
		}
		sum += prod(mem[:start])
		end := strings.Index(mem[start:], "do()")
		if end == -1 {
			break
		}
		mem = mem[start+end+4:]
	}
	fmt.Println(sum)
}

func main() {
	part1() // 173517243
	part2() // 100450138
}

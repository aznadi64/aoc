package main

import (
	"fmt"
	"os"
	"strings"
	"unicode"
)

func readLines() []string {
	data, err := os.ReadFile("2022/03/input")
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func priority(item rune) int {
	if unicode.IsLower(item) {
		return int(item - 'a' + 1)
	}
	return int(item - 'A' + 27)
}

func main() {
	lines := readLines()

	// Part 1: 7889
	total1 := 0
	for _, line := range lines {
		var common rune
		first := line[:len(line)/2]
		second := line[len(line)/2:]
		for _, item := range first {
			if strings.ContainsRune(second, item) {
				common = item
			}
		}
		total1 += priority(common)

	}
	fmt.Println(total1)

	// Part 2: 2825
	total2 := 0
	for i := 0; i < len(lines); i += 3 {
		var common rune
		first := lines[i]
		second := lines[i+1]
		third := lines[i+2]
		for _, item := range first {
			if strings.ContainsRune(second, item) && strings.ContainsRune(third, item) {
				common = item
			}
		}
		total2 += priority(common)
	}
	fmt.Println(total2)
}

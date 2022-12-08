package aoc

import (
	"os"
	"strconv"
	"strings"
)

func ReadLines(input string) []string {
	data, err := os.ReadFile(input)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func Lines(data []byte) []string {
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func Atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

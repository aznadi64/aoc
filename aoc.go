package aoc

import (
	"bytes"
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

func Lines(input []byte) []string {
	return strings.Split(strings.TrimSpace(string(input)), "\n")
}

func Grid(input []byte) [][]byte {
	return bytes.Split(bytes.TrimSpace(input), []byte{'\n'})
}

func Lines2(input []byte) ([]string, []string) {
	parts := strings.Split(strings.TrimSpace(string(input)), "\n\n")
	if len(parts) != 2 {
		panic("too many chunks")
	}
	return strings.Split(parts[0], "\n"), strings.Split(parts[1], "\n")
}

func Atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

func Abs(n int) int {
	if n > 0 {
		return n
	}
	return -n
}

func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func LCM(nums []int) int {
	lcm := 1
	for _, num := range nums {
		lcm *= num / GCD(lcm, num)
	}
	return lcm
}

type Set[T comparable] map[T]struct{}

func NewSet[T comparable](elems ...T) Set[T] {
	s := Set[T]{}
	for _, e := range elems {
		s[e] = struct{}{}
	}
	return s
}

func (s *Set[T]) Add(e T) {
	if *s == nil {
		*s = Set[T]{}
	}
	(*s)[e] = struct{}{}
}

func (s Set[T]) Has(e T) bool {
	_, ok := s[e]
	return ok
}

func (s Set[T]) One() T {
	for b := range s {
		return b
	}
	panic("empty set")
}

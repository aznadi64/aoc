package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var lines = aoc.Lines(input)

func area(xs, ys []int, boundary int) int {
	// https://en.wikipedia.org/wiki/Shoelace_formula
	n := len(xs)

	area := 0
	for i := 1; i < n-1; i++ {
		area += xs[i] * (ys[i-1] - ys[i+1])
	}
	area += xs[0] * (ys[n-1] - ys[1])
	area += xs[n-1] * (ys[n-2] - ys[0])
	area /= 2
	area = max(area, -area)

	// https://en.wikipedia.org/wiki/Pick%27s_theorem
	interior := area - boundary/2 + 1

	return interior + boundary
}

func parse1(line string) (byte, int) {
	fields := strings.Fields(line)
	dir := fields[0][0]
	steps := aoc.Atoi(fields[1])
	return dir, steps
}

func parse2(line string) (byte, int) {
	fields := strings.Fields(line)
	m := map[byte]byte{'0': 'R', '1': 'D', '2': 'L', '3': 'U'}
	dir := m[fields[2][7]]
	steps, _ := strconv.ParseInt(fields[2][2:7], 16, 64)
	return dir, int(steps)
}

func solveWith(parseFunc func(string) (byte, int)) {
	x := 0
	y := 0

	xs := []int{x}
	ys := []int{y}

	boundary := 0

	for _, line := range lines {
		dir, steps := parseFunc(line)
		switch dir {
		case 'R':
			x += steps
		case 'D':
			y += steps
		case 'L':
			x -= steps
		case 'U':
			y -= steps
		}

		xs = append(xs, x)
		ys = append(ys, y)

		boundary += steps
	}

	fmt.Println(area(xs, ys, boundary))
}

func main() {
	solveWith(parse1) // 41019
	solveWith(parse2) // 96116995735219
}

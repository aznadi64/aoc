package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Monkey struct {
	items       []int
	inspections int
	div         int
	op          string
	factor      string
	trueTo      int
	falseTo     int
}

func (m Monkey) worry() int {
	x := m.items[0]
	if m.op == "+" {
		if m.factor == "old" {
			return x + x
		}
		return x + aoc.Atoi(m.factor)
	}
	if m.factor == "old" {
		return x * x
	}
	return x * aoc.Atoi(m.factor)
}

func (m Monkey) to(x int) int {
	if x%m.div == 0 {
		return m.trueTo
	}
	return m.falseTo
}

func parseMonkey(lines []string) Monkey {
	m := Monkey{}

	items := strings.Split(lines[1][18:], ", ")
	for _, it := range items {
		m.items = append(m.items, aoc.Atoi(it))
	}

	op := strings.Split(lines[2][23:], " ")
	m.op = op[0]
	m.factor = op[1]

	m.div = aoc.Atoi(lines[3][21:])
	m.trueTo = aoc.Atoi(lines[4][29:])
	m.falseTo = aoc.Atoi(lines[5][30:])

	return m
}

func part1() {
	lines := aoc.Lines(input)
	n := (len(lines) + 1) / 7
	monkeys := make([]Monkey, n)
	rounds := 20

	for i := 0; i < n; i++ {
		monkeys[i] = parseMonkey(lines[7*i : 7*i+6])
	}

	for i := 0; i < rounds; i++ {
		for j := 0; j < n; j++ {
			for len(monkeys[j].items) > 0 {
				worryLevel := monkeys[j].worry() / 3
				to := monkeys[j].to(worryLevel)
				monkeys[to].items = append(monkeys[to].items, worryLevel)
				monkeys[j].items = monkeys[j].items[1:]
				monkeys[j].inspections++
			}
		}
	}

	a := monkeys[0].inspections
	b := monkeys[1].inspections

	for i := 2; i < n; i++ {
		if monkeys[i].inspections > a {
			a, b = monkeys[i].inspections, a
		} else if monkeys[i].inspections > b {
			b = monkeys[i].inspections
		}
	}

	fmt.Println(a * b)
}

func part2() {
	lines := aoc.Lines(input)
	n := (len(lines) + 1) / 7
	monkeys := make([]Monkey, n)
	rounds := 10_000
	commDiv := 1

	for i := 0; i < n; i++ {
		monkeys[i] = parseMonkey(lines[7*i : 7*i+6])
		commDiv *= monkeys[i].div
	}

	for i := 0; i < rounds; i++ {
		for j := 0; j < n; j++ {
			for len(monkeys[j].items) > 0 {
				worryLevel := monkeys[j].worry() % commDiv
				to := monkeys[j].to(worryLevel)
				monkeys[to].items = append(monkeys[to].items, worryLevel)
				monkeys[j].items = monkeys[j].items[1:]
				monkeys[j].inspections++
			}
		}
	}

	a := monkeys[0].inspections
	b := monkeys[1].inspections

	for i := 2; i < n; i++ {
		if monkeys[i].inspections > a {
			a, b = monkeys[i].inspections, a
		} else if monkeys[i].inspections > b {
			b = monkeys[i].inspections
		}
	}

	fmt.Println(a * b)
}

func main() {
	// 151312
	part1()

	// 51382025916
	part2()
}

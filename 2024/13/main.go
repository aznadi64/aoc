package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Pos struct{ x, y int }

type Machine struct {
	a Pos
	b Pos
	Pos
}

var machines []Machine

func init() {
	lines := aoc.Lines(input)
	for i := 0; i < len(lines); i += 4 {
		m := Machine{}
		fmt.Sscanf(lines[i], "Button A: X+%d, Y+%d", &m.a.x, &m.a.y)
		fmt.Sscanf(lines[i+1], "Button B: X+%d, Y+%d", &m.b.x, &m.b.y)
		fmt.Sscanf(lines[i+2], "Prize: X=%d, Y=%d", &m.x, &m.y)
		machines = append(machines, m)
	}
}

// α = number of times we push A
// β = number of times we push B
//
// system to solve: (1): x = α*ax + β*bx
//                  (2): y = α*ay + β*by
//
// (1) =>        α*ax = x - β*bx
//     =>           α = (x - β*bx)/ax
//
// (2) =>           y = (x - β*bx)*ay/ax + β*by
//	   =>        y*ax = (x - β*bx)*ay + β*by*ax
//	   =>        y*ax = x*ay - β*bx*ay + β*by*ax
//	   => y*ax - x*ay = β*(by*ax - bx*ay)
//     =>           β = (y*ax - x*ay)/(by*ax - bx*ay)
//
// then:            α = (x - β*bx)/ax
//
// and:         price = 3*α + β

func price(m Machine) int {
	x := m.x
	y := m.y
	ax := m.a.x
	ay := m.a.y
	bx := m.b.x
	by := m.b.y
	if (y*ax-x*ay)%(by*ax-bx*ay) != 0 {
		return 0
	}
	β := (y*ax - x*ay) / (by*ax - bx*ay)
	if (x-β*bx)%ax != 0 {
		return 0
	}
	α := (x - β*bx) / ax
	return 3*α + β
}

func part1() {
	sum := 0
	for _, m := range machines {
		sum += price(m)
	}
	fmt.Println(sum)
}

func part2() {
	sum := 0
	for _, m := range machines {
		m.x += 10000000000000
		m.y += 10000000000000
		sum += price(m)
	}
	fmt.Println(sum)
}

func main() {
	part1() // 40069
	part2() // 71493195288102
}

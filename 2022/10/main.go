package main

import (
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

func part1(lines []string) {
	strength := 0
	x := 1
	cycle := 1

	add := func() {
		switch cycle {
		case 20, 60, 100, 140, 180, 220:
			strength += cycle * x
		}
	}

	for _, line := range lines {
		cycle++
		add()

		if line != "noop" {
			x += aoc.Atoi(line[5:])
			cycle++
			add()
		}
	}

	fmt.Println(strength)
}

func part2(lines []string) {
	x := 1
	cycle := 1
	screen := ""

	draw := func() {
		pos := (cycle - 1) % 40

		if x-1 <= pos && pos <= x+1 {
			screen += "#"
		} else {
			screen += " "
		}
	}

	for _, line := range lines {
		draw()
		cycle++

		if line != "noop" {
			draw()
			x += aoc.Atoi(line[5:])
			cycle++
		}
	}

	for i := 0; i < 6; i++ {
		fmt.Println(screen[i*40 : (i+1)*40])
	}
}

func main() {
	lines := aoc.Lines(input)

	// 12980
	part1(lines)

	// ###  ###    ## #    #### #  # #    ###
	// #  # #  #    # #    #    #  # #    #  #
	// ###  #  #    # #    ###  #  # #    #  #
	// #  # ###     # #    #    #  # #    ###
	// #  # # #  #  # #    #    #  # #    #
	// ###  #  #  ##  #### #     ##  #### #
	part2(lines)
}

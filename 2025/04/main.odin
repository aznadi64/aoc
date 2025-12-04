package main

import "core:bytes"
import "core:fmt"

input := #load("input", []u8)

grid: [][]u8
size: int

parse :: proc() {
	grid = bytes.split(bytes.trim_space(input), {'\n'})
	size = len(grid)
	for &row in grid {
		row = bytes.clone(row)
	}
}

Pos :: [2]int

valid :: proc(pos: Pos) -> bool {
	return 0 <= pos.x && pos.x < size && 0 <= pos.y && pos.y < size
}

directions :: [8]Pos{{0, -1}, {0, 1}, {-1, 0}, {1, 0}, {1, -1}, {1, 1}, {-1, -1}, {-1, 1}}

accessible :: proc(pos: Pos) -> bool {
	count := 0
	for dir in directions {
		adj := pos + dir
		if valid(adj) && grid[adj.y][adj.x] == '@' {
			count += 1
		}
	}
	return count < 4
}

sweep :: proc(remove: bool) -> int {
	count := 0
	for row, y in grid {
		for &cell, x in row {
			if cell == '@' && accessible({x, y}) {
				count += 1
				if remove {
					cell = '.'
				}
			}
		}
	}
	return count
}

part1 :: proc() {
	fmt.println(sweep(false))
}

part2 :: proc() {
	ans := 0
	for n := sweep(true); n > 0; n = sweep(true) {
		ans += n
	}
	fmt.println(ans)
}

main :: proc() {
	parse()
	part1() // 1604
	part2() // 9397
}

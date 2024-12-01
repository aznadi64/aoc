package main

import "core:fmt"
import "core:os"
import "core:slice"
import "core:strconv"
import "core:strings"

n: int
left: []int
right: []int

parse :: proc() {
	data, err := os.read_entire_file_or_err("2024/01/input")
	if err != nil {
		panic(os.error_string(err))
	}
	lines := strings.split(strings.trim_space(string(data)), "\n")
	n = len(lines)
	left = make([]int, n)
	right = make([]int, n)
	for line, i in lines {
		f := strings.fields(line)
		left[i] = strconv.atoi(f[0])
		right[i] = strconv.atoi(f[1])
	}
}

part1 :: proc() {
	slice.sort(left)
	slice.sort(right)
	sum := 0
	for i in 0 ..< n {
		sum += abs(left[i] - right[i])
	}
	fmt.println(sum)
}

part2 :: proc() {
	sum := 0
	for x in left {
		for y in right {
			if x == y {
				sum += x
			}
		}
	}
	fmt.println(sum)
}

main :: proc() {
	parse()
	part1() // 2164381
	part2() // 20719933
}


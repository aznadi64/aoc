package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

type Equation struct {
	test int
	nums []int
}

var equations []Equation

func init() {
	lines := aoc.Lines(input)
	n := len(lines)
	equations = make([]Equation, n)
	for i := range n {
		parts := strings.Split(lines[i], ": ")
		nums := strings.Fields(parts[1])
		equations[i].test = aoc.Atoi(parts[0])
		equations[i].nums = make([]int, len(nums))
		for j, num := range nums {
			equations[i].nums[j] = aoc.Atoi(num)
		}
	}
}

func ok1(test int, nums []int) bool {
	n := len(nums)
	x := nums[n-1]
	if n == 1 {
		return test == x
	}
	a := test > x && ok1(test-x, nums[:n-1])
	b := test%x == 0 && ok1(test/x, nums[:n-1])
	return a || b
}

func part1() {
	sum := 0
	for _, eq := range equations {
		if ok1(eq.test, eq.nums) {
			sum += eq.test
		}
	}
	fmt.Println(sum)
}

func prefix(x, y int) int {
	pow := 10
	for n := x; n >= 10; n /= 10 {
		pow *= 10
	}
	if y%pow != x {
		return 0
	}
	return y / pow
}

func ok2(test int, nums []int) bool {
	n := len(nums)
	x := nums[n-1]
	if n == 1 {
		return test == x
	}
	a := test > x && ok2(test-x, nums[:n-1])
	b := test%x == 0 && ok2(test/x, nums[:n-1])
	c := prefix(x, test) > 0 && ok2(prefix(x, test), nums[:n-1])
	return a || b || c
}

func part2() {
	sum := 0
	for _, eq := range equations {
		if ok2(eq.test, eq.nums) {
			sum += eq.test
		}
	}
	fmt.Println(sum)
}

func main() {
	part1() // 3312271365652
	part2() // 509463489296712
}

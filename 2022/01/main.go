package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	f, err := os.Open("2022/01/input")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	calories := []int{}
	sum := 0

	for scanner.Scan() {
		if scanner.Text() != "" {
			i, err := strconv.Atoi(scanner.Text())
			if err != nil {
				panic(err)
			}
			sum += i
		} else {
			calories = append(calories, sum)
			sum = 0
		}
	}

	calories = append(calories, sum)

	// Part 1: 66616
	max := 0
	for _, c := range calories {
		if c > max {
			max = c
		}
	}
	fmt.Println(max)

	// Part 2: 199172
	sort.Slice(calories, func(i, j int) bool {
		return calories[i] > calories[j]
	})
	fmt.Println(calories[0] + calories[1] + calories[2])
}

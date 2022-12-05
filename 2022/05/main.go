package main

import (
	"fmt"
	"os"
	"strings"
)

type stack []byte

type step struct {
	quantity int
	from     int
	to       int
}

func main() {
	data, _ := os.ReadFile("2022/05/input")
	parts := strings.Split(string(data), "\n\n")
	stackLines := strings.Split(parts[0], "\n")
	stepLines := strings.Split(strings.TrimSpace(parts[1]), "\n")

	stackCount := (len(stackLines[0]) + 1) / 4
	stacks := make([]stack, stackCount)

	for i := len(stackLines) - 2; i >= 0; i-- {
		line := stackLines[i]
		for j := 1; j < len(line); j += 4 {
			c := line[j]
			if 'A' <= c && c <= 'Z' {
				stacks[j/4] = append(stacks[j/4], c)
			}
		}
	}

	steps := make([]step, len(stepLines))

	for i, line := range stepLines {
		var quantity, from, to int
		fmt.Sscanf(line, "move %d from %d to %d", &quantity, &from, &to)
		steps[i] = step{quantity, from - 1, to - 1}
	}

	stacks1 := make([]stack, stackCount)
	copy(stacks1, stacks)

	for _, s := range steps {
		for i := 0; i < s.quantity; i++ {
			n := len(stacks1[s.from]) - 1
			crate := stacks1[s.from][n]
			stacks1[s.to] = append(stacks1[s.to], crate)
			stacks1[s.from] = stacks1[s.from][:n]
		}
	}

	msg1 := make([]byte, stackCount)
	for i, s := range stacks1 {
		msg1[i] = s[len(s)-1]
	}

	// Part 1: VRWBSFZWM
	fmt.Println(string(msg1))

	stacks2 := make([]stack, stackCount)
	copy(stacks2, stacks)

	for _, s := range steps {
		n := len(stacks2[s.from]) - s.quantity
		crates := stacks2[s.from][n:]
		stacks2[s.to] = append(stacks2[s.to], crates...)
		stacks2[s.from] = stacks2[s.from][:n]
	}

	msg2 := make([]byte, stackCount)
	for i, s := range stacks2 {
		msg2[i] = s[len(s)-1]
	}

	// Part 2: RBTWJWMCF
	fmt.Println(string(msg2))
}

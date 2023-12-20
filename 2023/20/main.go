package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var lines = aoc.Lines(input)

type Pulse int

const (
	Low  Pulse = 0
	High Pulse = 1
)

type Signal struct {
	pulse Pulse
	src   string
	dst   string
}

type Module interface {
	ID() string
	Destinations() []string
	Process(src string, input Pulse, queue *[]Signal)
}

type FlipFlop struct {
	id   string
	dsts []string
	on   *bool
}

func NewFlipFlop(id string, dsts []string) FlipFlop {
	on := false
	return FlipFlop{
		id:   id,
		dsts: dsts,
		on:   &on,
	}
}

func (f FlipFlop) ID() string             { return f.id }
func (f FlipFlop) Destinations() []string { return f.dsts }
func (f FlipFlop) Process(src string, input Pulse, queue *[]Signal) {
	if input == Low {
		*f.on = !(*f.on)
		output := Low
		if *f.on {
			output = High
		}
		for _, dst := range f.dsts {
			*queue = append(*queue, Signal{output, f.ID(), dst})
		}
	}
}

type Conjunction struct {
	id     string
	dsts   []string
	memory *map[string]Pulse
}

func NewConjunction(id string, dsts []string) Conjunction {
	return Conjunction{
		id:     id,
		dsts:   dsts,
		memory: &map[string]Pulse{},
	}
}

func (c Conjunction) ID() string             { return c.id }
func (c Conjunction) Destinations() []string { return c.dsts }
func (c Conjunction) Process(src string, input Pulse, queue *[]Signal) {
	(*c.memory)[src] = input
	output := Low
	for _, pulse := range *c.memory {
		if pulse == Low {
			output = High
			break
		}
	}
	for _, dst := range c.dsts {
		*queue = append(*queue, Signal{output, c.ID(), dst})
	}
}

type Broadcaster struct {
	id   string
	dsts []string
}

func NewBroadcaster(id string, dsts []string) Broadcaster {
	return Broadcaster{
		id:   id,
		dsts: dsts,
	}
}

func (b Broadcaster) ID() string             { return b.id }
func (b Broadcaster) Destinations() []string { return b.dsts }
func (b Broadcaster) Process(src string, input Pulse, queue *[]Signal) {
	for _, dst := range b.dsts {
		*queue = append(*queue, Signal{input, b.ID(), dst})
	}
}

func parseModules() map[string]Module {
	modules := map[string]Module{}

	for _, line := range lines {
		var mod Module

		fields := strings.Split(line, " -> ")

		id := fields[0]
		dsts := strings.Split(fields[1], ", ")

		switch id[0] {
		case '%':
			id = id[1:]
			mod = NewFlipFlop(id, dsts)
		case '&':
			id = id[1:]
			mod = NewConjunction(id, dsts)
		default:
			mod = NewBroadcaster(id, dsts)
		}

		modules[id] = mod
	}

	for id, mod := range modules {
		for _, dst := range mod.Destinations() {
			if conj, ok := modules[dst].(Conjunction); ok {
				(*conj.memory)[id] = Low
			}
		}
	}

	return modules
}

func part1() {
	modules := parseModules()

	lows := 0
	highs := 0

	for i := 0; i < 1000; i++ {
		queue := []Signal{{Low, "button", "broadcaster"}}

		for len(queue) > 0 {
			signal := queue[0]
			queue = queue[1:]

			pulse := signal.pulse
			src := signal.src
			dst := signal.dst

			if pulse == High {
				highs++
			} else {
				lows++
			}

			mod, ok := modules[dst]
			if ok {
				mod.Process(src, pulse, &queue)
			}
		}
	}

	fmt.Println(lows * highs)
}

// rx gets its input from a single module which happens to be a conjunction.
// For this module to produce a Low pulse, all the modules that feed into it
// must send a High pulse at the same time.
// If we assume that these modules periodically output a High pulse, then we can
// calculate their period and then calculate the LCM of these periods to find
// the number of presses it will take for all of them to produce a High pulse at
// the same time, and that will be the answer to part 2.
func part2() {
	modules := parseModules()

	// The one conjunction that outputs to rx.
	beforeRX := ""
	for id, mod := range modules {
		if slices.Contains(mod.Destinations(), "rx") {
			beforeRX = id
		}
	}

	// The number of modules that output to beforeRX. This is used to make a
	// breaking condition in the loop below.
	n := 0
	for _, mod := range modules {
		for _, dst := range mod.Destinations() {
			if dst == beforeRX {
				n++
			}
		}
	}

	// List of minimum presses required for each of the modules that output to
	// beforeRX to produce a High pulse.
	pressesList := []int{}

	presses := 0

	for len(pressesList) < n {
		presses++
		queue := []Signal{{Low, "button", "broadcaster"}}

		for len(queue) > 0 {
			signal := queue[0]
			queue = queue[1:]

			pulse := signal.pulse
			src := signal.src
			dst := signal.dst

			if dst == beforeRX && pulse == High {
				pressesList = append(pressesList, presses)
			}

			mod, ok := modules[dst]
			if ok {
				mod.Process(src, pulse, &queue)
			}
		}
	}

	fmt.Println(aoc.LCM(pressesList))
}

func main() {
	part1() // 896998430
	part2() // 236095992539963
}

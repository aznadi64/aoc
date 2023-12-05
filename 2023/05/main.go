package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var lines = aoc.Lines(input)

type Range struct {
	dstStart int
	srcStart int
	len      int
}

type Map []Range

var maps []Map

func init() {
	for i := 0; i < len(lines); i++ {
		if !strings.HasSuffix(lines[i], " map:") {
			continue
		}

		m := Map{}

		for j := i + 1; j < len(lines); j++ {
			if lines[j] == "" {
				break
			}

			f := strings.Fields(lines[j])
			m = append(m, Range{
				aoc.Atoi(f[0]),
				aoc.Atoi(f[1]),
				aoc.Atoi(f[2]),
			})
		}

		maps = append(maps, m)
	}
}

func src2dst(m Map, src int) int {
	for _, r := range m {
		d := src - r.srcStart
		if 0 <= d && d < r.len {
			return r.dstStart + d
		}
	}
	return src
}

func dst2src(m Map, dst int) int {
	for _, r := range m {
		d := dst - r.dstStart
		if 0 <= d && d < r.len {
			return r.srcStart + d
		}
	}
	return dst
}

func part1() {
	seeds := []int{}
	for _, v := range strings.Fields(lines[0][7:]) {
		seeds = append(seeds, aoc.Atoi(v))
	}

	best := seeds[0]

	for i := 1; i < len(seeds); i++ {
		src := seeds[i]
		for _, m := range maps {
			src = src2dst(m, src)
		}
		if src < best {
			best = src
		}
	}

	fmt.Println(best)
}

type SeedRange struct {
	start int
	count int
}

func inRange(ranges []SeedRange, seed int) bool {
	for _, r := range ranges {
		if r.start <= seed && seed < r.start+r.count {
			return true
		}
	}
	return false
}

func part2() {
	seedRanges := []SeedRange{}
	f := strings.Fields(lines[0][7:])
	for i := 0; i < len(f); i += 2 {
		seedRanges = append(seedRanges, SeedRange{
			aoc.Atoi(f[i]),
			aoc.Atoi(f[i+1]),
		})
	}

	best := 0

	for {
		dst := best
		for i := len(maps) - 1; i >= 0; i-- {
			dst = dst2src(maps[i], dst)
		}
		if inRange(seedRanges, dst) {
			break
		}
		best++
	}

	fmt.Println(best)
}

func main() {
	part1() // 174137457
	part2() // 1493866
}

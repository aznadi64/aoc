package main

import (
	"container/heap"
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

//go:embed input
var input []byte

var (
	grid = aoc.Lines(input)
	size = len(grid)
)

type State struct {
	score int
	pos   Pos
	dir   Pos
}

type PQ []State

func (pq PQ) Len() int           { return len(pq) }
func (pq PQ) Less(i, j int) bool { return pq[i].score < pq[j].score }
func (pq PQ) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }
func (pq *PQ) Push(x any)        { *pq = append(*pq, x.(State)) }
func (pq *PQ) Pop() any {
	old := *pq
	n := len(old)
	state := old[n-1]
	*pq = old[0 : n-1]
	return state
}

type Pos struct{ x, y int }

var right = Pos{1, 0}

func valid(p Pos) bool        { return grid[p.y][p.x] != '#' }
func advance(p, dir Pos) Pos  { return Pos{p.x + dir.x, p.y + dir.y} }
func turn(dir Pos) (Pos, Pos) { return Pos{dir.y, dir.x}, Pos{-dir.y, -dir.x} }

func part1() {
	start := Pos{1, size - 2}
	end := Pos{size - 2, 1}
	type key struct{ pos, dir Pos }
	seen := map[key]bool{}
	pq := PQ{}
	heap.Push(&pq, State{score: 0, pos: start, dir: right})
	for len(pq) > 0 {
		s := heap.Pop(&pq).(State)
		if s.pos == end {
			fmt.Println(s.score)
			return
		}
		k := key{s.pos, s.dir}
		if seen[k] {
			continue
		}
		seen[k] = true
		next := advance(s.pos, s.dir)
		if valid(next) {
			heap.Push(&pq, State{score: s.score + 1, pos: next, dir: s.dir})
		}
		dir1, dir2 := turn(s.dir)
		heap.Push(&pq, State{score: s.score + 1000, pos: s.pos, dir: dir1})
		heap.Push(&pq, State{score: s.score + 1000, pos: s.pos, dir: dir2})
	}
}

func main() {
	part1() // 98416
}

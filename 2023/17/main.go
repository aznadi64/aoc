package main

import (
	"container/heap"
	_ "embed"
	"fmt"

	"github.com/aznadi64/aoc"
)

// https://pkg.go.dev/container/heap#example-package-PriorityQueue

type State struct {
	heatloss int
	pos      Pos
	dir      Pos
	straight int
}

type PQ []*State

func (pq PQ) Len() int {
	return len(pq)
}

func (pq PQ) Less(i, j int) bool {
	return pq[i].heatloss < pq[j].heatloss
}

func (pq PQ) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PQ) Push(x any) {
	*pq = append(*pq, x.(*State))
}

func (pq *PQ) Pop() any {
	old := *pq
	n := len(old)
	state := old[n-1]
	old[n-1] = nil // avoid memory leak
	*pq = old[0 : n-1]
	return state
}

//go:embed input
var input []byte

var (
	grid   = aoc.Grid(input)
	height = len(grid)
	width  = len(grid[0])
)

type Pos struct {
	x, y int
}

func isValid(p Pos) bool  { return p.x >= 0 && p.x < width && p.y >= 0 && p.y < height }
func move(p, dir Pos) Pos { return Pos{p.x + dir.x, p.y + dir.y} }

var (
	noDir = Pos{0, 0}
	down  = Pos{0, 1}
	right = Pos{1, 0}
)

func split(dir Pos) []Pos {
	if dir == noDir {
		return []Pos{right, down}
	}
	return []Pos{{dir.y, dir.x}, {-dir.y, -dir.x}}
}

type Key struct {
	pos      Pos
	dir      Pos
	straight int
}

func solveWith(minStraight, maxStraight int) {
	start := Pos{0, 0}
	end := Pos{width - 1, height - 1}
	seen := aoc.Set[Key]{}
	pq := PQ{}

	heap.Push(&pq, &State{
		heatloss: 0,
		pos:      start,
		dir:      noDir,
		straight: 0,
	})

	for len(pq) > 0 {
		state := heap.Pop(&pq).(*State)

		if state.pos == end && state.straight >= minStraight {
			fmt.Println(state.heatloss)
			break
		}

		key := Key{
			state.pos,
			state.dir,
			state.straight,
		}

		if seen.Has(key) {
			continue
		}

		seen.Add(key)

		if state.straight < maxStraight && state.dir != noDir {
			next := move(state.pos, state.dir)
			if isValid(next) {
				heap.Push(&pq, &State{
					state.heatloss + int(grid[next.y][next.x]) - 48,
					next,
					state.dir,
					state.straight + 1,
				})
			}
		}

		if state.straight >= minStraight || state.dir == noDir {
			for _, dir := range split(state.dir) {
				next := move(state.pos, dir)
				if isValid(next) {
					heap.Push(&pq, &State{
						state.heatloss + int(grid[next.y][next.x]) - 48,
						next,
						dir,
						1,
					})
				}
			}
		}
	}
}

func main() {
	solveWith(1, 3)  // 758
	solveWith(4, 10) // 892
}

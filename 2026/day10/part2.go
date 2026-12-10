package main

import (
	"container/heap"
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

// Priority queue code from official Go blog https://pkg.go.dev/container/heap#example-package-PriorityQueue

// An Item is something we manage in a priority queue.
type Item struct {
	value    [13]utils.Point // The value of the item; arbitrary.
	priority int             // The priority of the item in the queue.
	// The index is needed by update and is maintained by the heap.Interface methods.
	index int // The index of the item in the heap.
}

// A PriorityQueue implements heap.Interface and holds Items.
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// A* needs the lowest estimated total cost first, so this is a min-heap.
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

func heuristic(start, end [13]utils.Point) int {
	m := 0
	for i, r := range start {
		a := utils.Abs(r.X-end[i].X) + utils.Abs(r.Y-end[i].Y)
		if a > m {
			m = a
		}
	}

	return m
}

func astar(start [13]utils.Point, end [13]utils.Point, length int, grid [][]rune) int {

	scores := make(map[[13]utils.Point]int)
	scores[start] = 0

	pq := make(PriorityQueue, 1)
	pq[0] = &Item{
		value:    start,
		priority: heuristic(start, end),
		index:    0,
	}
	heap.Init(&pq)

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		v := item.value

		if item.priority != scores[v]+heuristic(v, end) {
			continue
		}

		if v == end {
			break
		}

		for _, d := range utils.Deltas {
			ngh := [13]utils.Point{}

			for i := range length {
				r := v[i]
				npos := utils.AddPoints(r, d)
				if grid[npos.X][npos.Y] != '#' {
					ngh[i] = npos
				} else {
					ngh[i] = v[i]
				}
			}

			if v == ngh {
				continue
			}

			new_score := scores[v] + 1
			old_score, ok := scores[ngh]
			if !ok || new_score < old_score {
				scores[ngh] = new_score
				item_ngh := &Item{
					value:    ngh,
					priority: new_score + heuristic(ngh, end),
				}
				heap.Push(&pq, item_ngh)
			}
		}
	}

	return scores[end]
}

func answer2(maze string) int {
	grid := utils.ParseMatrix(maze)

	robots := [13]utils.Point{}
	shelters := [13]utils.Point{}

	a := 0

	for j := range len(grid[0]) {
		for i := range len(grid) {
			p := utils.Point{X: i, Y: j}
			c := grid[i][j]
			switch c {
			case '@':
				robots[a] = p
			case 'S':
				shelters[a] = p
				a++
			}
		}
	}

	return astar(robots, shelters, a, grid)
}

func part2() {

	mazes := strings.Split(inputDay, "\r\n\r\n")

	res := 1

	for _, maze := range mazes {
		if maze != "" {
			res *= answer2(maze)
		}
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

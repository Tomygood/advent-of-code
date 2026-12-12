package main

import (
	"container/heap"
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

// An Item is something we manage in a priority queue.
type Item struct {
	value     utils.Point // The value of the item; arbitrary.
	direction rune
	priority  int // The priority of the item in the queue.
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

func coords_to_dir(i, j, l int) rune {
	if i == 0 {
		return 'u'
	}
	if j == 0 {
		return 'l'
	}
	if i == l-1 {
		return 'd'
	}
	if j == l-1 {
		return 'r'
	}
	return ' '
}

func Dijkstra_init(start utils.Point, grid [][]rune) map[rune]int {
	scores := make(map[utils.Point]int)
	scores[start] = 0

	pq := make(PriorityQueue, 1)
	pq[0] = &Item{
		value:    start,
		priority: 0,
		index:    0,
	}
	heap.Init(&pq)

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		v := item.value

		if item.priority != scores[v] {
			continue
		}

		for _, d := range utils.Deltas {
			ngh := utils.AddPoints(d, v)

			if ngh.X < 0 || ngh.Y < 0 || ngh.X >= len(grid) || ngh.Y >= len(grid) || grid[ngh.X][ngh.Y] == '#' {
				continue
			}

			new_score := scores[v] + 1
			old_score, ok := scores[ngh]
			if !ok || new_score < old_score {
				scores[ngh] = new_score
				item_ngh := &Item{
					value:    ngh,
					priority: new_score,
				}
				heap.Push(&pq, item_ngh)
			}
		}
	}

	res := map[rune]int{}
	for k := range scores {
		if k == start {
			continue
		}
		res[coords_to_dir(k.X, k.Y, len(grid))] = scores[k]
	}
	delete(res, ' ')
	return res
}

var delta_runes = [4]rune{'r', 'l', 'd', 'u'}

func invert(dir rune) rune {
	a := map[rune]rune{'r': 'l', 'l': 'r', 'u': 'd', 'd': 'u'}
	return a[dir]
}

func Dijkstra_nxt(start utils.Point, initial_direction rune, grid [][]rune, graph map[rune]map[rune]map[rune]int) map[rune]int {
	scores := make(map[utils.Point]map[rune]int)

	scores[start] = map[rune]int{initial_direction: 0}

	pq := make(PriorityQueue, 1)
	pq[0] = &Item{
		value:     start,
		direction: initial_direction,
		priority:  0,
		index:     0,
	}
	heap.Init(&pq)

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		v := item.value
		dir := item.direction
		cletter := grid[v.X][v.Y]

		if item.priority != scores[v][dir] {
			continue
		}

		for i, d := range utils.Deltas {
			ngh := utils.AddPoints(d, v)

			if ngh.X < 0 || ngh.Y < 0 || ngh.X >= len(grid) || ngh.Y >= len(grid) {
				continue
			}

			drune := delta_runes[i]
			dist, ok := graph[cletter][dir][drune]

			if !ok {
				continue
			}

			new_score := scores[v][dir] + dist + 1
			old_score, ok := scores[ngh][invert(drune)]
			if !ok || new_score < old_score {
				if scores[ngh] == nil {
					scores[ngh] = map[rune]int{invert(drune): new_score}
				} else {
					scores[ngh][invert(drune)] = new_score
				}
				item_ngh := &Item{
					value:     ngh,
					direction: invert(drune),
					priority:  new_score,
				}
				heap.Push(&pq, item_ngh)
			}
		}
	}

	res := map[rune]int{}
	for k, v := range scores {
		fletter := grid[k.X][k.Y]
		if k == start {
			continue
		}
		for dir, dist := range v {
			d := coords_to_dir(k.X, k.Y, len(grid))
			if d == ' ' {
				continue
			}
			final_path, ok := graph[fletter][dir][d]
			final_score := dist + final_path
			if ok && (final_score < res[d] || res[d] == 0) {
				res[d] = final_score
			}

		}
	}
	delete(res, initial_direction)
	return res
}

func part1() {

	lines := strings.Split(inputDay, "\r\n\r\n\r\n")

	expan := map[rune][][]rune{}
	mund := map[rune][][]rune{}

	for _, big := range lines {
		info := strings.Split(big, "\r\n\r\n")

		label := ' '
		fmt.Sscanf(info[0], "Room \"%c\"", &label)
		expan[label] = utils.ParseMatrix(info[1])
		mund[label] = utils.ParseMatrix(info[2])
	}

	initial_graph := map[rune]map[rune]map[rune]int{}
	n := len(mund['T'])

	for letter, maze := range mund {
		paths := map[rune]map[rune]int{}

		paths['l'] = Dijkstra_init(utils.Point{X: n / 2, Y: 0}, maze)
		paths['u'] = Dijkstra_init(utils.Point{X: 0, Y: n / 2}, maze)
		paths['r'] = Dijkstra_init(utils.Point{X: n / 2, Y: n - 1}, maze)
		paths['d'] = Dijkstra_init(utils.Point{X: n - 1, Y: n / 2}, maze)

		initial_graph[letter] = paths
	}

	for range 9 {

		new_graph := map[rune]map[rune]map[rune]int{}
		for letter, maze := range expan {
			paths := map[rune]map[rune]int{}

			paths['l'] = Dijkstra_nxt(utils.Point{X: n / 2, Y: 0}, 'l', maze, initial_graph)
			paths['u'] = Dijkstra_nxt(utils.Point{X: 0, Y: n / 2}, 'u', maze, initial_graph)
			paths['r'] = Dijkstra_nxt(utils.Point{X: n / 2, Y: n - 1}, 'r', maze, initial_graph)
			paths['d'] = Dijkstra_nxt(utils.Point{X: n - 1, Y: n / 2}, 'd', maze, initial_graph)

			new_graph[letter] = paths
		}
		initial_graph = new_graph
	}

	res := initial_graph['T']['l']['r']

	fmt.Println(res)
	utils.ToClipboard(res)
}

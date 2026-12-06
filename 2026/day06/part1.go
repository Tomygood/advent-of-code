package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

// Insert inserts Point el in dequeue queue based on points scores
func Insert(queue []int, scores map[int]int, el int) {
	if len(queue) == 0 {
		queue = []int{el}
	} else {
		start, end := 0, len(queue)-1

		for end-start > 1 {
			m := (end - start) / 2
			if scores[queue[m]] < scores[el] {
				start = m
			} else {
				end = m
			}
		}
		queue = append(queue[:start+1], queue[start:]...)
		queue[start] = el
	}
}

// Dijkstra returns the length of the shortest path from start to end, as well as a way to recreate paths to each points
func Dijkstra(start int, end int, neighs map[int]map[int]bool) (map[int]int, map[int]int) {
	came_from := make(map[int]int)
	scores := make(map[int]int)

	scores[start] = 0

	pqueue := []int{start}

	for len(pqueue) > 0 {
		fmt.Println(pqueue)
		v := pqueue[0]
		pqueue = pqueue[1:]
		for d := range neighs[v] {
			ngh := d
			_, ok := came_from[ngh]
			new_score := scores[v] + 1
			if !ok || scores[ngh] > new_score {
				came_from[ngh] = v
				scores[ngh] = new_score
				fmt.Println(v, pqueue, came_from)
				pqueue = append(pqueue, v)
				fmt.Println(v, pqueue, came_from)
			}
		}

	}
	return scores, came_from
}

func part1() {

	lines := utils.Lines(inputDay)

	conn := map[int]map[int]bool{}

	for _, line := range lines {
		a, s := 0, ""

		fmt.Sscanf(line, "%d-%s", &a, &s)
		conns := strings.SplitSeq(s, ",")
		for node := range conns {
			b := utils.Atoi(node)
			if conn[a] == nil {
				conn[a] = map[int]bool{}
			}
			if conn[b] == nil {
				conn[b] = map[int]bool{}
			}
			conn[a][b] = true
			conn[b][a] = true
		}
	}

	edges := 0

	corner := 0
	for k, v := range conn {
		if len(v) == 3 {
			edges++
		}
		if len(v) == 2 {
			corner = k
		}
	}

	dist := 0
	seen := map[int]bool{}

	common := 0
	// Move in a diagonal line until center has been reached
	for dist != (edges/8)+1 {
		a, b := 0, 0
		for k := range conn[corner] {
			if !seen[k] {
				if a == 0 {
					a = k
				} else {
					b = k
				}
			}
		}

		for k := range conn[a] {
			if k != corner && conn[b][k] {
				common = k
			}
		}
		corner = common
		seen[a] = true
		seen[b] = true
		dist++
	}

	fmt.Println(common)
	utils.ToClipboard(common)
}

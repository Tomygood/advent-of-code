package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func line_coords(start int, nxt int, conn map[int]map[int]bool, grid map[int]utils.Point) (int, int) {
	// Computes the coordinates of the line starting at edge start and going towards nxt
	edge_line := len(conn[start]) == 2

	// next_line and nxt_nxt keep track of the next line to compute after this one
	next_line := 0
	for k := range conn[start] {
		_, err := grid[k]
		if k != nxt && !err {
			next_line = k
		}
	}

	nxt_nxt := 0
	for k := range conn[next_line] {
		if conn[nxt][k] && k != start {
			nxt_nxt = k
		}
	}

	or := grid[start]
	grid[nxt] = utils.Point{X: or.X + 1, Y: or.Y}
	start = nxt

	flag := false

	for !flag {
		for k := range conn[start] {
			if _, err := grid[k]; err {
				continue
			}
			if (len(conn[k]) == 3 && !edge_line) || len(conn[k]) == 2 {
				flag = true
				nxt = k
				break
			}

			if !edge_line {
				for k2 := range conn[k] {
					if k2 == start {
						continue
					}
					if _, err := grid[k2]; err {
						nxt = k
						break
					}
				}
			} else {
				if len(conn[k]) == 3 {
					nxt = k
					break
				}
			}
		}
		or = grid[start]
		if nxt == 0 {
			break
		}
		grid[nxt] = utils.Point{X: or.X + 1, Y: or.Y}

		start = nxt

	}

	return next_line, nxt_nxt
}

func part2() {

	target_one := utils.Point{X: 47, Y: 30}
	target_two := utils.Point{X: 29, Y: 59}
	target_three := utils.Point{X: 56, Y: 35}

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

	corners := []int{}
	for k, v := range conn {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}

	grid := map[int]utils.Point{}

	found := false

	for _, origin := range corners {

		// Directions from corner
		directions := []int{}

		for k := range conn[origin] {
			if len(conn[k]) == 3 {
				directions = append(directions, k)
			}
		}

		for _, direction := range directions {

			// Set two initial points and compute the coordinates of every line that follows
			grid = map[int]utils.Point{}
			grid[origin] = utils.Point{X: 0, Y: 0}

			nxt_start := origin
			nxt_nxt := direction
			old_start := -1

			for old_start != 0 {
				old_start = nxt_start
				nxt_start, nxt_nxt = line_coords(nxt_start, nxt_nxt, conn, grid)
				grid[nxt_start] = utils.Point{X: 0, Y: grid[old_start].Y + 1}
			}

			// Shift the grid according to the required coordinates of 1
			one := grid[1]
			for k, v := range grid {
				grid[k] = utils.AddPoints(utils.Point{X: v.X - one.X, Y: v.Y - one.Y}, target_one)
			}

			if grid[2] == target_two && grid[3] == target_three {
				fmt.Printf("%d,%d\n", grid[2026].X, grid[2026].Y)
				found = true
				break
			}
		}

		if found {
			break
		}
	}
}

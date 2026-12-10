package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func dijkstra(start utils.Point, end utils.Point, grid [][]rune) int {
	scores := make(map[utils.Point]int)

	scores[start] = 0

	pqueue := []utils.Point{start}
	for len(pqueue) > 0 {
		v := pqueue[0]
		pqueue = pqueue[1:]

		if v == end {
			break
		}

		for _, d := range utils.Deltas {
			ngh := utils.AddPoints(d, v)
			if grid[ngh.X][ngh.Y] != '#' {
				new_score := scores[v] + 1
				old_score, ok := scores[ngh]
				if !ok || old_score > new_score {
					scores[ngh] = new_score
					pqueue = append(pqueue, ngh)
				}

			}
		}
	}
	return scores[end]
}

func answer(maze string) int {
	grid := utils.ParseMatrix(maze)

	robots := []utils.Point{}
	shelters := []utils.Point{}

	for j := range len(grid[0]) {
		for i := range len(grid) {
			p := utils.Point{X: i, Y: j}
			c := grid[i][j]
			switch c {
			case '@':
				robots = append(robots, p)
			case 'S':
				shelters = append(shelters, p)
			}
		}
	}

	res := 0

	for n, robot := range robots {
		res += dijkstra(robot, shelters[n], grid)
	}

	return res
}

func part1() {

	mazes := strings.Split(inputDay, "\r\n\r\n")

	res := 1

	for _, maze := range mazes {
		if maze != "" {
			res *= answer(maze)
		}
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

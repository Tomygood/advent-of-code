package main

import (
	_ "embed"
	"fmt"

	"github.com/Tomygood/advent-of-code/utils"
)

func part1() {

	grid := utils.ParseMatrix(inputDay)

	res := 0
	n := len(grid)
	m := len(grid[0])

	for x, line := range grid {
		for y, c := range line {
			if c != '#' {
				continue
			}
			for y2 := y + 1; y2 < m; y2++ {
				if line[y2] == '#' {
					x2 := x + y2 - y
					if x2 < n && grid[x2][y] == '#' && grid[x2][y2] == '#' {
						res++
					}
				}
			}
		}
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

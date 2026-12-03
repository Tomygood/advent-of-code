package main

import (
	_ "embed"
	"fmt"

	"github.com/Tomygood/advent-of-code/utils"
)

func part2() {

	grid := utils.ParseMatrix(inputDay)

	res := 0
	n := len(grid)
	m := len(grid[0])

	for x, line := range grid {
		for y, c := range line {
			if c != '#' {
				continue
			}
			for x2 := x; x2 < n; x2++ {
				for y2 := y + 1; y2 < m; y2++ {
					if grid[x2][y2] == '#' {
						if x+y2-y >= n || y-(x2-x) < 0 || x2+y2-y >= n || y2-(x2-x) < 0 {
							continue
						}
						if grid[x+y2-y][y-(x2-x)] == '#' && grid[x2+y2-y][y2-(x2-x)] == '#' {
							res++
						}
					}
				}
			}
		}
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

package main

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/Tomygood/advent-of-code/utils"
)

func taken_sides(i, j int, grid [][]rune) (map[string]bool, map[string]bool) {
	walls := map[string]bool{}
	traces := map[string]bool{}

	up_walls := []rune{'#', 'J', 'L'}
	right_walls := []rune{'#', 'L', 'F'}
	left_walls := []rune{'#', 'J', '7'}
	down_walls := []rune{'#', 'F', '7'}

	if i <= 0 || slices.Contains(up_walls, grid[i-1][j]) || grid[i-1][j] == '-' {
		walls["up"] = true
	}

	if i > 0 && grid[i-1][j] != '#' && (slices.Contains(down_walls, grid[i-1][j]) || grid[i-1][j] == '|') {
		traces["up"] = true
	}

	if j <= 0 || slices.Contains(left_walls, grid[i][j-1]) || grid[i][j-1] == '|' {
		walls["left"] = true
	}

	if j > 0 && grid[i][j-1] != '#' && (slices.Contains(right_walls, grid[i][j-1]) || grid[i][j-1] == '-') {
		traces["left"] = true
	}

	if i >= len(grid)-1 || slices.Contains(down_walls, grid[i+1][j]) || grid[i+1][j] == '-' {
		walls["down"] = true
	}

	if i < len(grid)-1 && grid[i+1][j] != '#' && (slices.Contains(up_walls, grid[i+1][j]) || grid[i+1][j] == '|') {
		traces["down"] = true
	}

	if j >= len(grid)-1 || slices.Contains(right_walls, grid[i][j+1]) || grid[i][j+1] == '|' {
		walls["right"] = true
	}

	if j < len(grid)-1 && grid[i][j+1] != '#' && (slices.Contains(left_walls, grid[i][j+1]) || grid[i][j+1] == '-') {
		traces["right"] = true
	}

	return walls, traces
}

func part1() {

	grid := utils.ParseMatrix(inputDay)
	changes := -1

	for changes != 0 {
		changes = 0

		for i, line := range grid {
			for j, char := range line {
				if char == '.' {
					walls, traces := taken_sides(i, j, grid)

					// F Shape
					if walls["left"] && walls["up"] && !walls["right"] && !walls["down"] {
						//fmt.Println("F", i, j)
						grid[i][j] = 'F'
						changes++
						continue
					}

					if traces["right"] && traces["down"] {
						//fmt.Println("F", i, j)
						grid[i][j] = 'F'
						changes++
						continue
					}

					// J Shape

					if walls["right"] && walls["down"] && !walls["left"] && !walls["up"] {
						//fmt.Println("J", i, j)
						grid[i][j] = 'J'
						changes++
						continue
					}

					if traces["left"] && traces["up"] {
						//fmt.Println("J", i, j)
						grid[i][j] = 'J'
						changes++
						continue
					}

					// 7 Shape

					if walls["up"] && walls["right"] && !walls["left"] && !walls["down"] {
						//fmt.Println("7", i, j)
						//fmt.Println(walls, traces)
						grid[i][j] = '7'
						changes++
						continue
					}

					if traces["left"] && traces["down"] {
						//fmt.Println("7", i, j, "b")
						grid[i][j] = '7'
						changes++
						continue
					}

					// L

					if walls["left"] && walls["down"] && !walls["right"] && !walls["up"] {
						//fmt.Println("L", i, j)
						grid[i][j] = 'L'
						changes++
						continue
					}

					if traces["up"] && traces["right"] {
						//fmt.Println("L", i, j)
						grid[i][j] = 'L'
						changes++
						continue
					}

					// -

					if walls["up"] && walls["down"] && !walls["left"] && !walls["right"] {
						//fmt.Println("-", i, j)
						grid[i][j] = '-'
						changes++
						continue
					}

					if traces["left"] && traces["right"] {
						//fmt.Println("-", i, j)
						grid[i][j] = '-'
						changes++
						continue
					}

					// |

					if walls["right"] && walls["left"] && !walls["up"] && !walls["down"] {
						//fmt.Println("|", i, j)
						grid[i][j] = '|'
						changes++
						continue
					}

					if traces["down"] && traces["up"] {
						//fmt.Println("|", i, j)
						grid[i][j] = '|'
						changes++
						continue
					}
				}
			}
		}

	}

	seconds := map[rune]int{'J': 13, 'L': 11, '7': 7, 'F': 5, '-': 3, '|': 2}

	res := 0
	for i, line := range grid {
		for j, c := range line {
			//fmt.Println(string(c), seconds[c]*(i+1+(j)*1000))
			res += seconds[c] * (i + 1 + (j)*1000)
		}
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

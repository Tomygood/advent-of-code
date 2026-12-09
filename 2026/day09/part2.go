package main

import (
	_ "embed"
	"fmt"

	"github.com/Tomygood/advent-of-code/utils"
)

func taken_walls(i, j int, grid [][]rune) map[string]bool {
	walls := map[string]bool{}

	if i <= 0 || grid[i-1][j] == '#' || grid[i-1][j] == 'J' || grid[i-1][j] == 'L' || grid[i-1][j] == '-' {
		walls["up"] = true
	}

	if j <= 0 || grid[i][j-1] == '#' || grid[i][j-1] == 'J' || grid[i][j-1] == '7' || grid[i][j-1] == '|' {
		walls["left"] = true
	}

	if i >= len(grid)-1 || grid[i+1][j] == '#' || grid[i+1][j] == 'F' || grid[i+1][j] == '7' || grid[i+1][j] == '-' {
		walls["down"] = true
	}

	if j >= len(grid)-1 || grid[i][j+1] == '#' || grid[i][j+1] == 'L' || grid[i][j+1] == 'F' || grid[i][j+1] == '|' {
		walls["right"] = true
	}

	return walls
}

func possible_shapes(i int, j int, grid [][]rune) []rune {
	walls := taken_walls(i, j, grid)
	res := []rune{}

	// F Shape
	if !walls["right"] && !walls["down"] {
		res = append(res, 'F')
	}

	// J Shape

	if !walls["left"] && !walls["up"] {
		res = append(res, 'J')
	}

	// 7 Shape

	if !walls["left"] && !walls["down"] {
		res = append(res, '7')
	}

	// L

	if !walls["right"] && !walls["up"] {
		res = append(res, 'L')
	}

	// -

	if !walls["left"] && !walls["right"] {
		res = append(res, '-')
	}

	// |

	if !walls["up"] && !walls["down"] {
		res = append(res, '|')
	}

	return res
}

func forms_loop(grid [][]rune, walls int) bool {
	start := utils.Point{X: 0, Y: 0}
	seen := map[utils.Point]bool{}
	seen[start] = true

	flag := false
	current := start
	for !flag || current != start {
		if current.X < 0 || current.Y < 0 || current.X >= len(grid) || current.Y >= len(grid) {
			return false
		}

		//fmt.Println(current)

		flag = true
		seen[current] = true
		p1, p2 := utils.Point{X: 0, Y: 0}, utils.Point{X: 0, Y: 0}
		switch grid[current.Y][current.X] {
		case 'F':
			p1 = utils.Point{X: current.X + 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y + 1}
		case 'J':
			p1 = utils.Point{X: current.X - 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y - 1}
		case '7':
			p1 = utils.Point{X: current.X - 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y + 1}
		case 'L':
			p1 = utils.Point{X: current.X + 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y - 1}
		case '-':
			p1 = utils.Point{X: current.X - 1, Y: current.Y}
			p2 = utils.Point{X: current.X + 1, Y: current.Y}
		case '|':
			p1 = utils.Point{X: current.X, Y: current.Y + 1}
			p2 = utils.Point{X: current.X, Y: current.Y - 1}
		case '#':
			return false
		}

		//fmt.Println(string(grid[current.Y][current.X]), p1, p2)
		//fmt.Scanln()

		if !seen[p1] {
			current = p1
			continue
		}
		if !seen[p2] {
			current = p2
			continue
		}
		if p1 == start || p2 == start {
			break
		}
		return false
	}
	return walls == len(seen)
}

func problem(i int, j int, grid [][]rune) bool {
	for _, d := range utils.Deltas {
		x := i + d.X
		y := j + d.Y
		if x < 0 || y < 0 || x >= len(grid) || y >= len(grid) {
			continue
		}
		walls := taken_walls(x, y, grid)
		switch grid[x][y] {
		case 'F':
			if walls["right"] || walls["down"] {
				return true
			}
		case 'L':
			if walls["right"] || walls["up"] {
				return true
			}
		case 'J':
			if walls["left"] || walls["up"] {
				return true
			}
		case '7':
			if walls["left"] || walls["down"] {
				return true
			}
		case '-':
			if walls["right"] || walls["left"] {
				return true
			}
		case '|':
			if walls["up"] || walls["down"] {
				return true
			}

		}
	}
	return false
}

func has_closed_loop(grid [][]rune, walls int) bool {
	seen := map[utils.Point]bool{}
	for i := range len(grid) {
		for j := range len(grid) {
			if seen[utils.Point{X: i, Y: j}] {
				continue
			}

			s, ans := has_closed_loop_point(grid, walls, utils.Point{X: i, Y: j})
			if ans {
				return true
			}
			for k := range s {
				seen[k] = true
			}
		}
	}
	return false
}

func has_closed_loop_point(grid [][]rune, walls int, start utils.Point) (map[utils.Point]bool, bool) {
	seen := map[utils.Point]bool{}
	seen[start] = true

	flag := false
	current := start
	for !flag || current != start {

		//fmt.Println(current)

		flag = true
		seen[current] = true
		p1, p2 := start, start
		switch grid[current.Y][current.X] {
		case 'F':
			p1 = utils.Point{X: current.X + 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y + 1}
		case 'J':
			p1 = utils.Point{X: current.X - 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y - 1}
		case '7':
			p1 = utils.Point{X: current.X - 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y + 1}
		case 'L':
			p1 = utils.Point{X: current.X + 1, Y: current.Y}
			p2 = utils.Point{X: current.X, Y: current.Y - 1}
		case '-':
			p1 = utils.Point{X: current.X - 1, Y: current.Y}
			p2 = utils.Point{X: current.X + 1, Y: current.Y}
		case '|':
			p1 = utils.Point{X: current.X, Y: current.Y + 1}
			p2 = utils.Point{X: current.X, Y: current.Y - 1}
		case '#':
		case '.':
			return seen, false
		}

		//fmt.Println(string(grid[current.Y][current.X]), p1, p2)
		//fmt.Scanln()

		if !seen[p1] {
			current = p1
			continue
		}
		if !seen[p2] {
			current = p2
			continue
		}
		if p1 == start || p2 == start {
			break
		}
		return seen, true
	}
	//fmt.Println(len(seen), walls)
	return seen, walls != len(seen) && len(seen) != 1
}

func figure(grid [][]rune, damaged []utils.Point, next int, walls int) (bool, [][]rune) {
	if next >= len(damaged) {
		return forms_loop(grid, walls), grid
	}
	pi, pj := damaged[next].X, damaged[next].Y
	pos := possible_shapes(pi, pj, grid)

	// fmt.Println(pi, pj)
	// for _, p := range pos {
	// 	fmt.Print(string(p))
	// }
	// fmt.Println()
	// utils.PrintMatrix(grid)

	// fmt.Scanln()
	for _, un := range pos {
		grid[pi][pj] = un
		if problem(pi, pj, grid) {
			continue
		}

		if has_closed_loop(grid, walls) {
			continue
		}
		a, nstep := figure(grid, damaged, next+1, walls)
		if a {
			return true, nstep
		}
	}
	grid[pi][pj] = '.'
	return false, grid
}

func part2() {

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

						grid[i][j] = 'F'
						changes++
						continue
					}

					if traces["right"] && traces["down"] {

						grid[i][j] = 'F'
						changes++
						continue
					}

					// J Shape

					if walls["right"] && walls["down"] && !walls["left"] && !walls["up"] {

						grid[i][j] = 'J'
						changes++
						continue
					}

					if traces["left"] && traces["up"] {

						grid[i][j] = 'J'
						changes++
						continue
					}

					// 7 Shape

					if walls["up"] && walls["right"] && !walls["left"] && !walls["down"] {

						grid[i][j] = '7'
						changes++
						continue
					}

					if traces["left"] && traces["down"] {

						grid[i][j] = '7'
						changes++
						continue
					}

					// L

					if walls["left"] && walls["down"] && !walls["right"] && !walls["up"] {

						grid[i][j] = 'L'
						changes++
						continue
					}

					if traces["up"] && traces["right"] {

						grid[i][j] = 'L'
						changes++
						continue
					}

					// -

					if walls["up"] && walls["down"] && !walls["left"] && !walls["right"] {

						grid[i][j] = '-'
						changes++
						continue
					}

					if traces["left"] && traces["right"] {

						grid[i][j] = '-'
						changes++
						continue
					}

					// |

					if walls["right"] && walls["left"] && !walls["up"] && !walls["down"] {

						grid[i][j] = '|'
						changes++
						continue
					}

					if traces["down"] && traces["up"] {
						grid[i][j] = '|'
						changes++
						continue
					}
				}
			}
		}

	}

	seconds := map[rune]int{'J': 13, 'L': 11, '7': 7, 'F': 5, '-': 3, '|': 2}

	damaged := []utils.Point{}
	w := 0
	for i, line := range grid {
		for j, c := range line {
			if c == '.' {
				damaged = append(damaged, utils.Point{X: i, Y: j})
			}
			if c != '#' {
				w++
			}
		}
	}
	t, final := figure(grid, damaged, 0, w)

	if !t {
		fmt.Println("NOT FOUND WARNING")
	}
	res := 0
	for i, line := range final {
		for j, c := range line {
			res += seconds[c] * (i + 1 + (j)*1000)
		}
	}

	fmt.Println(res)

	utils.ToClipboard(res)
}

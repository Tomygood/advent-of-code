package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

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

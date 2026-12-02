package main

import (
	_ "embed"
	"fmt"

	"github.com/Tomygood/advent-of-code/utils"
)

func part1() {

	order := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	pos := 0
	res := 0
	n := len(order)

	for _, c := range inputDay {

		char := rune(c)

		if pos < order[char] {
			res += order[char] - pos
		} else {
			res += order[char] + n - pos
		}

		pos = order[char]
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

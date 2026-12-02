package main

import (
	_ "embed"
	"fmt"

	"github.com/Tomygood/advent-of-code/utils"
)

func Occurences[L string](l L) map[rune]int {
	res := map[rune]int{}
	for _, el := range l {
		res[el]++
	}
	return res
}

func part2() {

	n := 6
	or := [6]rune{'r', 'o', 'y', 'g', 'b', 'v'}

	all := Occurences(inputDay)
	pos := 0
	res := 0

	for range inputDay {
		for dist := range n {
			next_i := utils.Mod(pos-dist, n)
			c := or[next_i]
			if all[c] != 0 {
				res += n - dist
				all[c] -= 1
				pos = next_i
				break
			}
		}
	}
	fmt.Println(res)
	utils.ToClipboard(res)
}

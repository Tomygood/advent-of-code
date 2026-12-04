package main

import (
	_ "embed"
	"fmt"

	"github.com/Tomygood/advent-of-code/utils"
)

func checkCode(inst []int, code string) bool {
	l := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	a := 0
	for _, c := range code {
		if c != '?' && l[inst[a]] != c {
			return false
		}
		a = (a + 1) % len(inst)
	}

	return true
}

func part1() {

	lines := utils.Lines(inputDay)
	res := 0

	for _, code := range lines {
		testing := []int{0}

		for !checkCode(testing, code) {

			testing[len(testing)-1] += 1
			curr := len(testing) - 1
			for testing[curr] == 6 {
				testing[curr] = 0
				if curr == 0 {
					testing = append(testing, 0)
				} else {
					testing[curr-1] += 1
					curr = curr - 1
				}
			}

		}
		res += len(testing)
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

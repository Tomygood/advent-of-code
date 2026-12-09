package main

import (
	_ "embed"
	"fmt"
	"slices"

	"github.com/Tomygood/advent-of-code/utils"
)

func part1() {

	lines := utils.Lines(inputDay)

	seed := ""
	length := 0
	start := 0

	fmt.Sscanf(lines[0], "Seed: %s", &seed)
	fmt.Sscanf(lines[1], "Password start: %d", &start)
	fmt.Sscanf(lines[2], "Password length: %d", &length)

	np := []byte(seed)
	pointer := 0
	add_len := 1

	for len(np) <= start+length {
		to_add := slices.Clone(np[pointer : pointer+add_len])
		slices.Reverse(to_add)
		np = append(np, to_add...)

		pointer++
		add_len++
	}

	res := string(np[start-1 : start+length-1])

	fmt.Println(res)
	utils.ToClipboard(res)
}

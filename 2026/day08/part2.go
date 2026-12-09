package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func figure(index int, seed string) byte {
	if index < len(seed) {
		return byte(seed[index])
	}
	index -= len(seed)

	t := int((math.Floor(math.Sqrt(8*float64(index)+1)) - 1) / 2)

	return figure(t+(t+1)*(t+2)/2-1-index, seed)
}

func part2() {

	lines := utils.Lines(inputDay)

	seed := ""
	length := 0
	start := 0

	fmt.Sscanf(lines[0], "Seed: %s", &seed)
	fmt.Sscanf(lines[1], "Password start: %d", &start)
	fmt.Sscanf(lines[2], "Password length: %d", &length)
	start += 100000000000000

	var res strings.Builder
	for i := start - 1; i < start+length-1; i++ {
		res.WriteString(string(figure(i, seed)))
	}

	fmt.Println(res.String())
	utils.ToClipboard(res.String())
}

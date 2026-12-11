package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func part1() {

	lines := utils.Lines(inputDay)

	acc := 2026

	for _, line := range lines {
		i := strings.Split(line, "if")

		d := 0
		plus := true
		fmt.Sscanf(i[0], "acc = acc + %d", &d)
		if d == 0 {
			plus = false
			fmt.Sscanf(i[0], "acc = %d - acc", &d)
		}

		if len(i) == 2 {
			gt := true
			thresh := 0
			fmt.Sscanf(i[1], " acc > %d", &thresh)
			if thresh == 0 {
				gt = false
				fmt.Sscanf(i[1], " acc < %d", &thresh)
			}
			if (gt && acc > thresh) || (!gt && acc < thresh) {
				if plus {
					acc += d
				} else {
					acc = d - acc
				}
			}
			continue
		}

		if plus {
			acc += d
		} else {
			acc = d - acc
		}

	}
	res := acc

	fmt.Println(res)
	utils.ToClipboard(res)
}

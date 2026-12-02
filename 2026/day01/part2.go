package main

import (
	_ "embed"
	"fmt"
	"strings"
)

func part2() {

	lines := strings.Split(inputDay, "\r\n")
	var res []string
	for _, line := range lines {
		res = append(res, line)
	}

	occ := Occurences(lines)

	a, b, c := "", "", ""
	ma, mb, mc := int(^uint(0)>>1), int(^uint(0)>>1), int(^uint(0)>>1)

	for k, v := range occ {
		if k == "" {
			continue
		}
		if v < ma {
			if v < mb {
				a = b
				ma = mb
				if v < mc {
					b = c
					mb = mc
					c = k
					mc = v
					continue
				}
				b = k
				mb = v
				continue
			}
			a = k
			ma = v
		}
	}

	fmt.Println(Atoi(a) * Atoi(b) * Atoi(c))
}

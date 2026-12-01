package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

func Atoi(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func Occurences(L []string) map[string]int {
	res := map[string]int{}
	for _, el := range L {
		res[el]++
	}
	return res
}

func part1() {

	lines := strings.Split(inputDay, "\r\n")
	var res []string
	for _, line := range lines {
		res = append(res, line)
	}

	occ := Occurences(lines)

	a, b, c := "", "", ""
	ma, mb, mc := 0, 0, 0

	for k, v := range occ {
		if v > ma {
			if v > mb {
				a = b
				ma = mb
				if v > mc {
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

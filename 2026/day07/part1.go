package main

import (
	_ "embed"
	"fmt"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func part1() {

	lines := utils.Lines(inputDay)
	//fmt.Println(lines)

	m := map[string]string{}

	for _, line := range lines {
		letter, pos := "", ""
		l := strings.Split(line, " is ")
		letter = l[0]
		pos = l[1]
		m[letter] = pos
	}

	rp := map[string]utils.Point{}
	rp["SHOVEL"] = utils.Point{X: 0, Y: 0}

	for rp["SHOVEL"].X == 0 {
		for k, v := range m {
			//fmt.Println(m, rp)
			//fmt.Println(k, v)
			x, y := 0, 0
			fmt.Sscanf(v, "at %d,%d", &x, &y)

			if x != 0 && y != 0 {
				//fmt.Println("Adding raw", k)
				rp[k] = utils.Point{X: x, Y: y}
				delete(m, k)
				continue
			}

			a := ""
			fmt.Sscanf(v, "%d,%d from %s", &x, &y, &a)
			if x != 0 && y != 0 && a != "" {
				if _, ok := rp[a]; ok {
					//fmt.Println("Adding rel", k)
					rp[k] = utils.Point{X: rp[a].X + x, Y: rp[a].Y + y}
					delete(m, k)
					continue
				} else {
					//fmt.Println("Incomplete", k)
					continue
				}
			}

			b := ""
			fmt.Sscanf(v, "between %s and %s", &a, &b)

			if a != "" && b != "" {
				if _, ok := rp[a]; ok {
					if _, ok := rp[b]; ok {
						//fmt.Println("Adding mid", k)
						rp[k] = utils.Point{X: (rp[a].X + rp[b].X) / 2, Y: (rp[a].Y + rp[b].Y) / 2}
						delete(m, k)
						continue
					}
				}
				//fmt.Println("Incomplete", k)
				continue
			}

			//fmt.Println(k, v, "unrecognized :((")
		}

	}

	res := 0

	fmt.Printf("%d,%d\n", rp["SHOVEL"].X, rp["SHOVEL"].Y)
	utils.ToClipboard(res)
}

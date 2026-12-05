package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func findComb(lines []string, left int, found map[int]bool, display int) {

	found[display] = true

	if left == 0 {
		return
	}

	bdisp := display
	for _, button := range lines {

		if button[1] == '*' {
			a := 0
			fmt.Sscanf(button, "[*%d]", &a)
			display = display * a
		} else if button[1] == '/' {
			a := 0
			fmt.Sscanf(button, "[/%d]", &a)
			display = display / a

		} else if button == "[oct]" {
			display = utils.Atoi(strconv.FormatInt(int64(display), 8))
		} else if button == "[bksp]" {
			display = display / 10
		} else {
			a, b := 0, 0
			n, _ := fmt.Sscanf(button, "[%d->%d]", &a, &b)

			if n == 1 {
				display = utils.ConcatInts(display, a)
			} else {
				d := []byte(strconv.Itoa(display))
				for e, c := range d {
					if c == strconv.Itoa(a)[0] {
						d[e] = strconv.Itoa(b)[0]
					}
				}
				display = utils.Atoi(string(d))
			}

		}

		findComb(lines, left-1, found, display)
		display = bdisp
	}

}

func part1() {

	inputDay = strings.TrimSuffix(inputDay, "\r\n")
	lines := strings.Split(inputDay, " ")

	found := map[int]bool{}

	findComb(lines, 3, found, 0)

	res := 0

	for k := range found {
		res += k
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

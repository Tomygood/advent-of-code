package main

import (
	_ "embed"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

type Line struct {
	d      int
	plus   bool
	gt     int
	thresh int
}

func create_struct(lines []string) []Line {

	res := []Line{}
	for _, line := range lines {
		l := Line{gt: 0}
		i := strings.Split(line, "if")

		d := 0
		plus := true
		fmt.Sscanf(i[0], "acc = acc + %d", &d)
		if d == 0 {
			plus = false
			fmt.Sscanf(i[0], "acc = %d - acc", &d)
		}

		l.d = d
		l.plus = plus

		if len(i) == 2 {
			gt := true
			thresh := 0
			fmt.Sscanf(i[1], " acc > %d", &thresh)
			if thresh == 0 {
				gt = false
				fmt.Sscanf(i[1], " acc < %d", &thresh)
			}
			l.thresh = thresh
			if gt {
				l.gt = 1
			} else {
				l.gt = -1
			}
		}
		res = append(res, l)
	}

	return res
}

func part2() {

	lines := utils.Lines(inputDay)

	instr := create_struct(lines)

	slices.Reverse(instr)

	ranges := [][2]int{{2026, 2026}}

	for _, line := range instr {
		n_ranges := [][2]int{}
		for _, k := range ranges {
			low := k[0]
			high := k[1]

			n_low := low
			n_high := high
			if line.plus {
				n_low = low - line.d
				n_high = high - line.d
			} else {
				n_low = line.d - high
				n_high = line.d - low
			}

			if line.gt == -1 {
				n_high = min(n_high, line.thresh-1)
			}

			if line.gt == 1 {
				n_low = max(n_low, line.thresh+1)
			}

			if n_low <= n_high {
				n_ranges = append(n_ranges, [2]int{n_low, n_high})
			}

			if line.gt == -1 && high >= max(low, line.thresh) {
				n_ranges = append(n_ranges, [2]int{max(low, line.thresh), high})
			}

			if line.gt == 1 && low <= min(high, line.thresh) {
				n_ranges = append(n_ranges, [2]int{low, min(high, line.thresh)})
			}
		}

		sort.Slice(n_ranges, func(i, j int) bool {
			return n_ranges[i][0] < n_ranges[j][0]
		})

		i := 0

		for true {
			if i+1 >= len(n_ranges) {
				break
			}
			r1 := n_ranges[i]
			r2 := n_ranges[i+1]

			if r2[0] <= r1[1]+1 {
				n_ranges = append(n_ranges[:i], n_ranges[i+1:]...)
				n_ranges[i] = [2]int{r1[0], max(r1[1], r2[1])}
			} else {
				i++
			}
		}

		ranges = n_ranges
	}

	res := 0
	for _, r := range ranges {
		res += r[1] - r[0] + 1
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

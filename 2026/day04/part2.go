package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"

	"github.com/Tomygood/advent-of-code/utils"
)

func part2() {
	code := ""
	for _, c := range inputDay {
		if c != '\r' && c != '\n' {
			code += string(c)
		}
	}

	res := 0

	for size := 1; size < len(code); size++ {
		numBlocks := int(math.Ceil(float64(len(code)) / float64(size)))
		blocks := []string{}

		for i := range numBlocks {
			start := i * size
			end := (i + 1) * size

			padding := ""
			if end > len(code) {
				end = len(code)
				padding = strings.Repeat("?", end-len(code))
			}

			block := code[start:end] + padding
			blocks = append(blocks, block)
		}

		elv_block := strings.Repeat("?", size)
		flag := true

		for _, b := range blocks {
			for i := range b {
				if b[i] != '?' {
					if elv_block[i] != '?' && b[i] != elv_block[i] {
						flag = false
						break
					} else {
						old_elv := []rune(elv_block)
						block_slice := []rune(b)
						old_elv[i] = block_slice[i]
						elv_block = string(old_elv)
					}
				}
			}
			if !flag {
				break
			}
		}

		if flag {
			res = size
			break
		}

	}
	fmt.Println(res)
	utils.ToClipboard(res)
}

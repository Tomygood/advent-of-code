package main

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/Tomygood/advent-of-code/utils"
)

func findBarCode(code string) int {
	res := 0

	for size := 1; size <= len(code); size++ {
		numBlocks := int(math.Ceil(float64(len(code)) / float64(size)))
		elv_block := make([]byte, size)

		flag := true

		for n := range numBlocks {
			for i := range size {
				if n*size+i >= len(code) {
					break
				}
				if code[n*size+i] != '?' {
					if elv_block[i] != byte(0) && code[n*size+i] != elv_block[i] {
						flag = false
						break
					} else {
						elv_block[i] = code[n*size+i]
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

	return res
}

func part1() {

	lines := utils.Lines(inputDay)
	res := 0

	for _, code := range lines {
		res += findBarCode(code)
	}

	fmt.Println(res)
	utils.ToClipboard(res)
}

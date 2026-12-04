package main

import (
	_ "embed"
	"fmt"
	"math"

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
	m := len(code)

	for size := 1; size <= len(code); size++ {
		numBlocks := int(math.Ceil(float64(m) / float64(size)))
		elv_block := make([]byte, size)

		flag := true

		for n := range numBlocks {
			for i := range size {
				if n*size+i >= m {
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
	fmt.Println(res)
	utils.ToClipboard(res)
}

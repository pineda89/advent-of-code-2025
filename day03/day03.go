package day03

import (
	"advent-of-code-2025/common"
	"strconv"
	"strings"
)

type Day03 struct {
	filepath string
}

func (d *Day03) Part1() string {
	var result = 0

	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		var first, second, firstIdx int

		for i := 0; i < len(line)-1; i++ {
			if v := int(line[i] - '0'); v > first {
				first = v
				firstIdx = i
			}
		}

		for i := firstIdx + 1; i < len(line); i++ {
			if v := int(line[i] - '0'); v > second {
				second = v
			}
		}

		result += first*10 + second
	}

	return strconv.Itoa(result)
}

func (d *Day03) Part2() string {
	var result = 0
	const size = 12

	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		var r, left, maxIdx int

		for i := 0; i < size; i++ {
			maxSeen := -1
			limit := len(line) - (size - i)

			for j := left; j <= limit; j++ {
				if v := int(line[j] - '0'); v > maxSeen {
					maxSeen = v
					maxIdx = j
					if v == 9 {
						break
					}
				}
			}

			r = r*10 + maxSeen
			left = maxIdx + 1
		}
		result += r
	}

	return strconv.Itoa(result)
}

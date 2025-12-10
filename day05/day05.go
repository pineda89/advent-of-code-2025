package day05

import (
	"advent-of-code-2025/common"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type Day05 struct {
	filepath string
}

func (d *Day05) Part1() string {
	var result = 0

	ranges := make([][2]int, 0)
	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		var from, to, value int
		if _, err := fmt.Sscanf(line, "%d-%d", &from, &to); err == nil {
			ranges = append(ranges, [2]int{from, to})
		} else if _, err := fmt.Sscanf(line, "%d", &value); err == nil {
			var isFresh bool
			for _, r := range ranges {
				if value >= r[0] && value <= r[1] {
					isFresh = true
					break
				}
			}

			if isFresh {
				result++
			}
		}
	}

	return strconv.Itoa(result)
}

func (d *Day05) Part2() string {
	var result = 0

	var minValue, maxValue int = math.MaxInt, math.MinInt
	ranges := make([][2]int, 0)
	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		var from, to int
		if _, err := fmt.Sscanf(line, "%d-%d", &from, &to); err == nil {
			ranges = append(ranges, [2]int{from, to})
			minValue = min(minValue, from)
			maxValue = max(maxValue, to)
		}
	}

	sort.Slice(ranges, func(i, j int) bool { return ranges[i][0] < ranges[j][0] })

	previousRangeEnd := -1

	for i := range ranges {
		if ranges[i][1] <= previousRangeEnd {
			continue
		}

		result += ranges[i][1] - max(ranges[i][0], previousRangeEnd+1) + 1
		previousRangeEnd = max(ranges[i][1], previousRangeEnd)
	}

	return strconv.Itoa(result)
}

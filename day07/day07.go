package day07

import (
	"advent-of-code-2025/common"
	"slices"
	"strconv"
	"strings"
)

type Day07 struct {
	filepath string
}

func (d *Day07) Part1() string {
	lines := strings.Split(common.GetInput(d.filepath), "\n")

	activeBeams := []int{
		strings.Index(lines[0], "S"),
	}
	collisionCount := 0

	for row := 1; row < len(lines); row++ {
		line := lines[row]
		var nextBeams []int

		for _, col := range activeBeams {
			if col < 0 || col >= len(line) {
				continue
			}

			if line[col] == '^' {
				collisionCount++
				nextBeams = append(nextBeams, col-1)
				nextBeams = append(nextBeams, col+1)
			} else {
				nextBeams = append(nextBeams, col)
			}
		}

		activeBeams = slices.Compact(nextBeams)
	}

	return strconv.Itoa(collisionCount)
}

func (d *Day07) Part2() string {
	lines := strings.Split(common.GetInput(d.filepath), "\n")

	beamCounts := make([]int, len(lines[0]))

	startCol := strings.Index(lines[0], "S")
	beamCounts[startCol] = 1
	activeColumns := []int{startCol}

	for row := 1; row < len(lines); row++ {
		line := lines[row]
		var nextActiveColumns []int

		for _, col := range activeColumns {
			if col < 0 || col >= len(line) {
				continue
			}

			if line[col] == '^' {
				beamCounts[col-1] += beamCounts[col]
				beamCounts[col+1] += beamCounts[col]
				beamCounts[col] = 0

				nextActiveColumns = append(nextActiveColumns, col-1, col+1)
			} else {
				nextActiveColumns = append(nextActiveColumns, col)
			}
		}

		activeColumns = removeDuplicates(nextActiveColumns)
	}

	totalBeams := 0
	for _, count := range beamCounts {
		totalBeams += count
	}

	return strconv.Itoa(totalBeams)
}

func removeDuplicates[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	var result []T
	for _, val := range slice {
		if !seen[val] {
			seen[val] = true
			result = append(result, val)
		}
	}
	return result
}

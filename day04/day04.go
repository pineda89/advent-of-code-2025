package day04

import (
	"advent-of-code-2025/common"
	"math"
	"strconv"
	"strings"
)

type Day04 struct {
	filepath string
}

func (d *Day04) Part1() string {
	var result = 0
	var m = make(map[[2]int]rune)

	var maxI, maxJ int

	for i, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		maxI = i
		for j, c := range line {
			m[[2]int{i, j}] = c
			maxJ = j
		}
	}

	for i := 0; i <= maxI; i++ {
		for j := 0; j <= maxJ; j++ {
			if m[[2]int{i, j}] == '@' {
				if ctr := d.countAdjacents(m, [2]int{i, j}, '@'); ctr < 4 {
					result++
				}
			}
		}
	}

	return strconv.Itoa(result)
}

func (d *Day04) Part2() string {
	var result = 0
	var m = make(map[[2]int]rune)

	var maxI, maxJ int

	for i, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		maxI = i
		for j, c := range line {
			m[[2]int{i, j}] = c
			maxJ = j
		}
	}

	var toBeRemoved = make([][2]int, 0)
	lastIteration := math.MaxInt
	for lastIteration != 0 {
		for i := 0; i <= maxI; i++ {
			for j := 0; j <= maxJ; j++ {
				if m[[2]int{i, j}] == '@' {
					if ctr := d.countAdjacents(m, [2]int{i, j}, '@'); ctr < 4 {
						result++
						toBeRemoved = append(toBeRemoved, [2]int{i, j})
					}
				}
			}
		}

		lastIteration = len(toBeRemoved)
		if len(toBeRemoved) > 0 {
			for _, r := range toBeRemoved {
				delete(m, r)
			}
			toBeRemoved = make([][2]int, 0)
		}
	}

	return strconv.Itoa(result)
}

var directions = [][]int{
	{-1, 0},
	{1, 0},
	{0, -1},
	{0, 1},
	{-1, -1},
	{-1, 1},
	{1, -1},
	{1, 1},
}

func (d *Day04) countAdjacents(m map[[2]int]rune, position [2]int, adjacentValue rune) int {
	var counter = 0

	for _, direction := range directions {
		i := position[0] + direction[0]
		j := position[1] + direction[1]
		if m[[2]int{i, j}] == adjacentValue {
			counter++
		}
	}

	return counter
}

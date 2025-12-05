package day01

import (
	"advent-of-code-2025/common"
	"fmt"
	"strconv"
	"strings"
)

type Day01 struct {
	filepath string
}

func (d *Day01) Part1() string {
	var currentValue = 50
	var counter = 0

	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		var direction string
		var value int
		fmt.Sscanf(line, "%1s%d", &direction, &value)
		currentValue = d.apply(currentValue, direction, value)
		if currentValue%100 == 0 {
			counter++
		}
	}
	return strconv.Itoa(counter)
}

func (d *Day01) Part2() string {
	var currentValue = 50
	var counter = 0

	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		var direction string
		var value int
		fmt.Sscanf(line, "%1s%d", &direction, &value)

		for range value {
			currentValue = d.apply(currentValue, direction, 1)
			if currentValue%100 == 0 {
				counter++
			}
		}
	}
	return strconv.Itoa(counter)
}

func (d *Day01) apply(value int, direction string, value2 int) int {
	if direction == "R" {
		return value + value2
	} else {
		return value - value2
	}
}

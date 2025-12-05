package day02

import (
	"advent-of-code-2025/common"
	"fmt"
	"strconv"
	"strings"
)

type Day02 struct {
	filepath string
}

func (d *Day02) Part1() string {
	var counter = 0

	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		for _, element := range strings.Split(line, ",") {
			var from, to int
			fmt.Sscanf(element, "%d-%d", &from, &to)
			for i := from; i <= to; i++ {
				data := strconv.Itoa(i)
				if len(data)%2 == 0 && strings.Count(data, data[:len(data)/2]) == 2 {
					counter += i
				}
			}
		}
	}

	return strconv.Itoa(counter)
}

func (d *Day02) Part2() string {
	var counter = 0

	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		for _, element := range strings.Split(line, ",") {
			var from, to int
			fmt.Sscanf(element, "%d-%d", &from, &to)
			for i := from; i <= to; i++ {
				data := strconv.Itoa(i)

				ccc := 2
				for ccc <= len(data) {
					if len(data)%ccc == 0 {
						if strings.Repeat(data[:len(data)/ccc], ccc) == data {
							counter += i
							break
						}
					}
					ccc++
				}
			}
		}
	}

	return strconv.Itoa(counter)
}

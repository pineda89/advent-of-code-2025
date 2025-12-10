package day06

import (
	"advent-of-code-2025/common"
	"strconv"
	"strings"
)

type Day06 struct {
	filepath string
}

func (d *Day06) Part1() string {
	var result = 0

	values := make([]int, 0)
	operations := make([]string, 0)
	for _, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		l := strings.Fields(line)
		for _, vl := range l {
			if v, err := strconv.Atoi(vl); err == nil {
				values = append(values, v)
			} else {
				operations = append(operations, vl)
			}
		}
	}

	for i := range operations {
		var r = values[i]
		operation := operations[i]
		for j := 1; j < len(values)/len(operations); j++ {
			r = d.applyOperation(operation, r, values[i+(len(operations)*j)])
		}
		result += r
	}

	return strconv.Itoa(result)
}

func (d *Day06) Part2() string {
	grid, operations, maxRow, maxCol := d.parseGrid()

	var result int
	var numbers []int
	var currentOperation string

	for col := 0; col <= maxCol+1; col++ {
		number := d.buildNumberFromColumn(grid, col, maxRow)

		if number == 0 {
			if len(numbers) > 0 {
				result += d.calculateGroupResult(numbers, currentOperation)
				numbers = make([]int, 0)
			}
		} else {
			numbers = append(numbers, number)
		}

		if op, exists := operations[col]; exists {
			currentOperation = op
		}
	}

	return strconv.Itoa(result)
}

func (d *Day06) parseGrid() (map[[2]int]string, map[int]string, int, int) {
	grid := make(map[[2]int]string)
	operations := make(map[int]string)
	var maxRow, maxCol int

	for row, line := range strings.Split(common.GetInput(d.filepath), "\n") {
		for col, char := range line {
			switch charStr := string(char); charStr {
			case " ":
				continue
			case "+", "*":
				operations[col] = charStr
			default:
				grid[[2]int{row, col}] = charStr
			}
			maxCol = max(maxCol, col)
		}
		maxRow = row
	}

	return grid, operations, maxRow, maxCol
}

func (d *Day06) buildNumberFromColumn(grid map[[2]int]string, col, maxRow int) int {
	var number int
	for row := 0; row <= maxRow; row++ {
		if digit, exists := grid[[2]int{row, col}]; exists {
			digitValue, _ := strconv.Atoi(digit)
			number = (number * 10) + digitValue
		}
	}
	return number
}

func (d *Day06) calculateGroupResult(numbers []int, operation string) int {
	if len(numbers) == 0 {
		return 0
	}

	result := 0
	if operation == "*" {
		result = 1
	}

	for _, num := range numbers {
		result = d.applyOperation(operation, result, num)
	}

	return result
}

func (d *Day06) applyOperation(operation string, r int, v int) int {
	switch operation {
	case "+":
		r += v
	case "*":
		r *= v
	default:
		panic("unknown operation")
	}
	return r
}

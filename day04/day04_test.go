package day04

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay04Part1TestData(t *testing.T) {
	d := &Day04{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "13", result)
}

func TestDay04Part1RealData(t *testing.T) {
	d := &Day04{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "1467", result)
}

func TestDay04Part2TestData(t *testing.T) {
	d := &Day04{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "43", result)
}

func TestDay04Part2RealData(t *testing.T) {
	d := &Day04{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "8484", result)
}

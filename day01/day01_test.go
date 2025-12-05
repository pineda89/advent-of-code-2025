package day01

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay01Part1TestData(t *testing.T) {
	d := &Day01{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "3", result)
}

func TestDay01Part1RealData(t *testing.T) {
	d := &Day01{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "1651298", result)
}

func TestDay01Part2TestData(t *testing.T) {
	d := &Day01{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "6", result)
}

func TestDay01Part2RealData(t *testing.T) {
	d := &Day01{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "6684", result)
}

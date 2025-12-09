package day03

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay03Part1TestData(t *testing.T) {
	d := &Day03{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "357", result)
}

func TestDay03Part1RealData(t *testing.T) {
	d := &Day03{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "17383", result)
}

func TestDay03Part2TestData(t *testing.T) {
	d := &Day03{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "3121910778619", result)
}

func TestDay03Part2RealData(t *testing.T) {
	d := &Day03{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "172601598658203", result)
}

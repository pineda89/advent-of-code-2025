package day05

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay05Part1TestData(t *testing.T) {
	d := &Day05{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "3", result)
}

func TestDay05Part1RealData(t *testing.T) {
	d := &Day05{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "773", result)
}

func TestDay05Part2TestData(t *testing.T) {
	d := &Day05{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "14", result)
}

func TestDay05Part2RealData(t *testing.T) {
	d := &Day05{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "332067203034711", result)
}

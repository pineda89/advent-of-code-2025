package day06

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay06Part1TestData(t *testing.T) {
	d := &Day06{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "4277556", result)
}

func TestDay06Part1RealData(t *testing.T) {
	d := &Day06{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "4951502530386", result)
}

func TestDay06Part2TestData(t *testing.T) {
	d := &Day06{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "3263827", result)
}

func TestDay06Part2RealData(t *testing.T) {
	d := &Day06{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "8486156119946", result)
}

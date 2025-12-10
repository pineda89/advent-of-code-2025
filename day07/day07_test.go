package day07

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay07Part1TestData(t *testing.T) {
	d := &Day07{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "21", result)
}

func TestDay07Part1RealData(t *testing.T) {
	d := &Day07{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "1499", result)
}

func TestDay07Part2TestData(t *testing.T) {
	d := &Day07{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "40", result)
}

func TestDay07Part2RealData(t *testing.T) {
	d := &Day07{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "24743903847942", result)
}

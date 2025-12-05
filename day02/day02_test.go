package day02

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay02Part1TestData(t *testing.T) {
	d := &Day02{
		filepath: "input_testdata.txt",
	}
	result := d.Part1()
	assert.Equal(t, "1227775554", result)
}

func TestDay02Part1RealData(t *testing.T) {
	d := &Day02{
		filepath: "input.txt",
	}
	result := d.Part1()
	assert.Equal(t, "xxx", result)
}

func TestDay02Part2TestData(t *testing.T) {
	d := &Day02{
		filepath: "input_testdata.txt",
	}
	result := d.Part2()
	assert.Equal(t, "4174379265", result)
}

func TestDay02Part2RealData(t *testing.T) {
	d := &Day02{
		filepath: "input.txt",
	}
	result := d.Part2()
	assert.Equal(t, "47477053982", result)
}

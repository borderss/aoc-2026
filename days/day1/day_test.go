package day

import (
	"testing"

	"github.com/borderss/aoc-2026/aoc"
)

func Part1(input string) any {
	return ""
}

func Part2(input string) any {
	return ""
}

var example = aoc.Example{
	In:   ``,
	Want: aoc.Want{Part1: "", Part2: ""},
}

var real = aoc.Want{Part1: "", Part2: ""}

func Test(t *testing.T) {
	aoc.Test(t, Part1, Part2, real, example)
}

func Benchmark(b *testing.B) {
	aoc.Bench(b, Part1, Part2)
}

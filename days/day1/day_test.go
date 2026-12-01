package day

import (
	"strconv"
	"testing"

	"github.com/borderss/aoc-2026/aoc"
)

func Part1(input string) any {
	lines := aoc.Lines(input)
	counts := make(map[string]int)

	for _, line := range lines {
		counts[line]++
	}

	var count1, count2, count3 int
	var key1, key2, key3 string

	for k, v := range counts {
		if v <= count3 {
			continue
		}

		if v > count1 {
			count3 = count2
			key3 = key2
			count2 = count1
			key2 = key1
			count1 = v
			key1 = k
		} else if v > count2 {
			count3 = count2
			key3 = key2
			count2 = v
			key2 = k
		} else if v > count3 {
			count3 = v
			key3 = k
		}
	}

	v1, _ := strconv.Atoi(key1)
	v2, _ := strconv.Atoi(key2)
	v3, _ := strconv.Atoi(key3)

	return v1 * v2 * v3
}

func Part2(input string) any {
	lines := aoc.Lines(input)
	counts := make(map[string]int)

	for _, line := range lines {
		counts[line]++
	}

	var count1, count2, count3 = 1<<31 - 1, 1<<31 - 1, 1<<31 - 1 // big numbers, probably larger than max occurnaces of a single digit
	var key1, key2, key3 string

	for k, v := range counts {
		if v == 1 && count1 == 1<<31-1 {
			continue
		}

		if v < count1 {
			count3 = count2
			key3 = key2
			count2 = count1
			key2 = key1
			count1 = v
			key1 = k
		} else if v < count2 {
			count3 = count2
			key3 = key2
			count2 = v
			key2 = k
		} else if v < count3 {
			count3 = v
			key3 = k
		}
	}

	v1, _ := strconv.Atoi(key1)
	v2, _ := strconv.Atoi(key2)
	v3, _ := strconv.Atoi(key3)

	return v1 * v2 * v3
}

var example = aoc.Example{
	In: `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`,
	Want: aoc.Want{Part1: "186276", Part2: "193050"},
}

var real = aoc.Want{Part1: "", Part2: ""}

func Test(t *testing.T) {
	aoc.Test(t, Part1, Part2, real, example)
}

func Benchmark(b *testing.B) {
	aoc.Bench(b, Part1, Part2)
}

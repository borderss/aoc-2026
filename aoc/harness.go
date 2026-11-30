package aoc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"testing"
	"time"
)

type Part func(input string) any

type Want struct {
	Part1, Part2 any
}

type Example struct {
	In string
	Want
}

func Test(t *testing.T, p1, p2 Part, real Want, examples ...Example) {
	t.Helper()

	for i, ex := range examples {
		t.Run(fmt.Sprintf("example%d", i+1), func(t *testing.T) {
			each(p1, p2, ex.Want, func(name string, p Part, want any) {
				if !blank(want) {
					t.Run(name, func(t *testing.T) {
						check(t, p(Clean(ex.In)), want)
					})
				}
			})
		})
	}

	t.Run("real", func(t *testing.T) {
		in := input(t)
		each(p1, p2, real, func(name string, p Part, want any) {
			t.Run(name, func(t *testing.T) {
				start := time.Now()
				got := p(in)
				took := time.Since(start)

				if blank(got) && blank(want) {
					t.Skip("-")
				}

				if !blank(want) {
					check(t, got, want)
				}

				t.Logf("answer: %v  (%v)", got, took)
			})
		})
	})
}

func Bench(b *testing.B, p1, p2 Part) {
	b.Helper()
	in := input(b)

	each(p1, p2, Want{}, func(name string, p Part, _ any) {
		b.Run(name, func(b *testing.B) {
			if blank(p(in)) {
				b.Skip("-")
			}

			for b.Loop() {
				p(in)
			}
		})
	})
}

func each(p1, p2 Part, w Want, f func(name string, p Part, want any)) {
	f("part1", p1, w.Part1)
	f("part2", p2, w.Part2)
}

func check(t *testing.T, got, want any) {
	t.Helper()

	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func blank(v any) bool {
	return v == nil || v == ""
}

func input(tb testing.TB) string {
	tb.Helper()
	raw, err := os.ReadFile("input.txt")

	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		tb.Fatal(err)
	}

	in := Clean(string(raw))
	if in == "" {
		tb.Skip("no inpudt data in input.txt")
	}

	return in
}

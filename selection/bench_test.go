package selection_test

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

import (
	"fmt"
	"slices"
	"testing"

	"github.com/pschlump/pluto/selection"
)

var selectionBenchmarkSink int

func BenchmarkSelection(b *testing.B) {
	algorithms := []struct {
		name string
		call func([]int, int) (int, error)
	}{
		{name: "quickselect", call: selection.Select[int]},
		{name: "BFPRT", call: selection.SelectBFPRT[int]},
		{name: "introselect", call: selection.SelectIntro[int]},
		{name: "fullSort", call: func(data []int, k int) (int, error) {
			slices.Sort(data)
			return data[k], nil
		}},
	}
	shapes := []struct {
		name string
		at   func(i, n int, state *uint32) int
	}{
		{name: "random", at: func(_, _ int, state *uint32) int {
			*state = *state*1664525 + 1013904223
			return int(*state >> 8)
		}},
		{name: "duplicates", at: func(i, _ int, _ *uint32) int { return i % 7 }},
		{name: "allEqual", at: func(_, _ int, _ *uint32) int { return 7 }},
		{name: "sorted", at: func(i, _ int, _ *uint32) int { return i }},
		{name: "reverse", at: func(i, n int, _ *uint32) int { return n - i }},
		{name: "organPipe", at: func(i, n int, _ *uint32) int { return min(i, n-1-i) }},
	}

	for _, n := range []int{128, 100000} {
		for _, shape := range shapes {
			base := make([]int, n)
			state := uint32(42)
			for i := range base {
				base[i] = shape.at(i, n, &state)
			}
			for _, algorithm := range algorithms {
				name := fmt.Sprintf("n=%d/%s/%s", n, shape.name, algorithm.name)
				b.Run(name, func(b *testing.B) {
					work := make([]int, n)
					k := n / 2
					b.ReportAllocs()
					b.SetBytes(int64(n * 8))
					b.ResetTimer()
					for range b.N {
						copy(work, base)
						selectionBenchmarkSink, _ = algorithm.call(work, k)
					}
				})
			}
		}
	}
}

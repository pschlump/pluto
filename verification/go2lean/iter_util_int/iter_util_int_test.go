/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package iter_util_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/iter_util_int"
)

func TestSpecsHold(t *testing.T) {
	samples := [][]int{nil, {}, {7}, {1, 2}, {-2, 0, 1, 2, 3, 2}}
	for _, xs := range samples {
		if got := iter_util_int.FilterEven(xs); !iter_util_int.SpecFilterEven(xs, got) {
			t.Fatalf("FilterEven(%v)", xs)
		}
		if got := iter_util_int.MapTriple(xs); !iter_util_int.SpecMapTriple(xs, got) {
			t.Fatalf("MapTriple(%v)", xs)
		}
		for _, k := range []int{-1, 0, 1, 2, 5, 7} {
			if pre, suf := iter_util_int.TakeSkipSplit(xs, k); !iter_util_int.SpecTakeSkipSplit(xs, k, pre, suf) {
				t.Fatalf("TakeSkipSplit(%v, %d)", xs, k)
			}
			if fl, ch, ok := iter_util_int.PartitionFlattens(xs, k); !iter_util_int.SpecPartitionFlattens(xs, k, fl, ch, ok) {
				t.Fatalf("PartitionFlattens(%v, %d)", xs, k)
			}
			if c := iter_util_int.FrequencyOf(xs, k); !iter_util_int.SpecFrequencyOf(xs, k, c) {
				t.Fatalf("FrequencyOf(%v, %d)", xs, k)
			}
			f, fo, l, lo, o, oo, a, ao, e, ln := iter_util_int.Consumers(xs, k)
			if !iter_util_int.SpecConsumers(xs, k, f, fo, l, lo, o, oo, a, ao, e, ln) {
				t.Fatalf("Consumers(%v, %d)", xs, k)
			}
		}
		for _, ys := range samples {
			if got := iter_util_int.ConcatSlice(xs, ys); !iter_util_int.SpecConcatSlice(xs, ys, got) {
				t.Fatalf("ConcatSlice(%v, %v)", xs, ys)
			}
		}
	}
}

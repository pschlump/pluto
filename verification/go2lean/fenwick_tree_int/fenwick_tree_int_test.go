/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package fenwick_tree_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/fenwick_tree_int"
)

// family is every slice of length 0..3 over alphabet (duplicates included).
func family(alphabet []int) [][]int {
	out := [][]int{nil}
	cur := [][]int{nil}
	for n := 1; n <= 3; n++ {
		var next [][]int
		for _, p := range cur {
			for _, v := range alphabet {
				next = append(next, append(append([]int{}, p...), v))
			}
		}
		out = append(out, next...)
		cur = next
	}
	return out
}

// TestSpecsHold checks every go2lean spec of this package against the
// library, over every data of 0..3 slots drawn from -2, 0, 3 and indices
// in -1..3.
func TestSpecsHold(t *testing.T) {
	for _, data := range family([]int{-2, 0, 3}) {
		for i := -1; i <= 3; i++ {
			val, ok := fenwick_tree_int.ValueIsElement(data, i)
			if !fenwick_tree_int.SpecValueIsElement(data, i, val, ok) {
				t.Fatalf("ValueIsElement(%v, %d) = (%d, %v)", data, i, val, ok)
			}
			for _, delta := range []int{-1, 0, 2} {
				accepted, sum := fenwick_tree_int.AddThenSum(data, i, delta)
				if !fenwick_tree_int.SpecAddThenSum(data, i, delta, accepted, sum) {
					t.Fatalf("AddThenSum(%v, %d, %d) = (%v, %d)", data, i, delta, accepted, sum)
				}
				accepted, val, ok, sum := fenwick_tree_int.SetThenValue(data, i, delta)
				if !fenwick_tree_int.SpecSetThenValue(data, i, delta, accepted, val, ok, sum) {
					t.Fatalf("SetThenValue(%v, %d, %d) = (%v, %d, %v, %d)", data, i, delta, accepted, val, ok, sum)
				}
			}
			for hi := -1; hi <= 3; hi++ {
				val, ok := fenwick_tree_int.RangeSumIsSum(data, i, hi)
				if !fenwick_tree_int.SpecRangeSumIsSum(data, i, hi, val, ok) {
					t.Fatalf("RangeSumIsSum(%v, %d, %d) = (%d, %v)", data, i, hi, val, ok)
				}
			}
		}
	}
	for n := 0; n <= 3; n++ {
		for i := -1; i <= 3; i++ {
			for j := -1; j <= 3; j++ {
				accepted, sum, length := fenwick_tree_int.ZerosSum(n, i, j)
				if !fenwick_tree_int.SpecZerosSum(n, i, j, accepted, sum, length) {
					t.Fatalf("ZerosSum(%d, %d, %d) = (%v, %d, %d)", n, i, j, accepted, sum, length)
				}
			}
		}
	}
}

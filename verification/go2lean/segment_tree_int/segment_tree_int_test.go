/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package segment_tree_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/segment_tree_int"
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
		n, empty := segment_tree_int.LenEmpty(data)
		if !segment_tree_int.SpecLenEmpty(data, n, empty) {
			t.Fatalf("LenEmpty(%v) = (%d, %v)", data, n, empty)
		}
		for i := -1; i <= 3; i++ {
			val, ok := segment_tree_int.ValueIsElement(data, i)
			if !segment_tree_int.SpecValueIsElement(data, i, val, ok) {
				t.Fatalf("ValueIsElement(%v, %d) = (%d, %v)", data, i, val, ok)
			}
			for hi := -1; hi <= 3; hi++ {
				val, ok := segment_tree_int.QueryIsSum(data, i, hi)
				if !segment_tree_int.SpecQueryIsSum(data, i, hi, val, ok) {
					t.Fatalf("QueryIsSum(%v, %d, %d) = (%d, %v)", data, i, hi, val, ok)
				}
				for _, v := range []int{-1, 0, 2} {
					accepted, val, ok, query, queryOK := segment_tree_int.UpdateThenQuery(data, i, v, i, hi)
					if !segment_tree_int.SpecUpdateThenQuery(data, i, v, i, hi, accepted, val, ok, query, queryOK) {
						t.Fatalf("UpdateThenQuery(%v, %d, %d, %d, %d) = (%v, %d, %v, %d, %v)", data, i, v, i, hi, accepted, val, ok, query, queryOK)
					}
				}
			}
		}
	}
}

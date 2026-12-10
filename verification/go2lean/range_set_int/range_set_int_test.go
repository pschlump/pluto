/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package range_set_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/range_set_int"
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
// library, over every kind, ends in -3..3 and points in -4..4.
func TestSpecsHold(t *testing.T) {
	for kind := 0; kind < 9; kind++ {
		for a := -3; a <= 3; a++ {
			for b := -3; b <= 3; b++ {
				if r := range_set_int.AddContains(kind, a, b, 0); !range_set_int.SpecAddContains(kind, a, b, 0, r) {
					t.Fatalf("AddContains(%d, %d, %d, 0) = %v", kind, a, b, r)
				}
				for kind2 := 0; kind2 < 9; kind2++ {
					for c := -3; c <= 3; c++ {
						for d := -3; d <= 3; d++ {
							for _, v := range []int{-4, -1, 0, 2, 4} {
								if r := range_set_int.RemoveSubtracts(kind, a, b, kind2, c, d, v); !range_set_int.SpecRemoveSubtracts(kind, a, b, kind2, c, d, v, r) {
									t.Fatalf("RemoveSubtracts(%d, %d, %d; %d, %d, %d; %d) = %v", kind, a, b, kind2, c, d, v, r)
								}
								if r := range_set_int.AddUnions(kind, a, b, kind2, c, d, v); !range_set_int.SpecAddUnions(kind, a, b, kind2, c, d, v, r) {
									t.Fatalf("AddUnions(%d, %d, %d; %d, %d, %d; %d) = %v", kind, a, b, kind2, c, d, v, r)
								}
								f, h := range_set_int.RangeContainingHolds(kind, a, b, kind2, c, d, v)
								if !range_set_int.SpecRangeContainingHolds(kind, a, b, kind2, c, d, v, f, h) {
									t.Fatalf("RangeContainingHolds(%d, %d, %d; %d, %d, %d; %d) = (%v, %v)", kind, a, b, kind2, c, d, v, f, h)
								}
							}
							if r := range_set_int.EnclosesAdded(kind, a, b, kind2, c, d); !range_set_int.SpecEnclosesAdded(kind, a, b, kind2, c, d, r) {
								t.Fatalf("EnclosesAdded(%d, %d, %d; %d, %d, %d) = %v", kind, a, b, kind2, c, d, r)
							}
							if r := range_set_int.LenAfterTwo(kind, a, b, kind2, c, d); !range_set_int.SpecLenAfterTwo(kind, a, b, kind2, c, d, r) {
								t.Fatalf("LenAfterTwo(%d, %d, %d; %d, %d, %d) = %d", kind, a, b, kind2, c, d, r)
							}
							n, r := range_set_int.StoredAscending(kind, a, b, kind2, c, d)
							if !range_set_int.SpecStoredAscending(kind, a, b, kind2, c, d, n, r) {
								t.Fatalf("StoredAscending(%d, %d, %d; %d, %d, %d) = (%d, %v)", kind, a, b, kind2, c, d, n, r)
							}
						}
					}
				}
			}
		}
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package range_map_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/range_map_int"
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
				for _, v := range []int{-4, -1, 0, 2, 4} {
					val, found := range_map_int.PutMaps(kind, a, b, v, 7)
					if !range_map_int.SpecPutMaps(kind, a, b, v, 7, val, found) {
						t.Fatalf("PutMaps(%d, %d, %d, %d) = (%d, %v)", kind, a, b, v, val, found)
					}
				}
				for kind2 := 0; kind2 < 9; kind2++ {
					for c := -3; c <= 3; c++ {
						for d := -3; d <= 3; d++ {
							if r := range_map_int.LenAfterTwoPuts(kind, a, b, kind2, c, d); !range_map_int.SpecLenAfterTwoPuts(kind, a, b, kind2, c, d, r) {
								t.Fatalf("LenAfterTwoPuts(%d, %d, %d; %d, %d, %d) = %d", kind, a, b, kind2, c, d, r)
							}
							if r := range_map_int.LenAfterRemove(kind, a, b, kind2, c, d); !range_map_int.SpecLenAfterRemove(kind, a, b, kind2, c, d, r) {
								t.Fatalf("LenAfterRemove(%d, %d, %d; %d, %d, %d) = %d", kind, a, b, kind2, c, d, r)
							}
							n, r := range_map_int.EntriesOrdered(kind, a, b, kind2, c, d)
							if !range_map_int.SpecEntriesOrdered(kind, a, b, kind2, c, d, n, r) {
								t.Fatalf("EntriesOrdered(%d, %d, %d; %d, %d, %d) = (%d, %v)", kind, a, b, kind2, c, d, n, r)
							}
							for _, v := range []int{-4, -1, 0, 2, 4} {
								val, found := range_map_int.PutOverwrites(kind, a, b, 7, kind2, c, d, 9, v)
								if !range_map_int.SpecPutOverwrites(kind, a, b, 7, kind2, c, d, 9, v, val, found) {
									t.Fatalf("PutOverwrites(%d, %d, %d; %d, %d, %d; %d) = (%d, %v)", kind, a, b, kind2, c, d, v, val, found)
								}
								val, found = range_map_int.RemoveUnmaps(kind, a, b, 7, kind2, c, d, v)
								if !range_map_int.SpecRemoveUnmaps(kind, a, b, 7, kind2, c, d, v, val, found) {
									t.Fatalf("RemoveUnmaps(%d, %d, %d; %d, %d, %d; %d) = (%d, %v)", kind, a, b, kind2, c, d, v, val, found)
								}
							}
						}
					}
				}
			}
		}
	}
}

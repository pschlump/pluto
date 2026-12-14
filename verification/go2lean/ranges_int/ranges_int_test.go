/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package ranges_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/ranges_int"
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
				n, ok := ranges_int.SetLen(kind, a, b)
				if !ranges_int.SpecSetLen(kind, a, b, n, ok) {
					t.Fatalf("SetLen(%d, %d, %d) = (%d, %v)", kind, a, b, n, ok)
				}
				for v := -4; v <= 4; v++ {
					if r := ranges_int.Contains(kind, a, b, v); !ranges_int.SpecContains(kind, a, b, v, r) {
						t.Fatalf("Contains(%d, %d, %d, %d) = %v", kind, a, b, v, r)
					}
					if r := ranges_int.SetContains(kind, a, b, v); !ranges_int.SpecSetContains(kind, a, b, v, r) {
						t.Fatalf("SetContains(%d, %d, %d, %d) = %v", kind, a, b, v, r)
					}
					rank, rok := ranges_int.SetRank(kind, a, b, v)
					if !ranges_int.SpecSetRank(kind, a, b, v, rank, rok) {
						t.Fatalf("SetRank(%d, %d, %d, %d) = (%d, %v)", kind, a, b, v, rank, rok)
					}
				}
				for kind2 := 0; kind2 < 9; kind2++ {
					for c := -3; c <= 3; c++ {
						for d := -3; d <= 3; d++ {
							if r := ranges_int.Encloses(kind, a, b, kind2, c, d); !ranges_int.SpecEncloses(kind, a, b, kind2, c, d, r) {
								t.Fatalf("Encloses(%d, %d, %d; %d, %d, %d) = %v", kind, a, b, kind2, c, d, r)
							}
							if r := ranges_int.Connected(kind, a, b, kind2, c, d); !ranges_int.SpecConnected(kind, a, b, kind2, c, d, r) {
								t.Fatalf("Connected(%d, %d, %d; %d, %d, %d) = %v", kind, a, b, kind2, c, d, r)
							}
							if r := ranges_int.Equal(kind, a, b, kind2, c, d); !ranges_int.SpecEqual(kind, a, b, kind2, c, d, r) {
								t.Fatalf("Equal(%d, %d, %d; %d, %d, %d) = %v", kind, a, b, kind2, c, d, r)
							}
							for _, v := range []int{-4, -1, 0, 2, 4} {
								if r := ranges_int.Span(kind, a, b, kind2, c, d, v); !ranges_int.SpecSpan(kind, a, b, kind2, c, d, v, r) {
									t.Fatalf("Span(%d, %d, %d; %d, %d, %d).Contains(%d) = %v", kind, a, b, kind2, c, d, v, r)
								}
								conn, r := ranges_int.Intersection(kind, a, b, kind2, c, d, v)
								if !ranges_int.SpecIntersection(kind, a, b, kind2, c, d, v, conn, r) {
									t.Fatalf("Intersection(%d, %d, %d; %d, %d, %d; %d) = (%v, %v)", kind, a, b, kind2, c, d, v, conn, r)
								}
							}
						}
					}
				}
			}
		}
	}
}

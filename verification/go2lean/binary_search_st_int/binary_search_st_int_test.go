/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package binary_search_st_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/binary_search_st_int"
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
// library, over every table of 0..3 keys drawn from -1, 0, 2 and probes in
// -2..3.
func TestSpecsHold(t *testing.T) {
	for _, xs := range family([]int{-1, 0, 2}) {
		for i := -1; i <= 3; i++ {
			val, found := binary_search_st_int.PutGet(xs, i)
			if !binary_search_st_int.SpecPutGet(xs, i, val, found) {
				t.Fatalf("PutGet(%v, %d) = (%d, %v)", xs, i, val, found)
			}
			deleted, still := binary_search_st_int.DeleteRemoves(xs, i)
			if !binary_search_st_int.SpecDeleteRemoves(xs, i, deleted, still) {
				t.Fatalf("DeleteRemoves(%v, %d) = (%v, %v)", xs, i, deleted, still)
			}
			found, same := binary_search_st_int.RankRoundTrip(xs, i)
			if !binary_search_st_int.SpecRankRoundTrip(xs, i, found, same) {
				t.Fatalf("RankRoundTrip(%v, %d) = (%v, %v)", xs, i, found, same)
			}
		}
		count, sorted := binary_search_st_int.SortedDistinct(xs)
		if !binary_search_st_int.SpecSortedDistinct(xs, count, sorted) {
			t.Fatalf("SortedDistinct(%v) = (%d, %v)", xs, count, sorted)
		}
		minKey, maxKey, ok := binary_search_st_int.MinMax(xs)
		if !binary_search_st_int.SpecMinMax(xs, minKey, maxKey, ok) {
			t.Fatalf("MinMax(%v) = (%d, %d, %v)", xs, minKey, maxKey, ok)
		}
		ok, next, nextOK, n := binary_search_st_int.DeleteHeadRemovesMin(xs)
		if !binary_search_st_int.SpecDeleteHeadRemovesMin(xs, ok, next, nextOK, n) {
			t.Fatalf("DeleteHeadRemovesMin(%v) = (%v, %d, %v, %d)", xs, ok, next, nextOK, n)
		}
		ok, next, nextOK, n = binary_search_st_int.DeleteTailRemovesMax(xs)
		if !binary_search_st_int.SpecDeleteTailRemovesMax(xs, ok, next, nextOK, n) {
			t.Fatalf("DeleteTailRemovesMax(%v) = (%v, %d, %v, %d)", xs, ok, next, nextOK, n)
		}
		for probe := -2; probe <= 3; probe++ {
			fl, flOK, ce, ceOK := binary_search_st_int.FloorCeil(xs, probe)
			if !binary_search_st_int.SpecFloorCeil(xs, probe, fl, flOK, ce, ceOK) {
				t.Fatalf("FloorCeil(%v, %d) = (%d, %v, %d, %v)", xs, probe, fl, flOK, ce, ceOK)
			}
			for hi := -2; hi <= 3; hi++ {
				if got := binary_search_st_int.RangeCount(xs, probe, hi); !binary_search_st_int.SpecRangeCount(xs, probe, hi, got) {
					t.Fatalf("RangeCount(%v, %d, %d) = %d", xs, probe, hi, got)
				}
				deleted, clean := binary_search_st_int.DeleteRangeRemoves(xs, probe, hi)
				if !binary_search_st_int.SpecDeleteRangeRemoves(xs, probe, hi, deleted, clean) {
					t.Fatalf("DeleteRangeRemoves(%v, %d, %d) = (%d, %v)", xs, probe, hi, deleted, clean)
				}
			}
		}
	}
}

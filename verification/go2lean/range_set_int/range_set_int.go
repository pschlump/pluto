/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package range_set_int provides concrete int wrappers and go2lean specs
// directly calling pluto/range_set over the natural ordering of int.  A
// range is named by a kind (see verification/go2lean/rangekinds) and its
// ends.
//
// The specs are the oracles: they answer each question by arithmetic on the
// ends (rangekinds).  No function calls that arithmetic — a range the
// constructors reject is not built, and the function then returns a fixed
// nothing-to-ask answer (false, (false, false) or -1) that only its spec
// knows to expect — so that go2lean's mutants of a function are seen by its
// spec.
package range_set_int

import (
	"github.com/pschlump/pluto/range_set"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/verification/go2lean/rangekinds"
)

// bothValid reports whether both ranges can be built (the functions' guard).
func bothValid(kind, a, b, kind2, c, d int) bool {
	return rangekinds.Valid(kind, a, b) && rangekinds.Valid(kind2, c, d)
}

// AddContains: after adding one range, the set holds exactly its points.
func AddContains(kind, a, b, v int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) {
		return false
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	return set.Contains(v)
}

// SpecAddContains.
//
// go2lean:spec AddContains
func SpecAddContains(kind, a, b, v int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) {
		return ret == false
	}
	return ret == rangekinds.In(kind, a, b, v)
}

// RemoveSubtracts: adding one range and removing another leaves their
// difference.
func RemoveSubtracts(kind, a, b, kind2, c, d, v int) (ret bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return false
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	set.Remove(rangekinds.Make(kind2, c, d))
	return set.Contains(v)
}

// SpecRemoveSubtracts.
//
// go2lean:spec RemoveSubtracts
func SpecRemoveSubtracts(kind, a, b, kind2, c, d, v int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == false
	}
	return ret == (rangekinds.In(kind, a, b, v) && !rangekinds.In(kind2, c, d, v))
}

// AddUnions: two additions hold the union.
func AddUnions(kind, a, b, kind2, c, d, v int) (ret bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return false
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	set.Add(rangekinds.Make(kind2, c, d))
	return set.Contains(v)
}

// SpecAddUnions.
//
// go2lean:spec AddUnions
func SpecAddUnions(kind, a, b, kind2, c, d, v int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == false
	}
	return ret == (rangekinds.In(kind, a, b, v) || rangekinds.In(kind2, c, d, v))
}

// RangeContainingHolds: the range found at a point holds it, and nothing
// is found off the set.
func RangeContainingHolds(kind, a, b, kind2, c, d, v int) (found bool, holds bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return false, false
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	set.Add(rangekinds.Make(kind2, c, d))
	r, ok := set.RangeContaining(v)
	if ok {
		holds = r.Contains(v)
	}
	return ok, holds
}

// SpecRangeContainingHolds: a point is found exactly when it is in the set,
// and then in the range returned.
//
// go2lean:spec RangeContainingHolds
func SpecRangeContainingHolds(kind, a, b, kind2, c, d, v int, found, holds bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return !found && !holds
	}
	in := rangekinds.In(kind, a, b, v) || rangekinds.In(kind2, c, d, v)
	return found == in && holds == in
}

// EnclosesAdded: a range the set was built from is enclosed.
func EnclosesAdded(kind, a, b, kind2, c, d int) (ret bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return true
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	set.Add(rangekinds.Make(kind2, c, d))
	return set.Encloses(rangekinds.Make(kind, a, b))
}

// SpecEnclosesAdded: whatever the two ranges, the first is enclosed — an
// empty range always is, a non-empty one because it was added.
//
// go2lean:spec EnclosesAdded
func SpecEnclosesAdded(kind, a, b, kind2, c, d int, ret bool) bool {
	return ret
}

// LenAfterTwo: how many ranges the set stores after two additions; -1 when
// either range cannot be built.
func LenAfterTwo(kind, a, b, kind2, c, d int) (ret int) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return -1
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	set.Add(rangekinds.Make(kind2, c, d))
	return set.Len()
}

// lenAfterTwo: each non-empty range is one stored range; two connected
// ones coalesce into one.
func lenAfterTwo(kind, a, b, kind2, c, d int) int {
	n := 0
	if !rangekinds.Empty(kind, a, b) {
		n++
	}
	if !rangekinds.Empty(kind2, c, d) {
		n++
	}
	if n == 2 && rangekinds.Connected(kind, a, b, kind2, c, d) {
		n = 1
	}
	return n
}

// SpecLenAfterTwo.
//
// go2lean:spec LenAfterTwo
func SpecLenAfterTwo(kind, a, b, kind2, c, d int, ret int) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == -1
	}
	return ret == lenAfterTwo(kind, a, b, kind2, c, d)
}

// StoredAscending: after two additions, the stored ranges come in ascending
// order — each lower bound above the one before — and no two of them are
// connected: the coalesced form.  The count is returned too; (-1, true)
// when either range cannot be built.
func StoredAscending(kind, a, b, kind2, c, d int) (count int, ret bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return -1, true
	}
	set := range_set.NewRangeSet[int]()
	set.Add(rangekinds.Make(kind, a, b))
	set.Add(rangekinds.Make(kind2, c, d))
	ret = true
	first := true
	var prev ranges.Range[int]
	var prevLower int
	var prevOpen ranges.BoundType
	var prevHasLower bool
	for _, r := range set.Slice() {
		lower, open, hasLower := r.LowerBound()
		if !first {
			// Ascending by lower bound: none is least; at one endpoint a
			// closed bound comes before an open one; equal bounds repeat.
			switch {
			case prevHasLower && !hasLower:
				ret = false
			case prevHasLower && prevLower > lower:
				ret = false
			case prevHasLower && prevLower == lower && (prevOpen == ranges.OpenBound || open != ranges.OpenBound):
				ret = false
			case prev.IsConnected(r):
				ret = false
			}
		}
		prev, prevLower, prevOpen, prevHasLower = r, lower, open, hasLower
		first = false
		count++
	}
	return count, ret
}

// SpecStoredAscending: the stored form is ascending, disconnected, and as
// long as coalescing makes it.
//
// go2lean:spec StoredAscending
func SpecStoredAscending(kind, a, b, kind2, c, d int, count int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return count == -1 && ret
	}
	return ret && count == lenAfterTwo(kind, a, b, kind2, c, d)
}

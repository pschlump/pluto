/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package range_map_int provides concrete int wrappers and go2lean specs
// directly calling pluto/range_map over the natural ordering of int.  A
// range is named by a kind (see verification/go2lean/rangekinds) and its
// ends.
//
// The specs are the oracles: they answer each question by arithmetic on the
// ends (rangekinds).  No function calls that arithmetic — a range the
// constructors reject is not built, and the function then returns a fixed
// nothing-to-ask answer ((0, false) or -1) that only its spec knows to
// expect — so that go2lean's mutants of a function are seen by its spec.
package range_map_int

import (
	"github.com/pschlump/pluto/range_map"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/verification/go2lean/rangekinds"
)

// bothValid is the functions' guard: both ranges can be built.
func bothValid(kind, a, b, kind2, c, d int) bool {
	return rangekinds.Valid(kind, a, b) && rangekinds.Valid(kind2, c, d)
}

// PutMaps: after one Put, exactly the range's points map to the value.
func PutMaps(kind, a, b, v, mapped int) (val int, found bool) {
	if !rangekinds.Valid(kind, a, b) {
		return 0, false
	}
	m := range_map.NewRangeMap[int, int]()
	m.Put(rangekinds.Make(kind, a, b), mapped)
	val, found = m.Get(v)
	return
}

// SpecPutMaps.
//
// go2lean:spec PutMaps
func SpecPutMaps(kind, a, b, v, mapped int, val int, found bool) bool {
	if !rangekinds.Valid(kind, a, b) {
		return val == 0 && found == false
	}
	return found == rangekinds.In(kind, a, b, v) && (!found || val == mapped)
}

// PutOverwrites: a later Put wins wherever its range reaches.
func PutOverwrites(kind, a, b, mapped int, kind2, c, d, mapped2 int, v int) (val int, found bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return 0, false
	}
	m := range_map.NewRangeMap[int, int]()
	m.Put(rangekinds.Make(kind, a, b), mapped)
	m.Put(rangekinds.Make(kind2, c, d), mapped2)
	val, found = m.Get(v)
	return
}

// expected is what a point maps to after Put(r, mapped) and Put(s, mapped2).
func expected(kind, a, b, mapped int, kind2, c, d, mapped2 int, v int) (int, bool) {
	if rangekinds.In(kind2, c, d, v) {
		return mapped2, true
	}
	if rangekinds.In(kind, a, b, v) {
		return mapped, true
	}
	return 0, false
}

// SpecPutOverwrites.
//
// go2lean:spec PutOverwrites
func SpecPutOverwrites(kind, a, b, mapped int, kind2, c, d, mapped2 int, v int, val int, found bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return val == 0 && found == false
	}
	wantVal, wantFound := expected(kind, a, b, mapped, kind2, c, d, mapped2, v)
	return found == wantFound && (found == false || val == wantVal)
}

// RemoveUnmaps: a Put and then a Remove leave the difference mapped.
func RemoveUnmaps(kind, a, b, mapped int, kind2, c, d, v int) (val int, found bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return 0, false
	}
	m := range_map.NewRangeMap[int, int]()
	m.Put(rangekinds.Make(kind, a, b), mapped)
	m.Remove(rangekinds.Make(kind2, c, d))
	val, found = m.Get(v)
	return
}

// SpecRemoveUnmaps.
//
// go2lean:spec RemoveUnmaps
func SpecRemoveUnmaps(kind, a, b, mapped int, kind2, c, d, v int, val int, found bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return val == 0 && found == false
	}
	want := rangekinds.In(kind, a, b, v) && !rangekinds.In(kind2, c, d, v)
	return found == want && (found == false || val == mapped)
}

// LenAfterTwoPuts: how many entries the map stores after two Puts — the
// fragments of the first range around the second, and the new entry.
// Touching neighbours are not merged.  -1 when either range cannot be built.
func LenAfterTwoPuts(kind, a, b, kind2, c, d int) (ret int) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return -1
	}
	m := range_map.NewRangeMap[int, int]()
	m.Put(rangekinds.Make(kind, a, b), 1)
	m.Put(rangekinds.Make(kind2, c, d), 2)
	return m.Len()
}

// lenAfterPuts: the pieces of the first range, and the second — unless it
// is empty and Put returns early.
func lenAfterPuts(kind, a, b, kind2, c, d int) int {
	if rangekinds.Empty(kind2, c, d) {
		return oneUnlessEmpty(kind, a, b)
	}
	return rangekinds.Pieces(kind, a, b, kind2, c, d) + 1
}

// oneUnlessEmpty: what a non-empty range leaves when nothing is removed
// from it.
func oneUnlessEmpty(kind, a, b int) int {
	if rangekinds.Empty(kind, a, b) {
		return 0
	}
	return 1
}

// SpecLenAfterTwoPuts.
//
// go2lean:spec LenAfterTwoPuts
func SpecLenAfterTwoPuts(kind, a, b, kind2, c, d int, ret int) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == -1
	}
	return ret == lenAfterPuts(kind, a, b, kind2, c, d)
}

// LenAfterRemove: how many entries remain after a Put and a Remove — the
// fragments of the first range around the second.  -1 when either range
// cannot be built.
func LenAfterRemove(kind, a, b, kind2, c, d int) (ret int) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return -1
	}
	m := range_map.NewRangeMap[int, int]()
	m.Put(rangekinds.Make(kind, a, b), 1)
	m.Remove(rangekinds.Make(kind2, c, d))
	return m.Len()
}

// SpecLenAfterRemove.
//
// go2lean:spec LenAfterRemove
func SpecLenAfterRemove(kind, a, b, kind2, c, d int, ret int) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == -1
	}
	return ret == remainAfterRemove(kind, a, b, kind2, c, d)
}

// remainAfterRemove: the pieces of the first range around the second — or
// the first range itself when the second is empty and Remove returns early.
func remainAfterRemove(kind, a, b, kind2, c, d int) int {
	if rangekinds.Empty(kind2, c, d) {
		return oneUnlessEmpty(kind, a, b)
	}
	return rangekinds.Pieces(kind, a, b, kind2, c, d)
}

// EntriesOrdered: after two Puts, the entries come in ascending order and
// no two of them share a point — the representation the lookups rely on.
// (-1, true) when either range cannot be built.
func EntriesOrdered(kind, a, b, kind2, c, d int) (count int, ret bool) {
	if !bothValid(kind, a, b, kind2, c, d) {
		return -1, true
	}
	m := range_map.NewRangeMap[int, int]()
	m.Put(rangekinds.Make(kind, a, b), 1)
	m.Put(rangekinds.Make(kind2, c, d), 2)
	ret = true
	first := true
	var prev ranges.Range[int]
	for _, e := range m.EntriesSlice() {
		if !first {
			prevLower, prevOpenBound, prevHas := prev.LowerBound()
			lower, openBound, has := e.Range.LowerBound()
			prevOpen, open := prevOpenBound == ranges.OpenBound, openBound == ranges.OpenBound
			// Ascending by lower bound: none is least; at one endpoint a
			// closed bound comes before an open one; equal bounds repeat.
			switch {
			case prevHas && !has:
				ret = false
			case prevHas && prevLower > lower:
				ret = false
			case prevHas && prevLower == lower && (prevOpen || !open):
				ret = false
			}
			// No shared point: the previous range's last point, if it has
			// one, is below this one's first.
			prevLast, prevHasLast := lastPoint(prev)
			thisFirst, thisHasFirst := firstPoint(e.Range)
			if prevHasLast && thisHasFirst && prevLast >= thisFirst {
				ret = false
			}
		}
		prev = e.Range
		first = false
		count++
	}
	return count, ret
}

// firstPoint and lastPoint read a range's smallest and largest integer; an
// unbounded end — or an exclusive one just past the type's extreme, which
// leaves no integer — is reported as absent.
func firstPoint(r ranges.Range[int]) (int, bool) {
	lower, bound, has := r.LowerBound()
	if !has || (bound == ranges.OpenBound && lower == int(^uint64(0)>>1)) {
		return 0, false
	}
	if bound == ranges.OpenBound {
		return lower + 1, true
	}
	return lower, true
}

func lastPoint(r ranges.Range[int]) (int, bool) {
	upper, bound, has := r.UpperBound()
	if !has || (bound == ranges.OpenBound && upper == int(-1<<63)) {
		return 0, false
	}
	if bound == ranges.OpenBound {
		return upper - 1, true
	}
	return upper, true
}

// SpecEntriesOrdered.
//
// go2lean:spec EntriesOrdered
func SpecEntriesOrdered(kind, a, b, kind2, c, d int, count int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return count == -1 && ret
	}
	return ret && count == lenAfterPuts(kind, a, b, kind2, c, d)
}

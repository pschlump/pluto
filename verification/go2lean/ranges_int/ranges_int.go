/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package ranges_int provides concrete int wrappers and go2lean specs
// directly calling pluto/ranges over the natural ordering of int.  A range
// is named by a kind (see verification/go2lean/rangekinds) and its ends.
//
// The specs are the oracles: they answer each question by arithmetic on the
// ends (rangekinds).  No function calls that arithmetic — a range the
// constructors reject is not built, and the function then returns a fixed
// nothing-to-ask answer (false, 0, or -1) that only its spec knows to
// expect — so that go2lean's mutants of a function are seen by its spec.
package ranges_int

import (
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/verification/go2lean/rangekinds"
)

// Contains reports the library's membership of v.
func Contains(kind, a, b, v int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) {
		return false
	}
	return rangekinds.Make(kind, a, b).Contains(v)
}

// SpecContains: membership is the interval arithmetic of the endpoints.
//
// go2lean:spec Contains
func SpecContains(kind, a, b, v int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) {
		return ret == false
	}
	return ret == rangekinds.In(kind, a, b, v)
}

// Encloses reports the library's Encloses of the second range by the first.
func Encloses(kind, a, b, kind2, c, d int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return false
	}
	return rangekinds.Make(kind, a, b).Encloses(rangekinds.Make(kind2, c, d))
}

// SpecEncloses: to enclose is to contain both bounds.
//
// go2lean:spec Encloses
func SpecEncloses(kind, a, b, kind2, c, d int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == false
	}
	return ret == rangekinds.Encloses(kind, a, b, kind2, c, d)
}

// Connected reports the library's IsConnected.
func Connected(kind, a, b, kind2, c, d int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return false
	}
	return rangekinds.Make(kind, a, b).IsConnected(rangekinds.Make(kind2, c, d))
}

// SpecConnected: connected is each lower bound reaching the other's upper.
//
// go2lean:spec Connected
func SpecConnected(kind, a, b, kind2, c, d int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == false
	}
	return ret == rangekinds.Connected(kind, a, b, kind2, c, d)
}

// Span holds what the library's Span holds at v.
func Span(kind, a, b, kind2, c, d, v int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return false
	}
	return rangekinds.Make(kind, a, b).Span(rangekinds.Make(kind2, c, d)).Contains(v)
}

// SpecSpan: the span is the smallest range enclosing both inputs, gap
// included — nothing below their lesser lower bound, nothing above their
// greater upper bound.
//
// go2lean:spec Span
func SpecSpan(kind, a, b, kind2, c, d, v int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == false
	}
	return ret == rangekinds.SpanIn(kind, a, b, kind2, c, d, v)
}

// Intersection reports whether the ranges are connected and, then, what
// the library's Intersection holds at v.
func Intersection(kind, a, b, kind2, c, d, v int) (connected bool, ret bool) {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return false, false
	}
	x, y := rangekinds.Make(kind, a, b), rangekinds.Make(kind2, c, d)
	connected = x.IsConnected(y)
	if connected {
		ret = x.Intersection(y).Contains(v)
	}
	return
}

// SpecIntersection: of connected ranges, the intersection holds exactly
// what both hold.
//
// go2lean:spec Intersection
func SpecIntersection(kind, a, b, kind2, c, d, v int, connected, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return !connected && !ret
	}
	if connected {
		return ret == (rangekinds.In(kind, a, b, v) && rangekinds.In(kind2, c, d, v))
	}
	return !ret
}

// Equal reports the library's Equal.
func Equal(kind, a, b, kind2, c, d int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return false
	}
	return rangekinds.Make(kind, a, b).Equal(rangekinds.Make(kind2, c, d))
}

// SpecEqual: equality is the same bounds — each present end equal and
// equally open.
//
// go2lean:spec Equal
func SpecEqual(kind, a, b, kind2, c, d int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.Valid(kind2, c, d) {
		return ret == false
	}
	return ret == rangekinds.Same(kind, a, b, kind2, c, d)
}

// SetLen reports the size the library's ContiguousSet gives the range over
// the full domain of int (rangekinds.Domain, which is SignedDomain[int]
// written out: go2lean does not model the unsafe.Sizeof it rests on).
func SetLen(kind, a, b int) (n uint64, ok bool) {
	if !rangekinds.Valid(kind, a, b) {
		return 0, false
	}
	return ranges.NewContiguousSet(rangekinds.Make(kind, a, b), rangekinds.Domain()).Len()
}

// SpecSetLen: the size is the number of integers the range holds.
//
// go2lean:spec SetLen
func SpecSetLen(kind, a, b int, n uint64, ok bool) bool {
	if !rangekinds.Valid(kind, a, b) {
		return n == 0 && ok == false
	}
	count, fits := rangekinds.Count(kind, a, b)
	return ok == fits && (fits == false || n == count)
}

// SetContains reports what that set answers at v.
func SetContains(kind, a, b, v int) (ret bool) {
	if !rangekinds.Valid(kind, a, b) {
		return false
	}
	return ranges.NewContiguousSet(rangekinds.Make(kind, a, b), rangekinds.Domain()).Contains(v)
}

// SpecSetContains: the set is exactly the range's integers.
//
// go2lean:spec SetContains
func SpecSetContains(kind, a, b, v int, ret bool) bool {
	if !rangekinds.Valid(kind, a, b) {
		return ret == false
	}
	return ret == rangekinds.In(kind, a, b, v)
}

// SetRank reports the position of v in that set.
func SetRank(kind, a, b, v int) (rank uint64, ok bool) {
	if !rangekinds.Valid(kind, a, b) {
		return 0, false
	}
	return ranges.NewContiguousSet(rangekinds.Make(kind, a, b), rangekinds.Domain()).Rank(v)
}

// SpecSetRank: a member's position is its distance from the first member.
//
// go2lean:spec SetRank
func SpecSetRank(kind, a, b, v int, rank uint64, ok bool) bool {
	if !rangekinds.Valid(kind, a, b) || !rangekinds.In(kind, a, b, v) {
		return !ok && rank == 0
	}
	if !ok {
		return false
	}
	return rank == uint64(v)-uint64(rangekinds.First(kind, a))
}

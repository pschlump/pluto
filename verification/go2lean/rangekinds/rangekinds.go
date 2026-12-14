/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package rangekinds names the nine endpoint forms a test range can take by
// an int, builds them with pluto/ranges' validating constructors, and
// answers the same questions twice: once through the library, and once by
// integer arithmetic on the endpoints.  The arithmetic is the oracle the
// go2lean specs of ranges_int, range_set_int and range_map_int check the
// library against; it shares no code with the library.
package rangekinds

import (
	"math"

	"github.com/pschlump/pluto/ranges"
)

// The endpoint forms, each with the constructor Make calls.
const (
	Closed      = iota // [a,b]
	ClosedOpen         // [a,b)
	OpenClosed         // (a,b]
	Open               // (a,b)
	AtLeast            // [a,+inf)
	GreaterThan        // (a,+inf)
	AtMost             // (-inf,b]
	LessThan           // (-inf,b)
	All                // (-inf,+inf)
)

// Valid reports whether the validating constructors accept the range — Go
// panics on any other: its ends in order, and not equal and open on both
// sides.  [a,a) and (a,a] are accepted, and empty.
func Valid(kind, a, b int) bool {
	switch kind {
	case Closed, ClosedOpen, OpenClosed:
		return a <= b
	case Open:
		return a < b
	case AtLeast, GreaterThan, AtMost, LessThan, All:
		return true
	}
	return false
}

// Make builds the range of that kind, as the differential-test driver does.
func Make(kind, a, b int) ranges.Range[int] {
	switch kind {
	case Closed:
		return ranges.Closed(a, b)
	case ClosedOpen:
		return ranges.ClosedOpen(a, b)
	case OpenClosed:
		return ranges.OpenClosed(a, b)
	case Open:
		return ranges.Open(a, b)
	case AtLeast:
		return ranges.AtLeast(a)
	case GreaterThan:
		return ranges.GreaterThan(a)
	case AtMost:
		return ranges.AtMost(b)
	case LessThan:
		return ranges.LessThan(b)
	}
	return ranges.All[int]()
}

func hasLower(kind int) bool  { return kind != AtMost && kind != LessThan && kind != All }
func lowerOpen(kind int) bool { return kind == OpenClosed || kind == Open || kind == GreaterThan }
func hasUpper(kind int) bool  { return kind != AtLeast && kind != GreaterThan && kind != All }
func upperOpen(kind int) bool { return kind == ClosedOpen || kind == Open || kind == LessThan }

// In reports whether v is a point of the range.  An invalid kind is the
// whole line, as Make builds it.
func In(kind, a, b, v int) bool {
	switch kind {
	case Closed:
		return a <= v && v <= b
	case ClosedOpen:
		return a <= v && v < b
	case OpenClosed:
		return a < v && v <= b
	case Open:
		return a < v && v < b
	case AtLeast:
		return a <= v
	case GreaterThan:
		return a < v
	case AtMost:
		return v <= b
	case LessThan:
		return v < b
	}
	return true
}

// Empty reports the library's IsEmpty: both ends present and equal, with
// one of them open — [a,a) or (a,a].  Such a range is not stored: Add and
// Put return early on it.  (A range can hold no integer without being
// empty this way — (a, a+1) — and is stored.)
func Empty(kind, a, b int) bool {
	return hasLower(kind) && hasUpper(kind) && a == b && (lowerOpen(kind) || upperOpen(kind))
}

// HasLower, LowerOpen, HasUpper and UpperOpen read the bounds' presence and openness.
func HasLower(kind int) bool  { return hasLower(kind) }
func LowerOpen(kind int) bool { return lowerOpen(kind) }
func HasUpper(kind int) bool  { return hasUpper(kind) }
func UpperOpen(kind int) bool { return upperOpen(kind) }

// Same reports whether two ranges have the same bounds — the library's
// Equal: each present end equal and equally open.
func Same(kind, a, b int, kind2, c, d int) bool {
	if hasLower(kind) != hasLower(kind2) || hasUpper(kind) != hasUpper(kind2) {
		return false
	}
	if hasLower(kind) && (lowerOpen(kind) != lowerOpen(kind2) || a != c) {
		return false
	}
	return !hasUpper(kind) || (upperOpen(kind) == upperOpen(kind2) && b == d)
}

// CmpLower orders two lower bounds as the library's compareLower does: no
// lower bound is least, and at one endpoint a closed bound is below an open
// one.  The result is negative, zero or positive.
func CmpLower(kindA, a int, kindB, c int) int {
	switch {
	case !hasLower(kindA) && !hasLower(kindB):
		return 0
	case !hasLower(kindA):
		return -1
	case !hasLower(kindB):
		return 1
	case a < c:
		return -1
	case c < a:
		return 1
	case lowerOpen(kindA) && !lowerOpen(kindB):
		return 1
	case !lowerOpen(kindA) && lowerOpen(kindB):
		return -1
	}
	return 0
}

// CmpUpper orders two upper bounds as compareUpper does: no upper bound is
// greatest, and at one endpoint an open bound is below a closed one.
func CmpUpper(kindA, b int, kindB, d int) int {
	switch {
	case !hasUpper(kindA) && !hasUpper(kindB):
		return 0
	case !hasUpper(kindA):
		return 1
	case !hasUpper(kindB):
		return -1
	case b < d:
		return -1
	case d < b:
		return 1
	case upperOpen(kindA) && !upperOpen(kindB):
		return -1
	case !upperOpen(kindA) && upperOpen(kindB):
		return 1
	}
	return 0
}

// Encloses reports whether the first range's bounds contain the second's —
// the library's Encloses, which is inclusion of every point.
func Encloses(kindA, a, b int, kindB, c, d int) bool {
	return CmpLower(kindA, a, kindB, c) <= 0 && CmpUpper(kindA, b, kindB, d) >= 0
}

// reaches reports whether left's lower bound is not after right's upper
// bound; two open endpoints that touch count as after.
func reaches(kindLeft, a int, kindRight, b int) bool {
	if !hasLower(kindLeft) || !hasUpper(kindRight) {
		return true
	}
	if a != b {
		return a < b
	}
	return !(lowerOpen(kindLeft) && upperOpen(kindRight))
}

// SpanIn reports whether v lies in the span of two ranges — the smallest
// range enclosing both, gap included: not below their lesser lower bound
// and not above their greater upper bound.
func SpanIn(kindA, a, b int, kindB, c, d int, v int) bool {
	lowerKind, lower := kindA, a
	if CmpLower(kindA, a, kindB, c) > 0 {
		lowerKind, lower = kindB, c
	}
	upperKind, upper := kindA, b
	if CmpUpper(kindA, b, kindB, d) < 0 {
		upperKind, upper = kindB, d
	}
	if hasLower(lowerKind) && (lowerOpen(lowerKind) && v <= lower || !lowerOpen(lowerKind) && v < lower) {
		return false
	}
	if hasUpper(upperKind) && (upperOpen(upperKind) && upper <= v || !upperOpen(upperKind) && upper < v) {
		return false
	}
	return true
}

// Connected reports whether the two ranges overlap or touch at endpoints
// that merge — the library's IsConnected.
func Connected(kindA, a, b int, kindB, c, d int) bool {
	return reaches(kindA, a, kindB, d) && reaches(kindB, c, kindA, b)
}

// LowerVsUpper orders left's lower bound against right's upper bound as
// cuts: negative when the lower bound lies before the upper bound (they
// overlap, or the lower is simply earlier), zero when they touch at one
// endpoint without sharing it, positive when the lower bound lies after
// the upper bound.  A missing bound is infinitely far away.
func LowerVsUpper(kindLeft, a int, kindRight, b int) int {
	if !hasLower(kindLeft) || !hasUpper(kindRight) {
		return -1
	}
	switch {
	case a < b:
		return -1
	case b < a:
		return 1
	case lowerOpen(kindLeft) && upperOpen(kindRight):
		return 1
	case lowerOpen(kindLeft) || upperOpen(kindRight):
		return 0
	}
	return -1
}

// Pieces is how many ranges the library's subtract leaves of the first
// range when the second is removed: nothing, the whole range, or its left
// and right fragments.  An empty range leaves nothing; a range the removed
// one encloses leaves nothing; one not connected to it, or merely touching
// it, is kept whole; otherwise each side that reaches beyond the removed
// range's bounds leaves a fragment.  (At one endpoint, closed beats open:
// [a, b] minus (a, b] leaves [a, a], and minus [a, b) leaves [b, b].)
func Pieces(kind, a, b int, kind2, c, d int) int {
	if Empty(kind, a, b) {
		return 0
	}
	if Encloses(kind2, c, d, kind, a, b) {
		return 0
	}
	if !Connected(kind, a, b, kind2, c, d) || LowerVsUpper(kind, a, kind2, d) >= 0 ||
		LowerVsUpper(kind2, c, kind, b) >= 0 {
		return 1
	}
	n := 0
	if CmpLower(kind, a, kind2, c) < 0 {
		n++
	}
	if CmpUpper(kind, b, kind2, d) > 0 {
		n++
	}
	return n
}

// Count reports how many integers the range holds, and whether that number
// fits a uint64 (the whole line of int holds 2^64, which does not).
func Count(kind, a, b int) (uint64, bool) {
	if !Valid(kind, a, b) || Empty(kind, a, b) {
		return 0, true
	}
	low, high := a, b
	if !hasLower(kind) {
		low = int(-1 << 63)
	} else if lowerOpen(kind) {
		if a == int(^uint64(0)>>1) {
			return 0, true
		}
		low = a + 1
	}
	if !hasUpper(kind) {
		high = int(^uint64(0) >> 1)
	} else if upperOpen(kind) {
		if b == int(-1<<63) {
			return 0, true
		}
		high = b - 1
	}
	if high < low {
		return 0, true
	}
	if uint64(high)-uint64(low) == ^uint64(0) {
		return 0, false
	}
	return uint64(high) - uint64(low) + 1, true
}

// First reports the range's smallest integer.
func First(kind, a int) int {
	if !hasLower(kind) {
		return int(-1 << 63)
	}
	if lowerOpen(kind) {
		return a + 1
	}
	return a
}

// Last reports the range's largest integer.
func Last(kind, b int) int {
	if !hasUpper(kind) {
		return int(^uint64(0) >> 1)
	}
	if upperOpen(kind) {
		return b - 1
	}
	return b
}

// Domain is the full domain of int on a 64-bit platform — the smallest and
// largest value, successors by one, and Distance as the unsigned difference
// — written out as ranges.SignedDomain[int] builds it, so that it needs no
// unsafe.Sizeof to be modelled.
func Domain() ranges.DiscreteDomain[int] {
	minimum, maximum := math.MinInt64, math.MaxInt64
	return ranges.DiscreteDomain[int]{
		NextFunc: func(value int) (int, bool) {
			if value == maximum {
				return 0, false
			}
			return value + 1, true
		},
		PrevFunc: func(value int) (int, bool) {
			if value == minimum {
				return 0, false
			}
			return value - 1, true
		},
		DistanceFunc: func(start, end int) (uint64, bool) {
			if start > end {
				return 0, false
			}
			return uint64(end) - uint64(start), true
		},
		MinFunc: func() (int, bool) { return minimum, true },
		MaxFunc: func() (int, bool) { return maximum, true },
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package set_view_int provides concrete int wrappers and go2lean specs
// directly calling pluto/set_view (SetView and MutableView) backed by
// pluto/hash_set.HashSet[int].
package set_view_int

import (
	"github.com/pschlump/pluto/hash_set"
	"github.com/pschlump/pluto/set_view"
)

func eqInt(a, b int) bool   { return a == b }
func hashInt(a int) uint64  { return uint64(a & 3) }
func keepNonNeg(x int) bool { return x >= 0 }

func buildSet(xs []int) *hash_set.HashSet[int] {
	s := hash_set.NewHashSetFunc(eqInt, hashInt)
	for i := 0; i < len(xs); i++ {
		s.Insert(xs[i])
	}
	return s
}

// --- Spec-only pure helpers ---

func specHas(xs []int, k int) bool {
	for i := 0; i < len(xs); i++ {
		if xs[i] == k {
			return true
		}
	}
	return false
}

func specDistinctUnion(xs, ys []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	for i := 0; i < len(ys); i++ {
		if specHas(xs, ys[i]) {
			continue
		}
		first := true
		for j := 0; j < i; j++ {
			if ys[j] == ys[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specDistinctNeg(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		if xs[i] >= 0 {
			continue
		}
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specDistinct(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Targets and specs ---

func AlgebraicViewsContains(xs, ys []int, k int) (inU, inI, inD, inSD bool) {
	l := buildSet(xs)
	r := buildSet(ys)
	inU = set_view.Union[int](l, r).Contains(k)
	inI = set_view.Intersection[int](l, r).Contains(k)
	inD = set_view.Difference[int](l, r).Contains(k)
	inSD = set_view.SymmetricDifference[int](l, r).Contains(k)
	return
}

// go2lean:spec AlgebraicViewsContains
func SpecAlgebraicViewsContains(xs, ys []int, k int, inU, inI, inD, inSD bool) bool {
	hx := specHas(xs, k)
	hy := specHas(ys, k)
	return inU == (hx || hy) && inI == (hx && hy) && inD == (hx && !hy) && inSD == (hx != hy)
}

func UnionViewLenDedups(xs, ys []int) int {
	l := buildSet(xs)
	r := buildSet(ys)
	return set_view.Union[int](l, r).Len()
}

// go2lean:spec UnionViewLenDedups
func SpecUnionViewLenDedups(xs, ys []int, got int) bool {
	return got == specDistinctUnion(xs, ys)
}

func FilteredInsertDomain(xs []int, k int) (added bool, errOut bool, backHas bool, backLen int) {
	s := buildSet(xs)
	v := set_view.Filter[int](s, keepNonNeg)
	var err error
	added, err = v.Insert(k)
	errOut = err == set_view.ErrOutsideView
	backHas = s.Contains(k)
	backLen = s.Len()
	return
}

// go2lean:spec FilteredInsertDomain
func SpecFilteredInsertDomain(xs []int, k int, added bool, errOut bool, backHas bool, backLen int) bool {
	had := specHas(xs, k)
	if k < 0 {
		return !added && errOut && backHas == had && backLen == specDistinct(xs)
	}
	return added == !had && !errOut && backHas && backLen == specDistinct(xs)+specB2I(!had)
}

func FilteredDeleteProtectsHidden(xs []int, k int) (deleted bool, backHas bool) {
	s := buildSet(xs)
	v := set_view.Filter[int](s, keepNonNeg)
	deleted = v.Delete(k)
	backHas = s.Contains(k)
	return
}

// go2lean:spec FilteredDeleteProtectsHidden
func SpecFilteredDeleteProtectsHidden(xs []int, k int, deleted bool, backHas bool) bool {
	had := specHas(xs, k)
	if k < 0 {
		return !deleted && backHas == had
	}
	return deleted == had && !backHas
}

func FilteredTruncateKeepsHidden(xs []int) (viewEmpty bool, backLen int) {
	s := buildSet(xs)
	v := set_view.Filter[int](s, keepNonNeg)
	v.Truncate()
	return v.IsEmpty(), s.Len()
}

// go2lean:spec FilteredTruncateKeepsHidden
func SpecFilteredTruncateKeepsHidden(xs []int, viewEmpty bool, backLen int) bool {
	return viewEmpty && backLen == specDistinctNeg(xs)
}

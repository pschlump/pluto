/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hash_set_int provides concrete int wrappers and go2lean specs
// directly calling pluto/hash_set.HashSet[int]: membership, deletion, set
// algebra (Union, Intersect, Minus, SymmetricDifference, plus zero-value
// adoption and self-aliasing), set relations, and Clone/Equal.
package hash_set_int

import "github.com/pschlump/pluto/hash_set"

func eqInt(a, b int) bool { return a == b }

func hashMod4(a int) uint64 { return uint64(a & 3) }

func buildSet(xs []int) *hash_set.HashSet[int] {
	s := hash_set.NewHashSetFunc(eqInt, hashMod4)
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

func specSubset(xs, ys []int) bool {
	for i := 0; i < len(xs); i++ {
		if !specHas(ys, xs[i]) {
			return false
		}
	}
	return true
}

func specDisjoint(xs, ys []int) bool {
	for i := 0; i < len(xs); i++ {
		if specHas(ys, xs[i]) {
			return false
		}
	}
	return true
}

func specB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Targets and specs ---

func InsertContains(xs []int, k int) (has bool, count int) {
	s := buildSet(xs)
	return s.Contains(k), s.Len()
}

// go2lean:spec InsertContains
func SpecInsertContains(xs []int, k int, has bool, count int) bool {
	return has == specHas(xs, k) && count == specDistinct(xs)
}

func DeleteRemoves(xs []int, k int) (deleted bool, still bool, count int) {
	s := buildSet(xs)
	deleted = s.Delete(k)
	still = s.Contains(k)
	count = s.Len()
	return
}

// go2lean:spec DeleteRemoves
func SpecDeleteRemoves(xs []int, k int, deleted bool, still bool, count int) bool {
	want := specHas(xs, k)
	return deleted == want && !still && count == specDistinct(xs)-specB2I(want)
}

func AlgebraContains(xs, ys []int, k int) (inU, inI, inM, inS bool) {
	a := buildSet(xs)
	b := buildSet(ys)
	inU = hash_set.UnionOf(a, b).Contains(k)
	inI = hash_set.IntersectionOf(a, b).Contains(k)
	inM = hash_set.DifferenceOf(a, b).Contains(k)
	inS = hash_set.SymmetricDifferenceOf(a, b).Contains(k)
	return
}

// go2lean:spec AlgebraContains
func SpecAlgebraContains(xs, ys []int, k int, inU, inI, inM, inS bool) bool {
	hx := specHas(xs, k)
	hy := specHas(ys, k)
	return inU == (hx || hy) &&
		inI == (hx && hy) &&
		inM == (hx && !hy) &&
		inS == (hx != hy)
}

func ZeroAdoptUnion(xs, ys []int, k int) (has bool) {
	var z hash_set.HashSet[int]
	a := buildSet(xs)
	b := buildSet(ys)
	z.Union(a, b)
	return z.Contains(k)
}

// go2lean:spec ZeroAdoptUnion
func SpecZeroAdoptUnion(xs, ys []int, k int, has bool) bool {
	return has == (specHas(xs, k) || specHas(ys, k))
}

func SelfMinusEmpties(xs []int) (before int, empty bool, after int) {
	s := buildSet(xs)
	before = s.Len()
	s.Minus(s, s)
	return before, s.IsEmpty(), s.Len()
}

// go2lean:spec SelfMinusEmpties
func SpecSelfMinusEmpties(xs []int, before int, empty bool, after int) bool {
	return before == specDistinct(xs) && empty && after == 0
}

func Relations(xs, ys []int) (eq, sub, psub, sup, psup, disj bool) {
	a := buildSet(xs)
	b := buildSet(ys)
	eq = a.Equal(b)
	sub = a.IsSubsetOf(b)
	psub = a.IsProperSubsetOf(b)
	sup = a.IsSupersetOf(b)
	psup = a.IsProperSupersetOf(b)
	disj = a.IsDisjointWith(b)
	return
}

// go2lean:spec Relations
func SpecRelations(xs, ys []int, eq, sub, psub, sup, psup, disj bool) bool {
	sAB := specSubset(xs, ys)
	sBA := specSubset(ys, xs)
	return eq == (sAB && sBA) &&
		sub == sAB &&
		psub == (sAB && !sBA) &&
		sup == sBA &&
		psup == (sBA && !sAB) &&
		disj == specDisjoint(xs, ys)
}

func CloneEqualIndependent(xs []int, extra int) (eqBefore bool, eqAfter bool, origHas bool) {
	s := buildSet(xs)
	dup := s.Clone()
	eqBefore = s.Equal(dup)
	dup.Insert(extra)
	eqAfter = s.Equal(dup)
	origHas = s.Contains(extra)
	return
}

// go2lean:spec CloneEqualIndependent
func SpecCloneEqualIndependent(xs []int, extra int, eqBefore bool, eqAfter bool, origHas bool) bool {
	had := specHas(xs, extra)
	return eqBefore && eqAfter == had && origHas == had
}

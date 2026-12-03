/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package union_find_int provides go2lean wrappers and postcondition specs
// directly exercising pluto/union_find (which is already non-generic).
package union_find_int

import "github.com/pschlump/pluto/union_find"

// RunOps creates a union-find of size n (clamped to [1, 32] for valid
// construction), runs a sequence of Union(p, q) pairs, and returns the
// final Count plus whether each valid unioned pair is now Connected.
func RunOps(n int, pairs []int) (int, bool) {
	if n < 1 {
		n = 1
	}
	if n > 32 {
		n = 32
	}
	uf := union_find.NewUnionFind(n)
	merges := 0
	for i := 0; i+1 < len(pairs); i += 2 {
		if uf.Union(pairs[i], pairs[i+1]) {
			merges++
		}
	}
	allConn := true
	for i := 0; i+1 < len(pairs); i += 2 {
		p, q := pairs[i], pairs[i+1]
		if p >= 0 && p < n && q >= 0 && q < n {
			if !uf.Connected(p, q) {
				allConn = false
			}
			rp, okp := uf.Find(p)
			rq, okq := uf.Find(q)
			if !okp || !okq || rp != rq {
				allConn = false
			}
		}
	}
	// Verify Count() == n - merges and reflexivity on every element.
	if uf.Count() != n-merges {
		allConn = false
	}
	for i := 0; i < n; i++ {
		if !uf.Connected(i, i) {
			allConn = false
		}
	}
	return uf.Count(), allConn
}

// SpecRunOps checks that Count stays in [1, clampedN] and every partition
// consistency invariant held across all operations.
//
// go2lean:spec RunOps
func SpecRunOps(n int, _ []int, count int, allConn bool) bool {
	if n < 1 {
		n = 1
	}
	if n > 32 {
		n = 32
	}
	return allConn && count >= 1 && count <= n
}

// OutOfRangeSafe exercises Find, Union, and Connected with arbitrary (possibly
// out-of-range) indices on a valid union-find, confirming no panic and exact
// reporting semantics.
func OutOfRangeSafe(n int, p int, q int) (bool, bool, bool) {
	if n < 1 {
		n = 1
	}
	if n > 16 {
		n = 16
	}
	uf := union_find.NewUnionFind(n)
	_, okFind := uf.Find(p)
	okConn := uf.Connected(p, q)
	okUnion := uf.Union(p, q)
	return okFind, okConn, okUnion
}

// SpecOutOfRangeSafe checks that out-of-range indices report false and valid
// distinct indices merge on a fresh union-find.
//
// go2lean:spec OutOfRangeSafe
func SpecOutOfRangeSafe(n int, p int, q int, okFind bool, okConn bool, okUnion bool) bool {
	if n < 1 {
		n = 1
	}
	if n > 16 {
		n = 16
	}
	pIn := p >= 0 && p < n
	qIn := q >= 0 && q < n
	if okFind != pIn {
		return false
	}
	if okConn != (pIn && qIn && p == q) {
		return false
	}
	return okUnion == (pIn && qIn && p != q)
}

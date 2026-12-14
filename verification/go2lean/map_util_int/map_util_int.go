/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package map_util_int provides concrete int wrappers and go2lean specs
// directly calling pluto/map_util.Difference and DifferenceFunc.
// (UniqueIndex/UniqueIndexFunc construct immutable.Map using bound method
// values lookup$bound/getOrAdd$bound that go2lean v0.1.3 treats as opaque,
// so UniqueIndex is proved by verification/dafny/map_util.dfy +
// phase10_diff_test.go and its go2lean probe witnesses are pinned in
// verification/phase10_regressions_test.go.)
package map_util_int

import "github.com/pschlump/pluto/map_util"

func mod2Eq(a, b int) bool {
	return (a & 1) == (b & 1)
}

func buildMap(ks, vs []int) map[int]int {
	n := len(ks)
	if len(vs) < n {
		n = len(vs)
	}
	m := make(map[int]int, n)
	for i := 0; i < n; i++ {
		m[ks[i]] = vs[i]
	}
	return m
}

// --- Spec-only pure helpers ---

func specLastVal(ks, vs []int, k int) (int, bool) {
	n := len(ks)
	if len(vs) < n {
		n = len(vs)
	}
	found := false
	val := 0
	for i := 0; i < n; i++ {
		if ks[i] == k {
			val = vs[i]
			found = true
		}
	}
	return val, found
}

// --- Targets and specs ---

// DifferencePartition checks exact 4-way classification of a probe key and exact
// total cardinalities for Difference(left, right).
func DifferencePartition(lk, lv, rk, rv []int, probe int) (inC, inD, inL, inR bool, sumL, sumR, lenL, lenR int) {
	left := buildMap(lk, lv)
	right := buildMap(rk, rv)
	d := map_util.Difference(left, right)
	_, inC = d.Common[probe]
	_, inD = d.Differing[probe]
	_, inL = d.LeftOnly[probe]
	_, inR = d.RightOnly[probe]
	sumL = len(d.Common) + len(d.Differing) + len(d.LeftOnly)
	sumR = len(d.Common) + len(d.Differing) + len(d.RightOnly)
	lenL = len(left)
	lenR = len(right)
	return
}

// go2lean:spec DifferencePartition
func SpecDifferencePartition(lk, lv, rk, rv []int, probe int, inC, inD, inL, inR bool, sumL, sumR, lenL, lenR int) bool {
	lVal, lOk := specLastVal(lk, lv, probe)
	rVal, rOk := specLastVal(rk, rv, probe)
	return inC == (lOk && rOk && lVal == rVal) &&
		inD == (lOk && rOk && lVal != rVal) &&
		inL == (lOk && !rOk) &&
		inR == (!lOk && rOk) &&
		sumL == lenL && sumR == lenR
}

// DifferenceFuncParity checks DifferenceFunc with custom parity equality.
func DifferenceFuncParity(lk, lv, rk, rv []int, probe int) (inC, inD, inL, inR bool) {
	left := buildMap(lk, lv)
	right := buildMap(rk, rv)
	d := map_util.DifferenceFunc(left, right, mod2Eq)
	_, inC = d.Common[probe]
	_, inD = d.Differing[probe]
	_, inL = d.LeftOnly[probe]
	_, inR = d.RightOnly[probe]
	return
}

// go2lean:spec DifferenceFuncParity
func SpecDifferenceFuncParity(lk, lv, rk, rv []int, probe int, inC, inD, inL, inR bool) bool {
	lVal, lOk := specLastVal(lk, lv, probe)
	rVal, rOk := specLastVal(rk, rv, probe)
	sameParity := (lVal & 1) == (rVal & 1)
	return inC == (lOk && rOk && sameParity) &&
		inD == (lOk && rOk && !sameParity) &&
		inL == (lOk && !rOk) &&
		inR == (!lOk && rOk)
}

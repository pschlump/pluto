/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package multiset_int provides concrete int wrappers for pluto/multiset.
package multiset_int

import "github.com/pschlump/pluto/multiset"

func eqInt(a, b int) bool   { return a == b }
func hashMod4(a int) uint64 { return uint64(a & 3) }

func AddRemoveTotal(xs []int) (count, total, distinct int) {
	m := multiset.NewHashMultisetFunc(eqInt, hashMod4)
	for _, x := range xs {
		m.Add(7, x&3)
	}
	m.Remove(7, 1)
	return m.Count(7), m.Len(), m.DistinctLen()
}

// go2lean:spec AddRemoveTotal
func SpecAddRemoveTotal(xs []int, count, total, distinct int) bool {
	sum := 0
	for _, x := range xs {
		sum += x & 3
	}
	if sum == 0 {
		return count == 0 && total == 0 && distinct == 0
	}
	wantDistinct := 0
	if sum > 1 {
		wantDistinct = 1
	}
	return count == sum-1 && total == sum-1 && distinct == wantDistinct
}

func LinkedFirstOrder(xs []int) (entries []int) {
	m := multiset.NewLinkedHashMultisetFunc(eqInt, hashMod4)
	for _, x := range xs {
		m.Add(x, 1)
	}
	for _, e := range m.EntriesSlice() {
		entries = append(entries, e.Value, e.Count)
	}
	return entries
}

// go2lean:spec LinkedFirstOrder
func SpecLinkedFirstOrder(xs []int, entries []int) bool {
	position := 0
	for i, x := range xs {
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == x {
				first = false
			}
		}
		if !first {
			continue
		}
		if len(entries) < position+2 || entries[position] != x {
			return false
		}
		count := 0
		for _, y := range xs {
			if y == x {
				count++
			}
		}
		if entries[position+1] != count {
			return false
		}
		position += 2
	}
	return len(entries) == position
}

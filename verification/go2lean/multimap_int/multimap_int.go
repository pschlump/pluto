/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package multimap_int provides concrete int wrappers for pluto/multimap.
package multimap_int

import (
	"sort"

	"github.com/pschlump/pluto/multimap"
)

func eqInt(a, b int) bool   { return a == b }
func hashMod4(a int) uint64 { return uint64(a & 3) }
func compareInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func ListBatch(a, b, c int) (values []int, length, keys int) {
	m := multimap.NewListMultimapFunc(eqInt, hashMod4, eqInt)
	m.PutAll(1, []int{a, b})
	m.Put(1, a)
	m.Remove(1, a)
	m.ReplaceValues(2, []int{c, c})
	one, _ := m.Get(1)
	two, _ := m.Get(2)
	values = append(one, two...)
	return values, m.Len(), m.KeyLen()
}

// go2lean:spec ListBatch
func SpecListBatch(a, b, c int, values []int, length, keys int) bool {
	return len(values) == 4 && values[0] == b && values[1] == a && values[2] == c && values[3] == c && length == 4 && keys == 2
}

func SetBatch(a, b, c int) (one, two []int, length, keys int) {
	m := multimap.NewSetMultimapFunc(eqInt, hashMod4, eqInt, hashMod4)
	m.PutAll(1, []int{a, b, a})
	m.Put(1, b)
	m.ReplaceValues(2, []int{c, c})
	one, _ = m.Get(1)
	two, _ = m.Get(2)
	sort.Ints(one)
	return one, two, m.Len(), m.KeyLen()
}

// go2lean:spec SetBatch
func SpecSetBatch(a, b, c int, one, two []int, length, keys int) bool {
	wantOne := []int{a}
	if b != a {
		wantOne = append(wantOne, b)
		sort.Ints(wantOne)
	}
	if len(one) != len(wantOne) || len(two) != 1 || two[0] != c || keys != 2 || length != len(wantOne)+1 {
		return false
	}
	for i := range wantOne {
		if one[i] != wantOne[i] {
			return false
		}
	}
	return true
}

func SortedBatch(a, b, c int) (one, two []int, length, keys int) {
	m := multimap.NewSortedSetMultimapFunc(eqInt, hashMod4, compareInt)
	m.PutAll(1, []int{a, b, a})
	m.ReplaceValues(2, []int{c, c})
	one, _ = m.Get(1)
	two, _ = m.Get(2)
	return one, two, m.Len(), m.KeyLen()
}

// go2lean:spec SortedBatch
func SpecSortedBatch(a, b, c int, one, two []int, length, keys int) bool {
	return SpecSetBatch(a, b, c, one, two, length, keys)
}

func GlobalOrder(a, b, c int) (entries []int) {
	m := multimap.NewLinkedListMultimapFunc(eqInt, hashMod4, eqInt)
	m.Put(1, a)
	m.Put(2, b)
	m.Put(1, c)
	m.Remove(1, a)
	m.Put(1, a)
	for _, e := range m.EntriesSlice() {
		entries = append(entries, e.Key, e.Value)
	}
	return entries
}

// go2lean:spec GlobalOrder
func SpecGlobalOrder(a, b, c int, entries []int) bool {
	want := []int{2, b, 1, c, 1, a}
	if len(entries) != len(want) {
		return false
	}
	for i := range want {
		if entries[i] != want[i] {
			return false
		}
	}
	return true
}

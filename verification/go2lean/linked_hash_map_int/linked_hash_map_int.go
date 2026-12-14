/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package linked_hash_map_int provides concrete int wrappers for pluto/linked_hash_map.
package linked_hash_map_int

import "github.com/pschlump/pluto/linked_hash_map"

func eqInt(a, b int) bool   { return a == b }
func hashMod4(a int) uint64 { return uint64(a & 3) }

func FirstInsertionOrder(a, b, c, d int) (native, probing []int, same bool) {
	n := linked_hash_map.New[int, int]()
	p := linked_hash_map.NewFunc[int, int](eqInt, hashMod4)
	n.Put(1, a)
	p.Put(1, a)
	n.Put(2, b)
	p.Put(2, b)
	n.Put(1, c)
	p.Put(1, c)
	n.Delete(1)
	p.Delete(1)
	n.Put(1, d)
	p.Put(1, d)
	ne, pe := n.EntriesSlice(), p.EntriesSlice()
	native = []int{ne[0].Key, ne[0].Value, ne[1].Key, ne[1].Value}
	probing = []int{pe[0].Key, pe[0].Value, pe[1].Key, pe[1].Value}
	same = n.Equal(p, eqInt)
	return
}

// go2lean:spec FirstInsertionOrder
func SpecFirstInsertionOrder(a, b, c, d int, native, probing []int, same bool) bool {
	if !same || len(native) != 4 || len(probing) != 4 {
		return false
	}
	want := []int{2, b, 1, d}
	for i := 0; i < 4; i++ {
		if native[i] != want[i] || probing[i] != want[i] {
			return false
		}
	}
	return true
}

func UpdateDoesNotMove(a, b, c int) (keys, values []int) {
	m := linked_hash_map.NewFunc[int, int](eqInt, hashMod4)
	m.Put(1, a)
	m.Put(2, b)
	m.Put(1, c)
	entries := m.EntriesSlice()
	return []int{entries[0].Key, entries[1].Key}, []int{entries[0].Value, entries[1].Value}
}

// go2lean:spec UpdateDoesNotMove
func SpecUpdateDoesNotMove(a, b, c int, keys, values []int) bool {
	return len(keys) == 2 && len(values) == 2 && keys[0] == 1 && keys[1] == 2 && values[0] == c && values[1] == b
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package bimap_int provides concrete int wrappers for pluto/bimap.
package bimap_int

import "github.com/pschlump/pluto/bimap"

func eqInt(a, b int) bool   { return a == b }
func hashMod4(a int) uint64 { return uint64(a & 3) }

func ConflictRollback(key, value int) (conflict bool, length, value1 int, found1 bool, key2 int, found2, roundTrip bool) {
	m := bimap.NewHashBiMapFunc(eqInt, hashMod4, eqInt, hashMod4)
	_ = m.Put(1, 2)
	err := m.Put(key, value)
	value1, found1 = m.GetValue(1)
	key2, found2 = m.GetKey(2)
	return err != nil, m.Len(), value1, found1, key2, found2, m.Inverse().Inverse() == m
}

// go2lean:spec ConflictRollback
func SpecConflictRollback(key, value int, conflict bool, length, value1 int, found1 bool, key2 int, found2, roundTrip bool) bool {
	wantConflict := value == 2 && key != 1
	if conflict != wantConflict || !roundTrip || !found1 {
		return false
	}
	if wantConflict {
		return length == 1 && value1 == 2 && found2 && key2 == 1
	}
	if key == 1 {
		return length == 1 && value1 == value && found2 == (value == 2) && (!found2 || key2 == 1)
	}
	return length == 2 && value1 == 2 && found2 && key2 == 1
}

func ForceAndDelete(key, value int) (length int, oldValue int, deleted bool, value1 int, found1 bool, key2 int, found2 bool) {
	m := bimap.NewHashBiMapFunc(eqInt, hashMod4, eqInt, hashMod4)
	m.ForcePut(1, 2)
	m.ForcePut(3, 4)
	m.ForcePut(key, value)
	oldValue, deleted = m.DeleteKey(key)
	value1, found1 = m.GetValue(1)
	key2, found2 = m.GetKey(2)
	return m.Len(), oldValue, deleted, value1, found1, key2, found2
}

// go2lean:spec ForceAndDelete
func SpecForceAndDelete(key, value int, length int, oldValue int, deleted bool, value1 int, found1 bool, key2 int, found2 bool) bool {
	if !deleted || oldValue != value {
		return false
	}
	remainA := key != 1 && value != 2
	remainB := key != 3 && value != 4
	wantLen := 0
	if remainA {
		wantLen++
	}
	if remainB {
		wantLen++
	}
	return length == wantLen && found1 == remainA && (!found1 || value1 == 2) &&
		found2 == remainA && (!found2 || key2 == 1)
}

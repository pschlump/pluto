/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/bimap"
	"github.com/pschlump/pluto/linked_hash_map"
	"github.com/pschlump/pluto/multiset"
)

func TestPhase11GuavaMapsAndMultisetsRegressions(t *testing.T) {
	eqInt := func(a, b int) bool { return a == b }
	hashInt := func(a int) uint64 { return uint64(a & 3) }

	t.Run("bimap", func(t *testing.T) {
		m := bimap.NewHashBiMapFunc(eqInt, hashInt, eqInt, hashInt)
		if err := m.Put(1, 10); err != nil {
			t.Fatal(err)
		}
		inv := m.Inverse()
		if err := m.Put(2, 10); err != bimap.ErrValueConflict {
			t.Fatalf("conflict error = %v", err)
		}
		if m.Len() != 1 || m.ContainsKey(2) || inv.Inverse() != m {
			t.Fatal("conflict changed the bijection or detached inverse")
		}
		m.ForcePut(2, 10)
		if m.Len() != 1 || m.ContainsKey(1) || !m.ContainsKey(2) || !inv.ContainsKey(10) {
			t.Fatal("ForcePut did not evict both old directions")
		}
		before := m.EntriesSlice()
		if err := m.UnmarshalJSON([]byte(`[{"key":3,"value":30},{"key":4,"value":30}]`)); err == nil {
			t.Fatal("JSON value conflict should fail")
		}
		if !reflect.DeepEqual(m.EntriesSlice(), before) || inv.Inverse() != m {
			t.Fatal("failed JSON replace changed or detached the map")
		}
		if err := m.UnmarshalJSON([]byte(`[{"key":3,"value":30},{"key":4,"value":40}]`)); err != nil {
			t.Fatal(err)
		}
		if inv.Inverse() != m || m.Len() != 2 || !inv.ContainsKey(30) {
			t.Fatal("successful JSON replace detached inverse")
		}
		var nilMap *bimap.HashBiMap[int, int]
		if nilMap.Len() != 0 || nilMap.Inverse() != nil || nilMap.ContainsKey(1) {
			t.Fatal("nil bimap reads should be empty")
		}
		mustPanic(t, "nil bimap Put", func() { _ = nilMap.Put(1, 2) })
	})

	t.Run("linked_hash_map", func(t *testing.T) {
		m := linked_hash_map.NewFunc[int, int](eqInt, hashInt)
		m.Put(1, 10)
		m.Put(2, 20)
		m.Put(1, 11)
		if got := m.EntriesSlice(); !reflect.DeepEqual(got, []linked_hash_map.Entry[int, int]{{Key: 1, Value: 11}, {Key: 2, Value: 20}}) {
			t.Fatalf("update moved key: %v", got)
		}
		m.Delete(1)
		m.Put(1, 12)
		if got := m.EntriesSlice(); got[0].Key != 2 || got[1].Key != 1 {
			t.Fatalf("delete/reinsert order = %v", got)
		}
		if err := m.UnmarshalJSON([]byte(`[{"key":5,"value":50},{"key":6,"value":60},{"key":5,"value":51}]`)); err != nil {
			t.Fatal(err)
		}
		want := []linked_hash_map.Entry[int, int]{{Key: 5, Value: 51}, {Key: 6, Value: 60}}
		if got := m.EntriesSlice(); !reflect.DeepEqual(got, want) {
			t.Fatalf("JSON duplicate order = %v, want %v", got, want)
		}
		before := m.EntriesSlice()
		if err := m.UnmarshalJSON([]byte(`not-json`)); err == nil || !reflect.DeepEqual(m.EntriesSlice(), before) {
			t.Fatal("malformed JSON changed linked map")
		}
		var zero linked_hash_map.Map[int, int]
		if zero.Len() != 0 || zero.ContainsKey(1) {
			t.Fatal("zero linked map reads should be empty")
		}
		mustPanic(t, "zero linked map Put", func() { zero.Put(1, 2) })
	})

	t.Run("multiset", func(t *testing.T) {
		linked := multiset.NewLinkedHashMultisetFunc(eqInt, hashInt)
		linked.Add(3, 2)
		linked.Add(1, 1)
		linked.Add(3, 4)
		if got := linked.EntriesSlice(); !reflect.DeepEqual(got, []multiset.Entry[int]{{Value: 3, Count: 6}, {Value: 1, Count: 1}}) {
			t.Fatalf("linked count update order = %v", got)
		}
		linked.Remove(3, 6)
		linked.Add(3, 1)
		if got := linked.EntriesSlice(); got[0].Value != 1 || got[1].Value != 3 {
			t.Fatalf("linked reinsert order = %v", got)
		}

		for name, makeSet := range map[string]func() interface {
			Add(int, int) int
			Len() int
			Count(int) int
		}{
			"hash": func() interface {
				Add(int, int) int
				Len() int
				Count(int) int
			} {
				return multiset.NewHashMultiset[int]()
			},
			"linked": func() interface {
				Add(int, int) int
				Len() int
				Count(int) int
			} {
				return multiset.NewLinkedHashMultiset[int]()
			},
			"tree": func() interface {
				Add(int, int) int
				Len() int
				Count(int) int
			} {
				return multiset.NewTreeMultiset[int]()
			},
		} {
			m := makeSet()
			m.Add(7, math.MaxInt)
			mustPanic(t, name+" overflow", func() { m.Add(7, 1) })
			if m.Len() != math.MaxInt || m.Count(7) != math.MaxInt {
				t.Fatalf("%s overflow changed counts", name)
			}
			mustPanic(t, name+" negative", func() { m.Add(7, -1) })
		}

		tree := multiset.NewTreeMultiset[int]()
		for _, v := range []int{8, 2, 5, 1, 9, 4, 7, 3, 6} {
			tree.Add(v, v%3+1)
		}
		r := tree.SubRange(3, true, 8, false)
		if got := r.Slice(); !reflect.DeepEqual(got, []int{3, 4, 4, 5, 5, 5, 6, 7, 7}) {
			t.Fatalf("tree range = %v", got)
		}
		r.Add(4, 10)
		if tree.Count(4) != 2 || tree.Len() != 18 {
			t.Fatal("tree range is not an independent snapshot")
		}
		if floor, ok := tree.Floor(6); !ok || floor != 6 {
			t.Fatalf("Floor(6) = %d,%v", floor, ok)
		}
		if ceil, ok := tree.Ceil(6); !ok || ceil != 6 {
			t.Fatalf("Ceil(6) = %d,%v", ceil, ok)
		}
		if err := tree.UnmarshalJSON([]byte(`[{"value":2,"count":9},{"value":3,"count":-1}]`)); err == nil {
			t.Fatal("negative tree JSON count should fail")
		}
		if tree.Count(2) != 3 || tree.Len() != 18 {
			t.Fatal("negative JSON count changed tree")
		}
	})
}

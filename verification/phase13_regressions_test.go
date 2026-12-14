/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/pschlump/pluto/bimap"
	"github.com/pschlump/pluto/immutable"
	"github.com/pschlump/pluto/multimap"
	"github.com/pschlump/pluto/range_map"
	"github.com/pschlump/pluto/range_set"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/table"
)

func TestPhase13ArrayRoundTripRegression(t *testing.T) {
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	a := table.NewArrayTableFunc[int, int, int]([]int{0, 1}, []int{0, 1}, eq, hash, eq, hash)
	a.Put(0, 0, -3)
	a.Put(1, 1, -2)
	a.Put(0, 0, -2)
	a.Delete(0, 0)
	a.Put(0, 0, -2)
	if _, _, err := a.Put(2, 0, -3); err == nil {
		t.Fatal("outside-universe Put succeeded")
	}
	a = a.Transpose()
	var cells []table.Cell[int, int, int]
	for cell := range a.Cells() {
		cells = append(cells, cell)
	}
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].Row != cells[j].Row {
			return cells[i].Row < cells[j].Row
		}
		return cells[i].Column < cells[j].Column
	})
	want := []table.Cell[int, int, int]{{Row: 0, Column: 0, Value: -2}, {Row: 1, Column: 1, Value: -2}}
	if !reflect.DeepEqual(cells, want) {
		t.Fatalf("transpose = %v, want %v", cells, want)
	}
}

func TestPhase13LiveViewsAndImmutableFamilies(t *testing.T) {
	t.Run("table_views_and_freeze", func(t *testing.T) {
		h := table.NewHashTable[int, int, int]()
		view := h.CellView(1, 2)
		view.Put(10)
		h.Put(1, 2, 11)
		if value, found := view.Get(); !found || value != 11 {
			t.Fatalf("CellView is detached: %d,%v", value, found)
		}
		h.RowView(1).Put(3, 12)
		if !h.ColumnView(3).Contains(1) {
			t.Fatal("RowView/ColumnView do not write through")
		}
		frozen := h.Freeze()
		h.Put(1, 2, 99)
		h.Put(1, 3, 99)
		if value, _ := frozen.Get(1, 2); value != 11 {
			t.Fatal("Freeze retained mutable table cells")
		}
		row := frozen.Row(1)
		row[0].Value = 999
		if frozen.Row(1)[0].Value == 999 {
			t.Fatal("immutable Row exposed backing cells")
		}
	})

	t.Run("list_set_and_sorted", func(t *testing.T) {
		values := []int{3, 1, 2, 1}
		list := immutable.NewList(values)
		set := immutable.NewSet(values)
		sorted := immutable.NewSortedSet(values)
		values[0] = 99
		if value, _ := list.At(0); value != 3 || !set.Contains(3) || !sorted.Contains(3) {
			t.Fatal("constructor retained caller backing data")
		}
		if got := sorted.SubRange(1, true, 2, true).Slice(); !reflect.DeepEqual(got, []int{1, 2}) {
			t.Fatalf("SortedSet.SubRange = %v", got)
		}
		mustPanic(t, "immutable SubList bounds", func() { list.SubList(-1, 2) })
		copy := set.Slice()
		copy[0] = 999
		if set.Slice()[0] == 999 {
			t.Fatal("Set.Slice exposed backing data")
		}
	})

	t.Run("maps_and_bimap", func(t *testing.T) {
		entries := []immutable.Entry[int, int]{{Key: 1, Value: 10}, {Key: 2, Value: 20}}
		m, err := immutable.NewMap(entries)
		if err != nil {
			t.Fatal(err)
		}
		sm, err := immutable.NewSortedMap(entries)
		if err != nil {
			t.Fatal(err)
		}
		entries[0].Value = 99
		if value, _ := m.Get(1); value != 10 {
			t.Fatal("Map retained caller entries")
		}
		if value, _ := sm.Get(1); value != 10 {
			t.Fatal("SortedMap retained caller entries")
		}
		copy := m.EntriesSlice()
		copy[0].Value = 999
		if value, _ := m.Get(1); value == 999 {
			t.Fatal("Map.EntriesSlice exposed backing data")
		}
		if _, err := immutable.NewMap([]immutable.Entry[int, int]{{Key: 1, Value: 1}, {Key: 1, Value: 2}}); err == nil {
			t.Fatal("Map accepted duplicate keys")
		}
		associations := []bimap.Association[int, int]{{Key: 1, Value: 10}, {Key: 2, Value: 20}}
		b, err := immutable.NewBiMap(associations)
		if err != nil {
			t.Fatal(err)
		}
		associations[0].Value = 99
		if value, _ := b.GetValue(1); value != 10 || b.Inverse().Inverse() != b {
			t.Fatal("BiMap copy/inverse invariant failed")
		}
	})

	t.Run("multiset_and_multimap", func(t *testing.T) {
		ms := immutable.NewMultiset([]int{1, 2, 1})
		entries := ms.EntriesSlice()
		entries[0].Count = 99
		if ms.Count(1) != 2 || ms.Len() != 3 || ms.DistinctLen() != 2 {
			t.Fatal("Multiset counts or entries changed")
		}
		associations := []multimap.Association[int, int]{{Key: 1, Value: 10}, {Key: 1, Value: 11}, {Key: 2, Value: 20}}
		mm := immutable.NewMultimap(associations)
		associations[0].Value = 99
		values, _ := mm.Get(1)
		if !reflect.DeepEqual(values, []int{10, 11}) || mm.ValueCount(1) != 2 {
			t.Fatalf("Multimap constructor or grouping changed: %v", values)
		}
		values[0] = 999
		again, _ := mm.Get(1)
		if again[0] == 999 {
			t.Fatal("Multimap.Get exposed shared group backing")
		}
		for _, values := range mm.AsMap() {
			values[0] = 888
		}
		third, _ := mm.Get(1)
		if third[0] == 888 {
			t.Fatal("Multimap.AsMap exposed shared group backing")
		}
	})

	t.Run("ranges", func(t *testing.T) {
		rs := range_set.NewRangeSet[int]()
		rs.Add(ranges.Closed(1, 3))
		frozenSet := immutable.FreezeRangeSet(rs)
		rs.Add(ranges.Closed(10, 12))
		if frozenSet.Len() != 1 || !frozenSet.Contains(2) || frozenSet.Contains(10) {
			t.Fatal("RangeSet freeze changed with source")
		}
		rm := range_map.NewRangeMap[int, string]()
		rm.Put(ranges.Closed(1, 3), "a")
		frozenMap := immutable.FreezeRangeMap(rm)
		rm.Put(ranges.Closed(10, 12), "b")
		if frozenMap.Len() != 1 {
			t.Fatal("RangeMap freeze changed with source")
		}
		entries := frozenMap.EntriesSlice()
		entries[0].Value = "changed"
		if frozenMap.EntriesSlice()[0].Value != "a" {
			t.Fatal("RangeMap.EntriesSlice exposed backing data")
		}
	})
}

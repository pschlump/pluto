/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"reflect"
	"testing"

	"github.com/pschlump/pluto/multimap"
)

type p12RegressionMulti interface {
	Put(int, int) bool
	PutAll(int, []int) int
	Get(int) ([]int, bool)
	Remove(int, int) bool
	RemoveAll(int) []int
	ReplaceValues(int, []int) []int
	ContainsKey(int) bool
	ContainsEntry(int, int) bool
	Len() int
	KeyLen() int
	Clear()
	EntriesSlice() []multimap.Association[int, int]
	GetView(int) *multimap.ValuesView[int, int]
	AsMapView() *multimap.MapView[int, int]
	AsMap() multimap.MapSnapshot[int, int]
}

func p12RegressionNew(variant int) p12RegressionMulti {
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	compare := func(a, b int) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	}
	switch variant {
	case 0:
		return multimap.NewListMultimapFunc(eq, hash, eq)
	case 1:
		return multimap.NewSetMultimapFunc(eq, hash, eq, hash)
	case 2:
		return multimap.NewSortedSetMultimapFunc(eq, hash, compare)
	case 3:
		return multimap.NewLinkedListMultimapFunc(eq, hash, eq)
	default:
		return multimap.NewLinkedHashMultimapFunc(eq, hash, eq, hash)
	}
}

func TestPhase12MultiMapRegressions(t *testing.T) {
	for variant := 0; variant < 5; variant++ {
		t.Run([]string{"list", "set", "sorted", "linked_list", "linked_hash"}[variant], func(t *testing.T) {
			m := p12RegressionNew(variant)
			view := m.GetView(7)
			if !view.Add(3) || !m.ContainsEntry(7, 3) || !view.Contains(3) {
				t.Fatal("view add did not write through")
			}
			m.Put(7, 4)
			got, found := view.Get()
			if !found || len(got) != 2 {
				t.Fatalf("view is detached: %v, %v", got, found)
			}
			got[0] = 99
			again, _ := m.Get(7)
			for _, value := range again {
				if value == 99 {
					t.Fatal("Get exposed backing values")
				}
			}
			mapView := m.AsMapView()
			mapView.Get(7).Add(5)
			if !view.Contains(5) {
				t.Fatal("MapView and ValuesView are not coupled")
			}
			snapshot := m.AsMap()
			m.Put(7, 6)
			old, _ := snapshot.Get(7)
			if len(old) != 3 {
				t.Fatalf("snapshot changed with parent: %v", old)
			}
			old[0] = 100
			oldAgain, _ := snapshot.Get(7)
			if oldAgain[0] == 100 {
				t.Fatal("snapshot Get exposed its values")
			}
			m.ReplaceValues(7, nil)
			if m.ContainsKey(7) || !view.IsEmpty() || m.KeyLen() != 0 || m.Len() != 0 {
				t.Fatal("empty replacement retained a key or detached view")
			}
			if added := m.PutAll(8, []int{2, 2}); added == 0 || !m.ContainsKey(8) {
				t.Fatal("non-empty PutAll did not install key")
			}
			m.RemoveAll(8)
			if m.ContainsKey(8) || m.PutAll(8, nil) != 0 || m.ContainsKey(8) {
				t.Fatal("empty collection key invariant failed")
			}
			m.Put(9, 1)
			m.Clear()
			if m.Len() != 0 || m.KeyLen() != 0 || m.ContainsKey(9) {
				t.Fatal("Clear retained multimap state")
			}
			var nilList *multimap.ListMultimap[int, int]
			if nilList.ValueCount(1) != 0 {
				t.Fatal("nil multimap reads should be empty")
			}
			mustPanic(t, "nil multimap Put", func() { nilList.Put(1, 2) })
		})
	}

	t.Run("linked_global_order", func(t *testing.T) {
		m := multimap.NewLinkedListMultimap[int, int]()
		m.Put(1, 10)
		m.Put(2, 20)
		m.Put(1, 11)
		m.Remove(1, 10)
		m.Put(1, 10)
		want := []multimap.Association[int, int]{{Key: 2, Value: 20}, {Key: 1, Value: 11}, {Key: 1, Value: 10}}
		if got := m.EntriesSlice(); !reflect.DeepEqual(got, want) {
			t.Fatalf("global order = %v, want %v", got, want)
		}
	})

	t.Run("latest_representatives", func(t *testing.T) {
		type tagged struct{ id, tag int }
		eq := func(a, b tagged) bool { return a.id == b.id }
		hash := func(a tagged) uint64 { return uint64(a.id) }
		m := multimap.NewSetMultimapFunc(eq, hash, eq, hash)
		m.Put(tagged{1, 10}, tagged{2, 20})
		if m.Put(tagged{1, 11}, tagged{2, 21}) {
			t.Fatal("duplicate set association was added")
		}
		entries := m.EntriesSlice()
		if len(entries) != 1 || entries[0].Key.tag != 10 || entries[0].Value.tag != 21 {
			t.Fatalf("duplicate representative semantics changed: %v", entries)
		}
		m.Put(tagged{1, 11}, tagged{3, 30})
		for _, entry := range m.EntriesSlice() {
			if entry.Value.id == 2 && entry.Key.tag != 11 {
				t.Fatalf("adding write did not replace key representative: %v", entry)
			}
		}
	})
}

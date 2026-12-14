/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package multimap_gobra_test

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/pschlump/pluto/multimap"
)

type gobraMulti struct {
	key0, value0 int
	key1, value1 int
	size         int
	unique       bool
}

func (m *gobraMulti) contains(key, value int) bool {
	return m.size > 0 && m.key0 == key && m.value0 == value || m.size == 2 && m.key1 == key && m.value1 == value
}

func (m *gobraMulti) Put(key, value int) bool {
	if m.unique && m.contains(key, value) {
		return false
	}
	if m.size == 0 {
		m.key0, m.value0 = key, value
	} else {
		m.key1, m.value1 = key, value
	}
	m.size++
	return true
}

func (m *gobraMulti) Remove(key, value int) bool {
	if m.size > 0 && m.key0 == key && m.value0 == value {
		if m.size == 2 {
			m.key0, m.value0 = m.key1, m.value1
		}
		m.size--
		return true
	}
	if m.size == 2 && m.key1 == key && m.value1 == value {
		m.size = 1
		return true
	}
	return false
}

func (m *gobraMulti) associations() [][2]int {
	if m.size == 0 {
		return nil
	}
	if m.size == 1 {
		return [][2]int{{m.key0, m.value0}}
	}
	return [][2]int{{m.key0, m.value0}, {m.key1, m.value1}}
}

type p12ViewMulti interface {
	Put(int, int) bool
	Get(int) ([]int, bool)
	Remove(int, int) bool
	Len() int
	KeyLen() int
	Clear()
	EntriesSlice() []multimap.Association[int, int]
	GetView(int) *multimap.ValuesView[int, int]
}

func p12NewViewMulti(variant int) p12ViewMulti {
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	compare := func(a, b int) int { return a - b }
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

func p12Canonical(entries []multimap.Association[int, int]) string {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Key != entries[j].Key {
			return entries[i].Key < entries[j].Key
		}
		return entries[i].Value < entries[j].Value
	})
	return fmt.Sprint(entries)
}

func TestGobraMultiMapDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(12011))
	for variant := 0; variant < 5; variant++ {
		for trial := 0; trial < 60; trial++ {
			g := &gobraMulti{unique: variant == 1 || variant == 2 || variant == 4}
			p := p12NewViewMulti(variant)
			for step := 0; step < 100; step++ {
				key, value := rng.Intn(2), rng.Intn(3)
				canAdd := g.size < 2 || g.unique && g.contains(key, value)
				op := rng.Intn(8)
				if !canAdd && op < 4 {
					op = 4 + rng.Intn(4)
				}
				switch op {
				case 0, 1:
					if g.Put(key, value) != p.Put(key, value) {
						t.Fatalf("variant %d Put(%d,%d) mismatch", variant, key, value)
					}
				case 2, 3:
					view := p.GetView(key)
					if g.Put(key, value) != view.Add(value) {
						t.Fatalf("variant %d view.Add(%d,%d) mismatch", variant, key, value)
					}
				case 4, 5:
					if g.Remove(key, value) != p.Remove(key, value) {
						t.Fatalf("variant %d Remove mismatch", variant)
					}
				case 6:
					view := p.GetView(key)
					if g.Remove(key, value) != view.Remove(value) {
						t.Fatalf("variant %d view.Remove mismatch", variant)
					}
				default:
					g.size = 0
					p.Clear()
				}
				var production []multimap.Association[int, int]
				for _, a := range g.associations() {
					production = append(production, multimap.Association[int, int]{Key: a[0], Value: a[1]})
				}
				if p.Len() != g.size || p12Canonical(p.EntriesSlice()) != p12Canonical(production) {
					t.Fatalf("variant %d step %d: go entries=%v model=%v", variant, step, p.EntriesSlice(), production)
				}
				for key := 0; key < 2; key++ {
					values, _ := p.Get(key)
					sort.Ints(values)
					viewValues, _ := p.GetView(key).Get()
					sort.Ints(viewValues)
					if fmt.Sprint(values) != fmt.Sprint(viewValues) {
						t.Fatalf("variant %d key %d view is detached", variant, key)
					}
				}
			}
		}
	}
}

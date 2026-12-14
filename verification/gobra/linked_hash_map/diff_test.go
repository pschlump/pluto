/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package linked_hash_map_gobra_test

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/linked_hash_map"
)

type gobraOrderedMap struct {
	key0, value0 int
	key1, value1 int
	size         int
}

func (m *gobraOrderedMap) Put(key, value int) {
	if m.size == 0 {
		m.key0, m.value0, m.size = key, value, 1
	} else if m.key0 == key {
		m.value0 = value
	} else if m.size == 1 {
		m.key1, m.value1, m.size = key, value, 2
	} else {
		m.value1 = value
	}
}

func (m *gobraOrderedMap) Delete(key int) bool {
	if m.size > 0 && m.key0 == key {
		if m.size == 2 {
			m.key0, m.value0 = m.key1, m.value1
		}
		m.size--
		return true
	}
	if m.size == 2 && m.key1 == key {
		m.size = 1
		return true
	}
	return false
}

func (m *gobraOrderedMap) String() string {
	if m.size == 0 {
		return "-"
	}
	if m.size == 1 {
		return fmt.Sprintf("%d:%d", m.key0, m.value0)
	}
	return fmt.Sprintf("%d:%d,%d:%d", m.key0, m.value0, m.key1, m.value1)
}

func TestGobraLinkedHashMapDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(11012))
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	for trial := 0; trial < 100; trial++ {
		var g gobraOrderedMap
		var p *linked_hash_map.Map[int, int]
		if trial%2 == 0 {
			p = linked_hash_map.New[int, int]()
		} else {
			p = linked_hash_map.NewFunc[int, int](eq, hash)
		}
		for step := 0; step < 100; step++ {
			k, v := rng.Intn(3), rng.Intn(5)
			op := rng.Intn(8)
			if g.size == 2 && op < 5 && k != g.key0 && k != g.key1 {
				if rng.Intn(2) == 0 {
					k = g.key0
				} else {
					k = g.key1
				}
			}
			switch {
			case op < 5:
				g.Put(k, v)
				p.Put(k, v)
			case op < 7:
				gd := g.Delete(k)
				_, pd := p.Delete(k)
				if gd != pd {
					t.Fatalf("Delete(%d) mismatch", k)
				}
			default:
				g.size = 0
				p.Clear()
			}
			entries := p.EntriesSlice()
			got := "-"
			if len(entries) == 1 {
				got = fmt.Sprintf("%d:%d", entries[0].Key, entries[0].Value)
			} else if len(entries) == 2 {
				got = fmt.Sprintf("%d:%d,%d:%d", entries[0].Key, entries[0].Value, entries[1].Key, entries[1].Value)
			}
			if got != g.String() {
				t.Fatalf("step %d entries = %q, model=%q", step, got, g.String())
			}
		}
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bimap_gobra_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/bimap"
)

type gobraBiMap struct {
	key, value, size int
}

func (m *gobraBiMap) Put(key, value int) (added, conflict bool) {
	if m.size == 1 && m.value == value && m.key != key {
		return false, true
	}
	added = m.size == 0 || m.key != key || m.value != value
	m.key, m.value, m.size = key, value, 1
	return added, false
}

func (m *gobraBiMap) ForcePut(key, value int) { m.key, m.value, m.size = key, value, 1 }

func (m *gobraBiMap) DeleteKey(key int) bool {
	if m.size == 1 && m.key == key {
		m.size = 0
		return true
	}
	return false
}

func (m *gobraBiMap) DeleteValue(value int) bool {
	if m.size == 1 && m.value == value {
		m.size = 0
		return true
	}
	return false
}

func TestGobraBiMapDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(11011))
	for trial := 0; trial < 100; trial++ {
		var g gobraBiMap
		p := bimap.NewHashBiMap[int, int]()
		for step := 0; step < 80; step++ {
			k, v := rng.Intn(3), rng.Intn(3)
			op := rng.Intn(6)
			if g.size == 1 && op <= 2 && k != g.key && v != g.value {
				k = g.key
			}
			switch op {
			case 0, 1:
				_, gc := g.Put(k, v)
				err := p.Put(k, v)
				if gc != (err != nil) {
					t.Fatalf("Put(%d,%d): gobra conflict=%v pluto=%v", k, v, gc, err != nil)
				}
			case 2:
				g.ForcePut(k, v)
				p.ForcePut(k, v)
			case 3:
				gd := g.DeleteKey(k)
				_, pd := p.DeleteKey(k)
				if gd != pd {
					t.Fatalf("DeleteKey(%d) mismatch", k)
				}
			case 4:
				gd := g.DeleteValue(v)
				_, pd := p.DeleteValue(v)
				if gd != pd {
					t.Fatalf("DeleteValue(%d) mismatch", v)
				}
			case 5:
				if rng.Intn(10) == 0 {
					g.size = 0
					p.Clear()
				}
			}
			if p.Len() != g.size {
				t.Fatalf("len = %d, want %d", p.Len(), g.size)
			}
			for x := 0; x < 3; x++ {
				pv, pf := p.GetValue(x)
				pk, kf := p.Inverse().GetValue(x)
				if pf != (g.size == 1 && g.key == x) || (pf && pv != g.value) {
					t.Fatalf("GetValue(%d) = (%d,%v), model=(%d,%d,%d)", x, pv, pf, g.key, g.value, g.size)
				}
				if kf != (g.size == 1 && g.value == x) || (kf && pk != g.key) {
					t.Fatalf("GetKey(%d) = (%d,%v), model=(%d,%d,%d)", x, pk, kf, g.key, g.value, g.size)
				}
			}
		}
	}
}

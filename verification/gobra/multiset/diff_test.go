/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package multiset_gobra_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/multiset"
)

type gobraMulti struct {
	value, count, total, size int
}

func gobraCheckedAddition(left, right int) (int, bool) {
	if right < 0 || (right > 0 && left > math.MaxInt-right) {
		return left, false
	}
	return left + right, true
}

func (m *gobraMulti) Add(value, occurrences int) bool {
	sum, ok := gobraCheckedAddition(m.total, occurrences)
	if !ok {
		return false
	}
	if occurrences > 0 {
		m.value = value
		m.count += occurrences
		m.total = sum
		m.size = 1
	}
	return true
}

func (m *gobraMulti) SetCount(value, count int) bool {
	if count < 0 || (count > m.count && m.total > math.MaxInt-(count-m.count)) {
		return false
	}
	if count == 0 {
		m.count, m.total, m.size = 0, 0, 0
	} else {
		m.value, m.count, m.total, m.size = value, count, count, 1
	}
	return true
}

func (m *gobraMulti) Remove(occurrences int) bool {
	if occurrences < 0 {
		return false
	}
	if m.size == 1 && occurrences >= m.count {
		m.count, m.total, m.size = 0, 0, 0
	} else if m.size == 1 {
		m.count -= occurrences
		m.total -= occurrences
	}
	return true
}

type productionMulti interface {
	Add(int, int) int
	Remove(int, int) int
	SetCount(int, int) int
	Count(int) int
	Len() int
	DistinctLen() int
	Clear()
}

func multiPanics(fn func()) (did bool) {
	defer func() { did = recover() != nil }()
	fn()
	return false
}

func TestGobraMultisetDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(11013))
	for trial := 0; trial < 90; trial++ {
		var g gobraMulti
		var p productionMulti
		switch trial % 3 {
		case 0:
			p = multiset.NewHashMultiset[int]()
		case 1:
			p = multiset.NewLinkedHashMultiset[int]()
		default:
			p = multiset.NewTreeMultiset[int]()
		}
		for step := 0; step < 100; step++ {
			n := rng.Intn(25) - 3
			if step == 50 {
				n = math.MaxInt
			}
			var ok, panicked bool
			switch rng.Intn(6) {
			case 0, 1, 2:
				ok = g.Add(7, n)
				panicked = multiPanics(func() { p.Add(7, n) })
			case 3:
				ok = g.Remove(n)
				panicked = multiPanics(func() { p.Remove(7, n) })
			case 4:
				ok = g.SetCount(7, n)
				panicked = multiPanics(func() { p.SetCount(7, n) })
			default:
				g.size, g.count, g.total = 0, 0, 0
				p.Clear()
				ok, panicked = true, false
			}
			if ok == panicked {
				t.Fatalf("step %d n=%d: model ok=%v, production panic=%v", step, n, ok, panicked)
			}
			if p.Count(7) != g.count || p.Len() != g.total || p.DistinctLen() != g.size {
				t.Fatalf("step %d: production=(%d,%d,%d), model=(%d,%d,%d)", step,
					p.Count(7), p.Len(), p.DistinctLen(), g.count, g.total, g.size)
			}
		}
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bag_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/bag"
)

type gobraNode struct {
	data int
	next *gobraNode
}

type gobraBag struct {
	head   *gobraNode
	tail   *gobraNode
	length int
}

func newGobraBag() *gobraBag { return &gobraBag{} }

func (b *gobraBag) IsEmpty() bool { return b == nil || b.length == 0 }

func (b *gobraBag) Len() int {
	if b == nil {
		return 0
	}
	return b.length
}

func (b *gobraBag) Add(t int) {
	e := &gobraNode{data: t}
	if b.head == nil {
		b.head = e
		b.tail = e
	} else {
		b.tail.next = e
		b.tail = e
	}
	b.length++
}

func (b *gobraBag) Truncate() {
	if b == nil {
		return
	}
	b.head = nil
	b.tail = nil
	b.length = 0
}

func (b *gobraBag) Equal(other *gobraBag) bool {
	if b == other {
		return true
	}
	if b.Len() != other.Len() {
		return false
	}
	for p, op := b.head, other.head; p != nil; p, op = p.next, op.next {
		if p.data != op.data {
			return false
		}
	}
	return true
}

func (b *gobraBag) Clone() *gobraBag {
	if b == nil {
		return nil
	}
	out := newGobraBag()
	for p := b.head; p != nil; p = p.next {
		out.Add(p.data)
	}
	return out
}

func (b *gobraBag) Slice() []int {
	if b == nil {
		return nil
	}
	out := make([]int, 0, b.length)
	for p := b.head; p != nil; p = p.next {
		out = append(out, p.data)
	}
	return out
}

func TestBagGobraDifferentialAgainstPluto(t *testing.T) {
	var nilG *gobraBag
	var nilP *bag.Bag[int]
	if nilG.Len() != nilP.Len() || nilG.IsEmpty() != nilP.IsEmpty() || nilG.Clone() != nil || nilP.Clone() != nil {
		t.Fatal("nil bag behavior mismatch")
	}

	g := newGobraBag()
	var p bag.Bag[int]
	rng := rand.New(rand.NewSource(42))

	for step := 0; step < 300; step++ {
		switch r := rng.Intn(10); {
		case r < 7:
			v := rng.Intn(20) - 10
			g.Add(v)
			p.Add(v)
		case r < 9:
			gc := g.Clone()
			pc := p.Clone()
			if !g.Equal(gc) || !p.Equal(pc) || !slices.Equal(gc.Slice(), pc.Slice()) {
				t.Fatalf("step %d Clone/Equal mismatch", step)
			}
		default:
			g.Truncate()
			p.Truncate()
		}
		if g.Len() != p.Len() || g.IsEmpty() != p.IsEmpty() || !slices.Equal(g.Slice(), p.Slice()) {
			t.Fatalf("step %d state mismatch: g=%v p=%v", step, g.Slice(), p.Slice())
		}
	}
}

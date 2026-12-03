/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package sll_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/sll"
)

// gobraSll is the exact Go erasure of verification/gobra/sll/sll.gobra
// (identical struct fields and executable statements, without Gobra ghost
// annotations) used to differential-test the verified specialization against
// Pluto's generic sll.Sll[int].
type gobraNode struct {
	next *gobraNode
	data int
}

type gobraSll struct {
	head   *gobraNode
	tail   *gobraNode
	length int
}

func newGobraSll() *gobraSll { return &gobraSll{} }

func (ns *gobraSll) IsEmpty() bool { return ns == nil || ns.length == 0 }

func (ns *gobraSll) Len() int {
	if ns == nil {
		return 0
	}
	return ns.length
}

func (ns *gobraSll) Peek() (int, bool) {
	if ns == nil || ns.length == 0 {
		return 0, false
	}
	return ns.head.data, true
}

func (ns *gobraSll) InsertBeforeHead(t int) {
	x := &gobraNode{data: t}
	if ns.head == nil {
		ns.tail = x
		ns.head = x
	} else {
		x.next = ns.head
		ns.head = x
	}
	ns.length++
}

func (ns *gobraSll) InsertAfterTail(t int) {
	x := &gobraNode{data: t}
	if ns.tail == nil {
		ns.head = x
		ns.tail = x
	} else {
		ns.tail.next = x
		ns.tail = x
	}
	ns.length++
}

func (ns *gobraSll) Pop() (int, bool) {
	if ns == nil || ns.length == 0 {
		return 0, false
	}
	if ns.length == 1 {
		rv := ns.tail.data
		ns.head = nil
		ns.tail = nil
		ns.length = 0
		return rv, true
	}
	rv := ns.head.data
	ns.head = ns.head.next
	ns.length--
	return rv, true
}

func (ns *gobraSll) Truncate() {
	if ns == nil {
		return
	}
	ns.head = nil
	ns.tail = nil
	ns.length = 0
}

func (ns *gobraSll) Search(target int) (bool, int) {
	if ns == nil || ns.length == 0 {
		return false, -1
	}
	i := 0
	for p := ns.head; p != nil; p = p.next {
		if p.data == target {
			return true, i
		}
		i++
	}
	return false, -1
}

func (ns *gobraSll) Reverse() {
	if ns == nil || ns.head == nil || ns.length == 1 {
		return
	}
	origHead := ns.head
	cp := origHead.next
	origHead.next = nil
	prev := origHead
	for cp != nil {
		next := cp.next
		cp.next = prev
		prev = cp
		cp = next
	}
	ns.head = prev
	ns.tail = origHead
}

func (ns *gobraSll) Delete(target int) bool {
	if ns == nil || ns.length == 0 {
		return false
	}
	if ns.length == 1 {
		if ns.tail.data == target {
			ns.head = nil
			ns.tail = nil
			ns.length = 0
			return true
		}
		return false
	}
	if ns.head.data == target {
		ns.head = ns.head.next
		ns.length--
		return true
	}
	prev := ns.head
	for p := prev.next; p != ns.tail; p = p.next {
		if p.data == target {
			prev.next = p.next
			p.next = nil
			ns.length--
			return true
		}
		prev = p
	}
	if ns.tail.data == target {
		prev.next = nil
		ns.tail = prev
		ns.length--
		return true
	}
	return false
}

func (ns *gobraSll) Equal(other *gobraSll) bool {
	if ns == other {
		return true
	}
	if ns.Len() != other.Len() {
		return false
	}
	for a, b := ns.head, other.head; a != nil; a, b = a.next, b.next {
		if a.data != b.data {
			return false
		}
	}
	return true
}

func (ns *gobraSll) Clone() *gobraSll {
	if ns == nil {
		return nil
	}
	out := newGobraSll()
	for p := ns.head; p != nil; p = p.next {
		out.InsertAfterTail(p.data)
	}
	return out
}

func (ns *gobraSll) Slice() []int {
	if ns == nil {
		return nil
	}
	out := make([]int, 0, ns.length)
	for p := ns.head; p != nil; p = p.next {
		out = append(out, p.data)
	}
	return out
}

func TestSllGobraDifferentialAgainstPluto(t *testing.T) {
	// Nil-receiver checks.
	var nilG *gobraSll
	var nilP *sll.Sll[int]
	if nilG.Len() != nilP.Len() || nilG.IsEmpty() != nilP.IsEmpty() {
		t.Fatal("nil Len/IsEmpty mismatch")
	}
	if _, ok := nilG.Peek(); ok {
		t.Fatal("nil Peek should be false")
	}
	if _, err := nilP.Peek(); err == nil {
		t.Fatal("nil Pluto Peek should return error")
	}
	if nilG.Clone() != nil || nilP.Clone() != nil {
		t.Fatal("nil Clone should return nil")
	}

	g := newGobraSll()
	p := sll.NewSll[int]()
	rng := rand.New(rand.NewSource(42))

	assertSynced := func(step int, op string) {
		t.Helper()
		if g.Len() != p.Len() || g.IsEmpty() != p.IsEmpty() {
			t.Fatalf("step %d (%s): Len/IsEmpty mismatch g=(%d,%v) p=(%d,%v)",
				step, op, g.Len(), g.IsEmpty(), p.Len(), p.IsEmpty())
		}
		if !slices.Equal(g.Slice(), p.Slice()) {
			t.Fatalf("step %d (%s): Slice mismatch g=%v p=%v", step, op, g.Slice(), p.Slice())
		}
	}

	for step := 0; step < 400; step++ {
		switch r := rng.Intn(12); {
		case r < 2:
			v := rng.Intn(12) - 4
			g.InsertBeforeHead(v)
			p.InsertBeforeHead(v)
			assertSynced(step, "InsertBeforeHead")
		case r < 4:
			v := rng.Intn(12) - 4
			g.InsertAfterTail(v)
			p.InsertAfterTail(v)
			assertSynced(step, "InsertAfterTail")
		case r < 6:
			gv, gok := g.Pop()
			pv, perr := p.Pop()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d Pop mismatch: g=(%d,%v) p=(%d,%v)", step, gv, gok, pv, perr)
			}
			assertSynced(step, "Pop")
		case r == 6:
			gv, gok := g.Peek()
			pv, perr := p.Peek()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d Peek mismatch: g=(%d,%v) p=(%d,%v)", step, gv, gok, pv, perr)
			}
		case r < 9:
			v := rng.Intn(12) - 4
			gdel := g.Delete(v)
			pdel := p.Delete(v) == nil
			if gdel != pdel {
				t.Fatalf("step %d Delete(%d) mismatch: g=%v p=%v", step, v, gdel, pdel)
			}
			assertSynced(step, "Delete")
		case r == 9:
			v := rng.Intn(12) - 4
			gf, gpos := g.Search(v)
			pel, ppos := p.Search(v)
			if gf != (pel != nil) || gpos != ppos {
				t.Fatalf("step %d Search(%d) mismatch: g=(%v,%d) p=(%v,%d)", step, v, gf, gpos, pel != nil, ppos)
			}
		case r == 10:
			g.Reverse()
			p.Reverse()
			assertSynced(step, "Reverse")
		default:
			gc := g.Clone()
			pc := p.Clone()
			if !g.Equal(gc) || !p.Equal(pc) || !slices.Equal(gc.Slice(), pc.Slice()) {
				t.Fatalf("step %d Clone/Equal mismatch", step)
			}
			if step%40 == 0 {
				g.Truncate()
				p.Truncate()
				assertSynced(step, "Truncate")
			}
		}
	}
}

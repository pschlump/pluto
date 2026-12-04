/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dqueue_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/dqueue"
)

type gobraNode struct {
	data int
	prev *gobraNode
	next *gobraNode
}

type gobraDeque struct {
	head   *gobraNode
	tail   *gobraNode
	length int
}

func newGobraDeque() *gobraDeque { return &gobraDeque{} }

func (q *gobraDeque) IsEmpty() bool { return q == nil || q.length == 0 }

func (q *gobraDeque) Len() int {
	if q == nil {
		return 0
	}
	return q.length
}

func (q *gobraDeque) PushFront(t int) {
	q.head = &gobraNode{data: t, next: q.head}
	if q.tail == nil {
		q.tail = q.head
	} else {
		q.head.next.prev = q.head
	}
	q.length++
}

func (q *gobraDeque) PushBack(t int) {
	e := &gobraNode{data: t, prev: q.tail}
	if q.head == nil {
		q.head = e
	} else {
		q.tail.next = e
	}
	q.tail = e
	q.length++
}

func (q *gobraDeque) PopFront() (int, bool) {
	if q == nil || q.length == 0 {
		return 0, false
	}
	e := q.head
	q.head = e.next
	if q.head == nil {
		q.tail = nil
	} else {
		q.head.prev = nil
	}
	q.length--
	return e.data, true
}

func (q *gobraDeque) PopBack() (int, bool) {
	if q == nil || q.length == 0 {
		return 0, false
	}
	e := q.tail
	q.tail = e.prev
	if q.tail == nil {
		q.head = nil
	} else {
		q.tail.next = nil
	}
	q.length--
	return e.data, true
}

func (q *gobraDeque) PeekFront() (int, bool) {
	if q == nil || q.length == 0 {
		return 0, false
	}
	return q.head.data, true
}

func (q *gobraDeque) PeekBack() (int, bool) {
	if q == nil || q.length == 0 {
		return 0, false
	}
	return q.tail.data, true
}

func (q *gobraDeque) Truncate() {
	if q == nil {
		return
	}
	q.head = nil
	q.tail = nil
	q.length = 0
}

func (q *gobraDeque) Equal(other *gobraDeque) bool {
	if q == other {
		return true
	}
	if q.Len() != other.Len() {
		return false
	}
	for a, b := q.head, other.head; a != nil; a, b = a.next, b.next {
		if a.data != b.data {
			return false
		}
	}
	return true
}

func (q *gobraDeque) Clone() *gobraDeque {
	if q == nil {
		return nil
	}
	out := newGobraDeque()
	for p := q.head; p != nil; p = p.next {
		out.PushBack(p.data)
	}
	return out
}

func (q *gobraDeque) Slice() []int {
	if q == nil {
		return nil
	}
	out := make([]int, 0, q.length)
	for p := q.head; p != nil; p = p.next {
		out = append(out, p.data)
	}
	return out
}

func (q *gobraDeque) checkBidirectionalLinks(t *testing.T) {
	t.Helper()
	if q.length == 0 {
		if q.head != nil || q.tail != nil {
			t.Fatalf("empty deque has non-nil head/tail")
		}
		return
	}
	if q.head.prev != nil || q.tail.next != nil {
		t.Fatalf("endpoint prev/next broken")
	}
	count := 0
	var prev *gobraNode
	for p := q.head; p != nil; p = p.next {
		if p.prev != prev {
			t.Fatalf("broken prev pointer at index %d", count)
		}
		prev = p
		count++
	}
	if count != q.length || prev != q.tail {
		t.Fatalf("length/tail mismatch: count=%d len=%d", count, q.length)
	}
}

func TestDqueueGobraDifferentialAgainstPluto(t *testing.T) {
	var nilG *gobraDeque
	var nilP *dqueue.Deque[int]
	if nilG.Len() != nilP.Len() || nilG.IsEmpty() != nilP.IsEmpty() || nilG.Clone() != nil || nilP.Clone() != nil {
		t.Fatal("nil dqueue mismatch")
	}

	g := newGobraDeque()
	var p dqueue.Deque[int]
	rng := rand.New(rand.NewSource(42))

	for step := 0; step < 500; step++ {
		switch r := rng.Intn(12); {
		case r < 3:
			v := rng.Intn(30) - 15
			g.PushFront(v)
			p.PushFront(v)
		case r < 6:
			v := rng.Intn(30) - 15
			g.PushBack(v)
			p.PushBack(v)
		case r < 8:
			gv, gok := g.PopFront()
			pv, perr := p.PopFront()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d PopFront mismatch: g=(%d,%v) p=(%d,%v)", step, gv, gok, pv, perr)
			}
		case r < 10:
			gv, gok := g.PopBack()
			pv, perr := p.PopBack()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d PopBack mismatch: g=(%d,%v) p=(%d,%v)", step, gv, gok, pv, perr)
			}
		case r == 10:
			gf, gfok := g.PeekFront()
			pf, pferr := p.PeekFront()
			gb, gbok := g.PeekBack()
			pb, pberr := p.PeekBack()
			if gfok != (pferr == nil) || (gfok && gf != pf) || gbok != (pberr == nil) || (gbok && gb != pb) {
				t.Fatalf("step %d PeekFront/Back mismatch", step)
			}
		default:
			gc := g.Clone()
			pc := p.Clone()
			if !g.Equal(gc) || !p.Equal(pc) || !slices.Equal(gc.Slice(), pc.Slice()) {
				t.Fatalf("step %d Clone/Equal mismatch", step)
			}
			if step%50 == 0 {
				g.Truncate()
				p.Truncate()
			}
		}
		g.checkBidirectionalLinks(t)
		if g.Len() != p.Len() || g.IsEmpty() != p.IsEmpty() || !slices.Equal(g.Slice(), p.Slice()) {
			t.Fatalf("step %d state mismatch: g=%v p=%v", step, g.Slice(), p.Slice())
		}
	}
}

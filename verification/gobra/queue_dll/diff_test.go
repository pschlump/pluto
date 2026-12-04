/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package queue_dll_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/queue_dll"
)

type gobraNode struct {
	data int
	prev *gobraNode
	next *gobraNode
}

type gobraQueue struct {
	head   *gobraNode
	tail   *gobraNode
	length int
}

func newGobraQueue() *gobraQueue { return &gobraQueue{} }

func (q *gobraQueue) IsEmpty() bool { return q == nil || q.length == 0 }

func (q *gobraQueue) Len() int {
	if q == nil {
		return 0
	}
	return q.length
}

func (q *gobraQueue) Push(t int) {
	e := &gobraNode{data: t, prev: q.tail}
	if q.head == nil {
		q.head = e
	} else {
		q.tail.next = e
	}
	q.tail = e
	q.length++
}

func (q *gobraQueue) Peek() (int, bool) {
	if q == nil || q.length == 0 {
		return 0, false
	}
	return q.head.data, true
}

func (q *gobraQueue) Dequeue() (int, bool) {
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

func (q *gobraQueue) Truncate() {
	if q == nil {
		return
	}
	q.head = nil
	q.tail = nil
	q.length = 0
}

func (q *gobraQueue) Equal(other *gobraQueue) bool {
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

func (q *gobraQueue) Clone() *gobraQueue {
	if q == nil {
		return nil
	}
	out := newGobraQueue()
	for p := q.head; p != nil; p = p.next {
		out.Push(p.data)
	}
	return out
}

func (q *gobraQueue) Slice() []int {
	if q == nil {
		return nil
	}
	out := make([]int, 0, q.length)
	for p := q.head; p != nil; p = p.next {
		out = append(out, p.data)
	}
	return out
}

func (q *gobraQueue) checkBidirectionalLinks(t *testing.T) {
	t.Helper()
	if q.length == 0 {
		if q.head != nil || q.tail != nil {
			t.Fatalf("empty queue has non-nil head/tail")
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

func TestQueueDllGobraDifferentialAgainstPluto(t *testing.T) {
	var nilG *gobraQueue
	var nilP *queue_dll.Queue[int]
	if nilG.Len() != nilP.Len() || nilG.IsEmpty() != nilP.IsEmpty() || nilG.Clone() != nil || nilP.Clone() != nil {
		t.Fatal("nil queue_dll mismatch")
	}

	g := newGobraQueue()
	var p queue_dll.Queue[int]
	rng := rand.New(rand.NewSource(42))

	for step := 0; step < 400; step++ {
		switch r := rng.Intn(10); {
		case r < 4:
			v := rng.Intn(30) - 15
			g.Push(v)
			if step%2 == 0 {
				p.Push(v)
			} else {
				p.Enqueue(v)
			}
		case r < 7:
			gv, gok := g.Dequeue()
			pv, perr := p.Dequeue()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d Dequeue mismatch: g=(%d,%v) p=(%d,%v)", step, gv, gok, pv, perr)
			}
		case r == 7:
			_, gok := g.Dequeue()
			perr := p.Pop()
			if gok != (perr == nil) {
				t.Fatalf("step %d Pop mismatch: g=%v p=%v", step, gok, perr)
			}
		case r == 8:
			gv, gok := g.Peek()
			pv, perr := p.Peek()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d Peek mismatch: g=(%d,%v) p=(%d,%v)", step, gv, gok, pv, perr)
			}
		default:
			gc := g.Clone()
			pc := p.Clone()
			if !g.Equal(gc) || !p.Equal(pc) || !slices.Equal(gc.Slice(), pc.Slice()) {
				t.Fatalf("step %d Clone/Equal mismatch", step)
			}
			if step%40 == 0 {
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

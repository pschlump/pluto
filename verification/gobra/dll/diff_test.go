/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dll_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/dll"
)

type gobraNode struct {
	data int
	next *gobraNode
	prev *gobraNode
}

type gobraDll struct {
	head   *gobraNode
	tail   *gobraNode
	length int
}

func newGobraDll() *gobraDll { return &gobraDll{} }

func (ns *gobraDll) IsEmpty() bool { return ns == nil || ns.length == 0 }

func (ns *gobraDll) Len() int {
	if ns == nil {
		return 0
	}
	return ns.length
}

func (ns *gobraDll) InsertBeforeHead(t int) {
	x := &gobraNode{data: t, next: ns.head}
	if ns.head == nil {
		ns.head = x
		ns.tail = x
	} else {
		ns.head.prev = x
		ns.head = x
	}
	ns.length++
}

func (ns *gobraDll) AppendAtTail(t int) {
	x := &gobraNode{data: t, prev: ns.tail}
	if ns.tail == nil {
		ns.head = x
		ns.tail = x
	} else {
		ns.tail.next = x
		ns.tail = x
	}
	ns.length++
}

func (ns *gobraDll) Pop() (int, bool) {
	if ns == nil || ns.length == 0 {
		return 0, false
	}
	rm := ns.head
	ns.head = rm.next
	if ns.head != nil {
		ns.head.prev = nil
	} else {
		ns.tail = nil
	}
	rm.next, rm.prev = nil, nil
	ns.length--
	return rm.data, true
}

func (ns *gobraDll) PopTail() (int, bool) {
	if ns == nil || ns.length == 0 {
		return 0, false
	}
	rm := ns.tail
	ns.tail = rm.prev
	if ns.tail != nil {
		ns.tail.next = nil
	} else {
		ns.head = nil
	}
	rm.next, rm.prev = nil, nil
	ns.length--
	return rm.data, true
}

func (ns *gobraDll) Peek() (int, bool) {
	if ns == nil || ns.length == 0 {
		return 0, false
	}
	return ns.head.data, true
}

func (ns *gobraDll) PeekTail() (int, bool) {
	if ns == nil || ns.length == 0 {
		return 0, false
	}
	return ns.tail.data, true
}

func (ns *gobraDll) Truncate() {
	if ns == nil {
		return
	}
	ns.head, ns.tail, ns.length = nil, nil, 0
}

func (ns *gobraDll) Search(target int) (bool, int) {
	if ns == nil || ns.length == 0 {
		return false, -1
	}
	for i, p := 0, ns.head; p != nil; i, p = i+1, p.next {
		if p.data == target {
			return true, i
		}
	}
	return false, -1
}

func (ns *gobraDll) ReverseSearch(target int) (bool, int) {
	if ns == nil || ns.length == 0 {
		return false, -1
	}
	for i, p := ns.length-1, ns.tail; p != nil; i, p = i-1, p.prev {
		if p.data == target {
			return true, i
		}
	}
	return false, -1
}

func (ns *gobraDll) Index(sub int) (int, bool) {
	if ns == nil || sub < 0 || sub >= ns.length {
		return 0, false
	}
	if sub < ns.length/2 {
		p := ns.head
		for i := 0; i < sub; i++ {
			p = p.next
		}
		return p.data, true
	}
	p := ns.tail
	for i := ns.length - 1; i > sub; i-- {
		p = p.prev
	}
	return p.data, true
}

func (ns *gobraDll) IndexFromTail(sub int) (int, bool) {
	if ns == nil || sub < 0 || sub >= ns.length {
		return 0, false
	}
	return ns.Index(ns.length - 1 - sub)
}

func (ns *gobraDll) Delete(target int) bool {
	if ns == nil || ns.length == 0 {
		return false
	}
	for p := ns.head; p != nil; p = p.next {
		if p.data == target {
			if p.prev != nil {
				p.prev.next = p.next
			} else {
				ns.head = p.next
			}
			if p.next != nil {
				p.next.prev = p.prev
			} else {
				ns.tail = p.prev
			}
			p.prev, p.next = nil, nil
			ns.length--
			return true
		}
	}
	return false
}

func (ns *gobraDll) Trim(n int) bool {
	if ns == nil || ns.length == 0 {
		return false
	}
	if n <= 0 {
		ns.Truncate()
		return true
	}
	if ns.length <= n {
		return true
	}
	p := ns.head
	for i := 0; i < n-1; i++ {
		p = p.next
	}
	if p.next != nil {
		p.next.prev = nil
	}
	p.next = nil
	ns.tail = p
	ns.length = n
	return true
}

func (ns *gobraDll) TrimTail(n int) bool {
	if ns == nil || ns.length == 0 {
		return false
	}
	if n <= 0 {
		ns.Truncate()
		return true
	}
	if ns.length <= n {
		return true
	}
	p := ns.tail
	for i := 0; i < n-1; i++ {
		p = p.prev
	}
	if p.prev != nil {
		p.prev.next = nil
	}
	p.prev = nil
	ns.head = p
	ns.length = n
	return true
}

func (ns *gobraDll) Reverse() {
	if ns == nil || ns.length <= 1 {
		return
	}
	for cp := ns.head; cp != nil; {
		next := cp.next
		cp.next, cp.prev = cp.prev, cp.next
		cp = next
	}
	ns.head, ns.tail = ns.tail, ns.head
}

func (ns *gobraDll) Concat(yy *gobraDll) {
	if yy == nil || yy == ns {
		return
	}
	for p := yy.head; p != nil; p = p.next {
		ns.AppendAtTail(p.data)
	}
}

func (ns *gobraDll) Equal(other *gobraDll) bool {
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

func (ns *gobraDll) Clone() *gobraDll {
	if ns == nil {
		return nil
	}
	out := newGobraDll()
	out.Concat(ns)
	return out
}

func (ns *gobraDll) Slice() []int {
	if ns == nil {
		return nil
	}
	out := make([]int, 0, ns.length)
	for p := ns.head; p != nil; p = p.next {
		out = append(out, p.data)
	}
	return out
}

func (ns *gobraDll) checkLinks(t *testing.T) {
	t.Helper()
	if ns.length == 0 {
		if ns.head != nil || ns.tail != nil {
			t.Fatal("empty dll has non-nil head/tail")
		}
		return
	}
	if ns.head.prev != nil || ns.tail.next != nil {
		t.Fatal("endpoint prev/next invariant violated")
	}
	count := 0
	var prev *gobraNode
	for p := ns.head; p != nil; p = p.next {
		if p.prev != prev {
			t.Fatalf("broken prev pointer at index %d", count)
		}
		prev = p
		count++
	}
	if count != ns.length || prev != ns.tail {
		t.Fatalf("length/tail mismatch: count=%d len=%d", count, ns.length)
	}
}

func TestDllGobraDifferentialAgainstPluto(t *testing.T) {
	var nilG *gobraDll
	var nilP *dll.Dll[int]
	if nilG.Len() != nilP.Len() || nilG.IsEmpty() != nilP.IsEmpty() || nilG.Clone() != nil || nilP.Clone() != nil {
		t.Fatal("nil dll behavior mismatch")
	}

	g := newGobraDll()
	p := dll.NewDll[int]()
	rng := rand.New(rand.NewSource(42))

	for step := 0; step < 500; step++ {
		switch r := rng.Intn(16); {
		case r < 3:
			v := rng.Intn(15) - 5
			g.InsertBeforeHead(v)
			p.InsertBeforeHead(v)
		case r < 6:
			v := rng.Intn(15) - 5
			g.AppendAtTail(v)
			p.AppendAtTail(v)
		case r == 6:
			gv, gok := g.Pop()
			pv, perr := p.Pop()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d Pop mismatch", step)
			}
		case r == 7:
			gv, gok := g.PopTail()
			pv, perr := p.PopTail()
			if gok != (perr == nil) || (gok && gv != pv) {
				t.Fatalf("step %d PopTail mismatch", step)
			}
		case r == 8:
			v := rng.Intn(15) - 5
			if g.Delete(v) != (p.Delete(v) == nil) {
				t.Fatalf("step %d Delete(%d) mismatch", step, v)
			}
		case r == 9:
			v := rng.Intn(15) - 5
			gf, gp := g.Search(v)
			pel, pp := p.Search(v)
			if gf != (pel != nil) || gp != pp {
				t.Fatalf("step %d Search mismatch", step)
			}
			rf, rp := g.ReverseSearch(v)
			rpel, rpp := p.ReverseSearch(v)
			if rf != (rpel != nil) || rp != rpp {
				t.Fatalf("step %d ReverseSearch mismatch", step)
			}
		case r == 10:
			sub := rng.Intn(g.Len()+3) - 1
			gv, gok := g.Index(sub)
			pel, perr := p.Index(sub)
			if gok != (perr == nil) || (gok && gv != pel.GetData()) {
				t.Fatalf("step %d Index(%d) mismatch", step, sub)
			}
			gv2, gok2 := g.IndexFromTail(sub)
			pel2, perr2 := p.IndexFromTail(sub)
			if gok2 != (perr2 == nil) || (gok2 && gv2 != pel2.GetData()) {
				t.Fatalf("step %d IndexFromTail(%d) mismatch", step, sub)
			}
		case r == 11:
			g.Reverse()
			p.Reverse()
		case r == 12:
			n := rng.Intn(g.Len()+3) - 1
			if g.Trim(n) != (p.Trim(n) == nil) {
				t.Fatalf("step %d Trim(%d) mismatch", step, n)
			}
		case r == 13:
			n := rng.Intn(g.Len()+3) - 1
			if g.TrimTail(n) != (p.TrimTail(n) == nil) {
				t.Fatalf("step %d TrimTail(%d) mismatch", step, n)
			}
		case r == 14:
			gc := g.Clone()
			pc := p.Clone()
			if !g.Equal(gc) || !p.Equal(pc) || !slices.Equal(gc.Slice(), pc.Slice()) {
				t.Fatalf("step %d Clone/Equal mismatch", step)
			}
			// Also test Concat with a small fresh list.
			g2, p2 := newGobraDll(), dll.NewDll[int]()
			g2.AppendAtTail(99)
			p2.AppendAtTail(99)
			g.Concat(g2)
			p.Concat(p2)
		default:
			gv, gok := g.Peek()
			pv, perr := p.Peek()
			gtv, gtok := g.PeekTail()
			ptv, pterr := p.PeekTail()
			if gok != (perr == nil) || (gok && gv != pv) || gtok != (pterr == nil) || (gtok && gtv != ptv) {
				t.Fatalf("step %d Peek/PeekTail mismatch", step)
			}
			if step%50 == 0 {
				g.Truncate()
				p.Truncate()
			}
		}
		g.checkLinks(t)
		if g.Len() != p.Len() || g.IsEmpty() != p.IsEmpty() || !slices.Equal(g.Slice(), p.Slice()) {
			t.Fatalf("step %d state mismatch: g=%v p=%v", step, g.Slice(), p.Slice())
		}
	}
}

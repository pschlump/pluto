/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package binomial_queue_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/binomial_queue"
)

// gobraNode / newNode / link / minRoot are the exact Go erasure of
// verification/gobra/binomial_queue/binomial_queue.gobra (identical struct
// fields and executable statements, without the Gobra specifications).  They
// are the pieces whose POINTER OWNERSHIP Gobra proves.
//
// mergeForest, Insert, FindMin, DeleteMin, Merge, Truncate and order are
// verbatim copies of the glue in binomial_queue/binomial_queue.go and
// iter.go, with the two verified internals substituted for the package's
// unexported link / minRoot.  The glue itself is not Gobra-verified here
// (the Dafny model proves the algorithm); it exists so the verified
// specialization can be differential-tested against the real generic
// BinomialQueue[int] through the same observable behaviour.

type gobraNode struct {
	value    int
	children []*gobraNode
}

type gobraBQ struct {
	trees  []*gobraNode
	length int
}

func newGobraBQ() *gobraBQ { return &gobraBQ{} }

// Erasure of gobra newNode.
func newNode(v int) *gobraNode {
	return &gobraNode{value: v}
}

// Erasure of gobra link.
func link(x, y *gobraNode) *gobraNode {
	if x.value <= y.value {
		x.children = append(x.children, y)
		return x
	}
	y.children = append(y.children, x)
	return y
}

// Erasure of gobra minRoot.
func minRoot(ts []*gobraNode) int {
	mi := 0
	i := 1
	for i < len(ts) {
		if ts[i].value < ts[mi].value {
			mi = i
		}
		i++
	}
	return mi
}

// Glue: binomial_queue.go mergeForest (with the verified link).
func (q *gobraBQ) mergeForest(other []*gobraNode) {
	if len(other) == 0 {
		return
	}
	a, b := q.trees, other
	var out []*gobraNode
	var carry *gobraNode
	i, j := 0, 0
	for i < len(a) || j < len(b) || carry != nil {
		d := -1
		if i < len(a) && (d < 0 || len(a[i].children) < d) {
			d = len(a[i].children)
		}
		if j < len(b) && (d < 0 || len(b[j].children) < d) {
			d = len(b[j].children)
		}
		if carry != nil && (d < 0 || len(carry.children) < d) {
			d = len(carry.children)
		}
		var group []*gobraNode
		if i < len(a) && len(a[i].children) == d {
			group = append(group, a[i])
			i++
		}
		if j < len(b) && len(b[j].children) == d {
			group = append(group, b[j])
			j++
		}
		if carry != nil && len(carry.children) == d {
			group = append(group, carry)
			carry = nil
		}
		switch len(group) {
		case 1:
			out = append(out, group[0])
		case 2:
			carry = link(group[0], group[1])
		case 3:
			out = append(out, group[0])
			carry = link(group[1], group[2])
		}
	}
	q.trees = out
}

// Glue: binomial_queue.go Insert (with the verified newNode).
func (q *gobraBQ) Insert(value int) {
	q.mergeForest([]*gobraNode{newNode(value)})
	q.length++
}

func (q *gobraBQ) Len() int { return q.length }

// Glue: binomial_queue.go FindMin (with the verified minRoot).
func (q *gobraBQ) FindMin() (int, bool) {
	if q.length == 0 {
		return 0, false
	}
	return q.trees[minRoot(q.trees)].value, true
}

// Glue: binomial_queue.go DeleteMin.
func (q *gobraBQ) DeleteMin() (int, bool) {
	if q.length == 0 {
		return 0, false
	}
	mi := minRoot(q.trees)
	root := q.trees[mi]
	rv := root.value
	rest := make([]*gobraNode, 0, len(q.trees)-1)
	rest = append(rest, q.trees[:mi]...)
	rest = append(rest, q.trees[mi+1:]...)
	q.trees = rest
	q.mergeForest(root.children)
	root.children = nil
	q.length--
	if q.length == 0 {
		q.trees = nil
	}
	return rv, true
}

// Glue: binomial_queue.go Merge.
func (q *gobraBQ) Merge(other *gobraBQ) {
	if q == other || other.length == 0 {
		return
	}
	q.mergeForest(other.trees)
	q.length += other.length
	other.trees = nil
	other.length = 0
}

// Glue: binomial_queue.go Truncate.
func (q *gobraBQ) Truncate() {
	q.trees = nil
	q.length = 0
}

// order is iter.go All's pre-order (root, then children in degree order) —
// the internal forest order Slice() materializes.
func (q *gobraBQ) order() []int {
	out := make([]int, 0, q.length)
	var walk func(n *gobraNode)
	walk = func(n *gobraNode) {
		out = append(out, n.value)
		for _, c := range n.children {
			walk(c)
		}
	}
	for _, tr := range q.trees {
		walk(tr)
	}
	return out
}

// TestBinomialQueueGobraDifferentialAgainstPluto drives the Gobra-erasure
// (verified newNode / link / minRoot + copied glue) and the real generic
// binomial_queue through the same randomized Insert / Merge / DeleteMin /
// Truncate traces, comparing every observable — including Slice()'s internal
// forest order, which depends on exactly the tie-breaking and child order
// that the verified link() specifies.
func TestBinomialQueueGobraDifferentialAgainstPluto(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 400; trial++ {
		g := newGobraBQ()
		p := binomial_queue.NewBinomialQueue[int]()
		gw := newGobraBQ()
		pw := binomial_queue.NewBinomialQueue[int]()

		for step := 0; step < 48; step++ {
			switch rng.Intn(10) {
			case 0, 1, 2, 3, 4:
				v := rng.Intn(8) - 4
				g.Insert(v)
				p.Insert(v)
			case 5, 6:
				v := rng.Intn(8) - 4
				gw.Insert(v)
				pw.Insert(v)
			case 7:
				g.Merge(gw)
				p.Merge(pw)
			case 8:
				gv, gok := g.DeleteMin()
				pv, pok := p.DeleteMin()
				if gok != pok || (gok && gv != pv) {
					t.Fatalf("trial %d step %d: DeleteMin gobra=(%d,%v) pluto=(%d,%v)", trial, step, gv, gok, pv, pok)
				}
			case 9:
				if step == 30 {
					g.Truncate()
					p.Truncate()
				}
			}
			if g.Len() != p.Len() {
				t.Fatalf("trial %d step %d: Len gobra=%d pluto=%d", trial, step, g.Len(), p.Len())
			}
			gv, gok := g.FindMin()
			pv, pok := p.FindMin()
			if gok != pok || (gok && gv != pv) {
				t.Fatalf("trial %d step %d: FindMin gobra=(%d,%v) pluto=(%d,%v)", trial, step, gv, gok, pv, pok)
			}
			if !slices.Equal(g.order(), p.Slice()) {
				t.Fatalf("trial %d step %d: forest order gobra=%v pluto=%v", trial, step, g.order(), p.Slice())
			}
		}
		g.Merge(gw)
		p.Merge(pw)
		if g.Len() != p.Len() || !slices.Equal(g.order(), p.Slice()) {
			t.Fatalf("trial %d: after final Merge gobra=%v(%d) pluto=%v(%d)", trial, g.order(), g.Len(), p.Slice(), p.Len())
		}
		for p.Len() > 0 {
			gv, _ := g.DeleteMin()
			pv, _ := p.DeleteMin()
			if gv != pv {
				t.Fatalf("trial %d: drain gobra=%d pluto=%d", trial, gv, pv)
			}
		}
		if g.Len() != 0 {
			t.Fatalf("trial %d: gobra queue not empty after drain", trial)
		}
	}
}

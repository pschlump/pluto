/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package set_view_gobra_test

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/hash_set"
	"github.com/pschlump/pluto/set_view"
)

// Exact Go erasure of verification/gobra/set_view/set_view.gobra,
// differentially tested against pluto/set_view.MutableView over hash_set.

type setNode struct {
	val  int
	next *setNode
}

type intSet struct {
	head   *setNode
	length int
}

type mutableView struct {
	backing    *intSet
	lo, hi     int
	unfiltered bool
}

func nodeHas(head *setNode, x int) bool {
	if head == nil {
		return false
	}
	if head.val == x {
		return true
	}
	return nodeHas(head.next, x)
}

func nodeDelete(head *setNode, n int, x int) (*setNode, bool, int) {
	if head == nil {
		return nil, false, 0
	}
	if head.val == x {
		return head.next, true, n - 1
	}
	nextHead, ok, nextN := nodeDelete(head.next, n-1, x)
	head.next = nextHead
	return head, ok, nextN + 1
}

func nodeDeleteAccepted(head *setNode, n int, lo, hi int) (*setNode, int) {
	if head == nil {
		return nil, 0
	}
	restHead, restN := nodeDeleteAccepted(head.next, n-1, lo, hi)
	if lo <= head.val && head.val <= hi {
		return restHead, restN
	}
	head.next = restHead
	return head, restN + 1
}

func (s *intSet) Contains(x int) bool { return nodeHas(s.head, x) }
func (s *intSet) Insert(x int) bool {
	if nodeHas(s.head, x) {
		return false
	}
	s.head = &setNode{val: x, next: s.head}
	s.length++
	return true
}
func (s *intSet) Delete(x int) bool {
	newHead, ok, newN := nodeDelete(s.head, s.length, x)
	s.head = newHead
	s.length = newN
	return ok
}
func (s *intSet) Truncate() { s.head, s.length = nil, 0 }

func (v *mutableView) Contains(val int) bool {
	if !v.unfiltered && (val < v.lo || val > v.hi) {
		return false
	}
	return v.backing.Contains(val)
}

func (v *mutableView) Insert(val int) (bool, bool) {
	if !v.unfiltered && (val < v.lo || val > v.hi) {
		return false, true
	}
	return v.backing.Insert(val), false
}

func (v *mutableView) Delete(val int) bool {
	if !v.unfiltered && (val < v.lo || val > v.hi) {
		return false
	}
	return v.backing.Delete(val)
}

func (v *mutableView) Truncate() {
	if v.unfiltered {
		v.backing.Truncate()
		return
	}
	newHead, newN := nodeDeleteAccepted(v.backing.head, v.backing.length, v.lo, v.hi)
	v.backing.head = newHead
	v.backing.length = newN
}

func TestGobraSetViewDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(10002))
	for _, filtered := range []bool{false, true} {
		gSet := &intSet{}
		pSet := hash_set.NewHashSet[int]()
		var gView *mutableView
		var pView *set_view.MutableView[int]
		if filtered {
			gView = &mutableView{backing: gSet, lo: 0, hi: 10, unfiltered: false}
			pView = set_view.Filter[int](pSet, func(x int) bool { return 0 <= x && x <= 10 })
		} else {
			gView = &mutableView{backing: gSet, unfiltered: true}
			pView = set_view.Wrap[int](pSet)
		}

		for step := 0; step < 300; step++ {
			k := rng.Intn(25) - 5
			switch rng.Intn(6) {
			case 0: // direct backing insert (tests liveness!)
				ga := gSet.Insert(k)
				pa := pSet.Insert(k)
				if ga != pa {
					t.Fatalf("backing Insert(%d): gobra=%v pluto=%v", k, ga, pa)
				}
			case 1, 2: // view Insert
				ga, gErr := gView.Insert(k)
				pa, pErr := pView.Insert(k)
				if ga != pa || gErr != (pErr != nil) {
					t.Fatalf("view Insert(%d): gobra=(%v,%v) pluto=(%v,%v)", k, ga, gErr, pa, pErr)
				}
			case 3: // view Delete
				gd := gView.Delete(k)
				pd := pView.Delete(k)
				if gd != pd {
					t.Fatalf("view Delete(%d): gobra=%v pluto=%v", k, gd, pd)
				}
			case 4: // view Contains
				gc := gView.Contains(k)
				pc := pView.Contains(k)
				if gc != pc {
					t.Fatalf("view Contains(%d): gobra=%v pluto=%v", k, gc, pc)
				}
			case 5: // view Truncate
				if rng.Intn(5) == 0 {
					gView.Truncate()
					pView.Truncate()
				}
			}
			// Verify complete backing agreement across the test domain.
			for x := -6; x <= 20; x++ {
				if gSet.Contains(x) != pSet.Contains(x) {
					t.Fatalf("step %d backing Contains(%d): gobra=%v pluto=%v", step, x, gSet.Contains(x), pSet.Contains(x))
				}
				if gView.Contains(x) != pView.Contains(x) {
					t.Fatalf("step %d view Contains(%d): gobra=%v pluto=%v", step, x, gView.Contains(x), pView.Contains(x))
				}
			}
		}
	}
}

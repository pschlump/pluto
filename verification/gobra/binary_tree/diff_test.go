/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package binary_tree_gobra_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/binary_tree"
)

type gobraNode struct {
	data        int
	left, right *gobraNode
}

type gobraTree struct {
	root *gobraNode
	size int
}

func (t *gobraTree) Insert(item int) (added bool) {
	if t.root == nil {
		t.root = &gobraNode{data: item}
		t.size = 1
		return true
	}
	if t.size == 3 && item != t.root.data && item != t.root.left.data && item != t.root.right.data {
		return false
	}
	if (item < t.root.data && t.root.left != nil && item != t.root.left.data) ||
		(item > t.root.data && t.root.right != nil && item != t.root.right.data) {
		return false
	}
	if item == t.root.data {
		return false
	}
	if item < t.root.data {
		if t.root.left == nil {
			t.root.left = &gobraNode{data: item}
			t.size++
			return true
		}
		if t.root.left.data != item {
			t.root.left.data = item
		}
		return false
	}
	if t.root.right == nil {
		t.root.right = &gobraNode{data: item}
		t.size++
		return true
	}
	if t.root.right.data != item {
		t.root.right.data = item
	}
	return false
}

func (t *gobraTree) DeleteMin() int {
	if t.root.left != nil {
		minimum := t.root.left.data
		t.root.left = nil
		t.size--
		return minimum
	}
	minimum := t.root.data
	if t.root.right != nil {
		t.root = t.root.right
		t.size--
	} else {
		t.root = nil
		t.size = 0
	}
	return minimum
}

func (t *gobraTree) Slice() []int {
	if t.root == nil {
		return nil
	}
	out := make([]int, 0, t.size)
	if t.root.left != nil {
		out = append(out, t.root.left.data)
	}
	out = append(out, t.root.data)
	if t.root.right != nil {
		out = append(out, t.root.right.data)
	}
	return out
}

func TestGobraBinaryTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(14011))
	for trial := 0; trial < 150; trial++ {
		var g gobraTree
		p := binary_tree.NewBinaryTree[int]()
		for step := 0; step < 100; step++ {
			if g.size > 0 && (g.size == 3 || rng.Intn(4) == 0) {
				gm := g.DeleteMin()
				pm, found := p.FindMin()
				if !found || gm != pm || !p.DeleteAtHead() {
					t.Fatalf("DeleteMin: gobra=%d pluto=(%d,%v)", gm, pm, found)
				}
			} else {
				item := rng.Intn(8) - 3
				blocked := g.root != nil && ((item < g.root.data && g.root.left != nil && item != g.root.left.data) ||
					(item > g.root.data && g.root.right != nil && item != g.root.right.data))
				if blocked {
					continue
				}
				if g.size == 3 && item != g.root.data && item != g.root.left.data && item != g.root.right.data {
					continue
				}
				if g.Insert(item) != p.Insert(item) {
					t.Fatalf("trial %d step %d Insert(%d): gobra size=%d root=%v pluto len=%d", trial, step, item, g.size, g.root, p.Len())
				}
			}
			if p.Len() != g.size || !slices.Equal(p.Slice(), g.Slice()) {
				t.Fatalf("trial %d step %d: pluto=%v,%d gobra=%v,%d", trial, step, p.Slice(), p.Len(), g.Slice(), g.size)
			}
		}
	}
}

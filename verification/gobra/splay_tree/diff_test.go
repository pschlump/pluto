/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package splay_tree_gobra_test

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/pschlump/pluto/splay_tree"
)

type gobraSplayNode struct {
	data        int
	left, right *gobraSplayNode
}

type gobraSplayTree struct {
	root   *gobraSplayNode
	length int
}

func splayCompare(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func (tt *gobraSplayTree) splay(root *gobraSplayNode, find int) (*gobraSplayNode, int) {
	var header gobraSplayNode
	l, r := &header, &header
	for {
		c := splayCompare(find, root.data)
		if c < 0 {
			if root.left == nil {
				break
			}
			if splayCompare(find, root.left.data) < 0 {
				x := root.left
				root.left = x.right
				x.right = root
				root = x
				if root.left == nil {
					break
				}
			}
			r.left = root
			r = root
			root = root.left
		} else if c > 0 {
			if root.right == nil {
				break
			}
			if splayCompare(find, root.right.data) > 0 {
				x := root.right
				root.right = x.left
				x.left = root
				root = x
				if root.right == nil {
					break
				}
			}
			l.right = root
			l = root
			root = root.right
		} else {
			break
		}
	}
	c := splayCompare(find, root.data)
	l.right = root.left
	r.left = root.right
	root.left = header.right
	root.right = header.left
	return root, c
}

func (tt *gobraSplayTree) Insert(item int) bool {
	node := &gobraSplayNode{data: item}
	if tt.root == nil {
		tt.root = node
		tt.length = 1
		return true
	}
	root, c := tt.splay(tt.root, item)
	if c == 0 {
		root.data = item
		tt.root = root
		return false
	}
	if c < 0 {
		node.left = root.left
		node.right = root
		root.left = nil
	} else {
		node.right = root.right
		node.left = root
		root.right = nil
	}
	tt.root = node
	tt.length++
	return true
}

func (tt *gobraSplayTree) Search(find int) (int, bool) {
	if tt.root == nil {
		return 0, false
	}
	root, c := tt.splay(tt.root, find)
	tt.root = root
	if c != 0 {
		return 0, false
	}
	return root.data, true
}

func (tt *gobraSplayTree) Delete(find int) bool {
	if tt.root == nil {
		return false
	}
	root, c := tt.splay(tt.root, find)
	if c != 0 {
		tt.root = root
		return false
	}
	tt.length--
	if root.left == nil {
		tt.root = root.right
		return true
	}
	left, _ := tt.splay(root.left, find)
	left.right = root.right
	tt.root = left
	return true
}

func (tt *gobraSplayTree) DeleteAtHead() bool {
	if tt.root == nil {
		return false
	}
	cur := tt.root
	for cur.left != nil {
		cur = cur.left
	}
	root, _ := tt.splay(tt.root, cur.data)
	tt.root = root.right
	tt.length--
	return true
}

func (tt *gobraSplayTree) DeleteAtTail() bool {
	if tt.root == nil {
		return false
	}
	cur := tt.root
	for cur.right != nil {
		cur = cur.right
	}
	root, _ := tt.splay(tt.root, cur.data)
	tt.root = root.left
	tt.length--
	return true
}

func (tt *gobraSplayTree) Slice() []int {
	var out []int
	var walk func(*gobraSplayNode)
	walk = func(node *gobraSplayNode) {
		if node == nil {
			return
		}
		walk(node.left)
		out = append(out, node.data)
		walk(node.right)
	}
	walk(tt.root)
	return out
}

func (tt *gobraSplayTree) shape() []string {
	var out []string
	var walk func(*gobraSplayNode, int)
	walk = func(node *gobraSplayNode, depth int) {
		if node == nil {
			return
		}
		walk(node.left, depth+1)
		out = append(out, fmt.Sprintf("%d:%d", depth, node.data))
		walk(node.right, depth+1)
	}
	walk(tt.root, 0)
	return out
}

func productionShape(t *testing.T, tree *splay_tree.SplayTree[int]) []string {
	t.Helper()
	var b strings.Builder
	tree.Dump(&b)
	var out []string
	for _, line := range strings.Split(strings.Trim(b.String(), "\n"), "\n") {
		if line == "" {
			continue
		}
		depth := 0
		for depth < len(line) && line[depth] == ' ' {
			depth++
		}
		depth /= 4
		out = append(out, fmt.Sprintf("%d:%s", depth, strings.Fields(line)[0]))
	}
	return out
}

func TestGobraSplayTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(14012))
	for trial := 0; trial < 150; trial++ {
		var g gobraSplayTree
		p := splay_tree.NewSplayTree[int]()
		var history []string
		for step := 0; step < 100; step++ {
			key := rng.Intn(12) - 4
			op := rng.Intn(7)
			history = append(history, fmt.Sprintf("%d:%d", op, key))
			switch op {
			case 0, 1, 2:
				if g.Insert(key) != p.Insert(key) {
					t.Fatalf("Insert(%d) mismatch", key)
				}
			case 3:
				gv, gf := g.Search(key)
				pv, pf := p.Search(key)
				if gv != pv || gf != pf {
					t.Fatalf("Search(%d): gobra=(%d,%v) pluto=(%d,%v)", key, gv, gf, pv, pf)
				}
			case 4:
				if g.Delete(key) != p.Delete(key) {
					t.Fatalf("Delete(%d) mismatch", key)
				}
			case 5:
				if g.DeleteAtHead() != p.DeleteAtHead() {
					t.Fatal("DeleteAtHead mismatch")
				}
			default:
				if g.DeleteAtTail() != p.DeleteAtTail() {
					t.Fatal("DeleteAtTail mismatch")
				}
			}
			history = append(history, fmt.Sprintf("shape=%v", productionShape(t, p)))
			if p.Len() != g.length || !slices.Equal(p.Slice(), g.Slice()) ||
				!slices.Equal(productionShape(t, p), g.shape()) {
				t.Fatalf("trial %d step %d key %d: shape/inorder mismatch\nhistory=%v\npluto=%v\ngobra=%v", trial, step, key, history, productionShape(t, p), g.shape())
			}
		}
	}
}

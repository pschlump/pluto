/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/binary_tree"
	"github.com/pschlump/pluto/splay_tree"
)

func TestPhase14BSTAndSplayRegressions(t *testing.T) {
	t.Run("binary_tree_delete_shapes", func(t *testing.T) {
		rng := rand.New(rand.NewSource(14021))
		tree := binary_tree.NewBinaryTree[int]()
		for _, value := range []int{8, 3, 12, 1, 6, 10, 14, 4, 7, 11, 13, 5} {
			tree.Insert(value)
		}
		for step := 0; step < 12; step++ {
			key := rng.Intn(15)
			present := tree.Contains(key)
			oldLen := tree.Len()
			tree.Delete(key)
			if present && tree.Len() != oldLen-1 {
				t.Fatalf("Delete(%d) did not decrement length", key)
			}
			if present && tree.Contains(key) {
				t.Fatalf("Delete(%d) retained deleted key", key)
			}
			got := tree.Slice()
			if len(got) != tree.Len() {
				t.Fatalf("Delete(%d) left length %d with %d nodes", key, tree.Len(), len(got))
			}
			if !slices.IsSorted(got) {
				t.Fatalf("Delete(%d) broke order: %v", key, got)
			}
			for _, value := range got {
				if !tree.Contains(value) {
					t.Fatalf("Delete(%d) lost %d: %v", key, value, got)
				}
			}
		}
		tree.Insert(99)
		clone := tree.Clone()
		for _, value := range tree.Slice() {
			tree.Delete(value)
		}
		if tree.Len() != 0 || !clone.Contains(99) {
			t.Fatal("delete sequence did not empty original or lost clone")
		}
		var zero binary_tree.BinaryTree[int]
		if zero.Len() != 0 || zero.Contains(1) || zero.Delete(1) {
			t.Fatal("zero-value reads should be empty")
		}
		mustPanic(t, "zero binary_tree Insert", func() { zero.Insert(1) })
	})

	t.Run("splay_shape_and_extremes", func(t *testing.T) {
		tree := splay_tree.NewSplayTree[int]()
		for _, value := range []int{4, 2, 9, 1, 7, 3, 8, 5, 6} {
			tree.Insert(value)
		}
		before := tree.Slice()
		if value, found := tree.Search(7); !found || value != 7 {
			t.Fatalf("Search(7) = %d,%v", value, found)
		}
		if got := tree.Slice(); !slices.Equal(got, before) {
			t.Fatal("Search changed inorder sequence")
		}
		if min, _ := tree.FindMin(); min != 1 {
			t.Fatalf("FindMin = %d", min)
		}
		if max, _ := tree.FindMax(); max != 9 {
			t.Fatalf("FindMax = %d", max)
		}
		for _, value := range []int{1, 9} {
			if !tree.DeleteAtHead() && value == 1 {
				t.Fatal("DeleteAtHead failed")
			}
			if value == 9 && !tree.DeleteAtTail() {
				t.Fatal("DeleteAtTail failed")
			}
		}
		if got := tree.Slice(); !slices.IsSorted(got) {
			t.Fatalf("splay extremes broke order: %v", got)
		}
		clone := tree.Clone()
		tree.Truncate()
		if tree.Len() != 0 || clone.Len() == 0 {
			t.Fatal("splay Truncate or Clone failed")
		}
	})
}

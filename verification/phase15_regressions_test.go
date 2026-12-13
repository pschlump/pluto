/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"cmp"
	"slices"
	"testing"

	"github.com/pschlump/pluto/avl_tree"
	"github.com/pschlump/pluto/tree_set"
)

type phase15Record struct {
	key   int
	value string
}

func TestPhase15AVLAndTreeSetRegressions(t *testing.T) {
	t.Run("avl_upsert_remove_and_navigation", func(t *testing.T) {
		tree := avl_tree.NewAvlTreeFunc(func(a, b phase15Record) int { return cmp.Compare(a.key, b.key) })
		for _, key := range []int{8, 3, 12, 1, 6, 10, 14, 4, 7, 11, 13, 5, 9, 2} {
			if _, replaced := tree.Upsert(phase15Record{key: key, value: "old"}); replaced {
				t.Fatalf("first Upsert(%d) replaced a value", key)
			}
		}
		old, replaced := tree.Upsert(phase15Record{key: 6, value: "new"})
		if !replaced || old.value != "old" || tree.Len() != 14 {
			t.Fatalf("duplicate Upsert = %+v,%v len=%d", old, replaced, tree.Len())
		}
		if got, found := tree.Search(phase15Record{key: 6}); !found || got.value != "new" {
			t.Fatalf("replacement was not retained: %+v,%v", got, found)
		}
		for _, key := range []int{8, 1, 14, 6, 12, 3, 10, 5, 7, 2, 4, 9, 11, 13} {
			before := tree.Len()
			removed, found := tree.Remove(phase15Record{key: key})
			if !found || removed.key != key || tree.Len() != before-1 {
				t.Fatalf("Remove(%d) = %+v,%v len=%d", key, removed, found, tree.Len())
			}
			got := tree.Slice()
			if !slices.IsSortedFunc(got, func(a, b phase15Record) int { return cmp.Compare(a.key, b.key) }) {
				t.Fatalf("Remove(%d) broke order: %+v", key, got)
			}
			for i, value := range got {
				indexed, ok := tree.Index(i)
				if !ok || indexed.key != value.key {
					t.Fatalf("Index(%d) = %+v,%v, want %+v", i, indexed, ok, value)
				}
			}
		}
		if tree.Len() != 0 || tree.Depth() != 0 {
			t.Fatalf("final empty tree has len=%d depth=%d", tree.Len(), tree.Depth())
		}
	})

	t.Run("tree_set_algebra_and_closed_range", func(t *testing.T) {
		a := tree_set.FromSlice([]int{1, 2, 3, 4, 5})
		b := tree_set.FromSlice([]int{4, 5, 6})
		if got := slices.Collect(a.Range(2, 4)); !slices.Equal(got, []int{2, 3, 4}) {
			t.Fatalf("closed Range = %v", got)
		}
		union := tree_set.UnionOf(a, b)
		intersection := tree_set.IntersectionOf(a, b)
		difference := tree_set.DifferenceOf(a, b)
		symmetric := tree_set.SymmetricDifferenceOf(a, b)
		for name, test := range map[string]struct {
			got  []int
			want []int
		}{
			"union":        {union.Slice(), []int{1, 2, 3, 4, 5, 6}},
			"intersection": {intersection.Slice(), []int{4, 5}},
			"difference":   {difference.Slice(), []int{1, 2, 3}},
			"symmetric":    {symmetric.Slice(), []int{1, 2, 3, 6}},
		} {
			if !slices.Equal(test.got, test.want) {
				t.Errorf("%s = %v, want %v", name, test.got, test.want)
			}
		}
		a.Union(a, b)
		if !slices.Equal(a.Slice(), union.Slice()) || !a.IsSupersetOf(b) || !b.IsSubsetOf(a) || a.IsDisjointWith(b) {
			t.Fatalf("aliased Union or relations failed: a=%v b=%v", a.Slice(), b.Slice())
		}
	})
}

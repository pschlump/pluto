/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"reflect"
	"testing"

	"github.com/pschlump/pluto/interval_tree"
	"github.com/pschlump/pluto/rb_tree"
)

type p16Record struct {
	Key     int
	Payload string
}

func TestPhase16RBReplacementAndParentSuccessorTraces(t *testing.T) {
	tree := rb_tree.NewRbTreeFunc(func(a, b p16Record) int { return a.Key - b.Key })
	for _, key := range []int{40, 20, 60, 10, 30, 50, 70, 25, 35, 65, 80} {
		tree.Insert(p16Record{Key: key, Payload: "old"})
	}
	tree.Insert(p16Record{Key: 30, Payload: "new"})
	if tree.Len() != 11 {
		t.Fatalf("duplicate insert changed length to %d", tree.Len())
	}
	got, found := tree.Search(p16Record{Key: 30})
	if !found || got.Payload != "new" {
		t.Fatalf("duplicate insert returned %+v, %v", got, found)
	}
	for _, key := range []int{10, 40, 65, 20, 70, 80, 60, 25, 30, 35, 50} {
		if !tree.Delete(p16Record{Key: key}) {
			t.Fatalf("Delete(%d) failed", key)
		}
		var forward []int
		for item := range tree.All() {
			forward = append(forward, item.Key)
		}
		var backward []int
		for item := range tree.Backward() {
			backward = append(backward, item.Key)
		}
		for i, j := 0, len(backward)-1; i < j; i, j = i+1, j-1 {
			backward[i], backward[j] = backward[j], backward[i]
		}
		if !reflect.DeepEqual(forward, backward) {
			t.Fatalf("after Delete(%d): forward %v, reverse %v", key, forward, backward)
		}
	}
	if !tree.IsEmpty() {
		t.Fatalf("final tree is not empty: %v", tree.Slice())
	}
}

func TestPhase16RBHeadTailAndSearchMisses(t *testing.T) {
	tree := rb_tree.NewRbTree[int]()
	for _, key := range []int{8, 4, 12, 2, 6, 10, 14, 1, 3, 5, 7, 9, 11, 13, 15} {
		tree.Insert(key)
	}
	for step := 1; step <= 15; step++ {
		if tree.Contains(-step) {
			t.Fatalf("unexpected absent key %d", -step)
		}
		if step%2 == 1 {
			want, _ := tree.FindMin()
			if !tree.DeleteAtHead() || tree.Contains(want) {
				t.Fatalf("DeleteAtHead did not remove %d", want)
			}
		} else {
			want, _ := tree.FindMax()
			if !tree.DeleteAtTail() || tree.Contains(want) {
				t.Fatalf("DeleteAtTail did not remove %d", want)
			}
		}
	}
}

func TestPhase16IntervalClosedQueriesAndAugmentationRepair(t *testing.T) {
	tree := interval_tree.NewIntervalTree[int, string]()
	entries := []struct {
		lo, hi int
		value  string
	}{
		{16, 21, "a"}, {8, 9, "b"}, {25, 30, "c"}, {5, 8, "d"},
		{15, 23, "e"}, {17, 19, "f"}, {26, 26, "g"}, {0, 3, "h"}, {6, 10, "i"},
	}
	for _, entry := range entries {
		tree.Insert(interval_tree.Interval[int]{Lo: entry.lo, Hi: entry.hi}, entry.value)
	}
	tree.Insert(interval_tree.Interval[int]{Lo: 8, Hi: 9}, "replacement")
	if value, found := tree.Search(interval_tree.Interval[int]{Lo: 8, Hi: 9}); !found || value != "replacement" || tree.Len() != len(entries) {
		t.Fatalf("duplicate interval replacement = %q,%v len=%d", value, found, tree.Len())
	}
	query := interval_tree.Interval[int]{Lo: 9, Hi: 15}
	var got []string
	for _, value := range tree.Overlaps(query) {
		got = append(got, value)
	}
	want := []string{"i", "replacement", "e"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("closed Overlaps = %v, want %v", got, want)
	}
	for _, deleted := range []interval_tree.Interval[int]{{Lo: 15, Hi: 23}, {Lo: 16, Hi: 21}, {Lo: 17, Hi: 19}} {
		if !tree.Delete(deleted) {
			t.Fatalf("Delete(%v) failed", deleted)
		}
	}
	if _, _, found := tree.AnyOverlap(interval_tree.Interval[int]{Lo: 20, Hi: 22}); found {
		t.Fatal("stale maxHi or overlap result retained deleted intervals")
	}
	var stabbed []string
	for _, value := range tree.Stab(8) {
		stabbed = append(stabbed, value)
	}
	if !reflect.DeepEqual(stabbed, []string{"d", "i", "replacement"}) {
		t.Fatalf("Stab(8) = %v", stabbed)
	}
}

func TestPhase16IntervalRejectsInvertedInput(t *testing.T) {
	tree := interval_tree.NewIntervalTree[int, int]()
	defer func() {
		if recover() == nil {
			t.Fatal("Insert accepted an inverted interval")
		}
	}()
	tree.Insert(interval_tree.Interval[int]{Lo: 2, Hi: 1}, 0)
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"reflect"
	"testing"

	"github.com/pschlump/pluto/b_tree"
	"github.com/pschlump/pluto/skip_list"
)

type p17Record struct {
	Key     int
	Payload string
}

func p17Compare(a, b p17Record) int { return a.Key - b.Key }

func TestPhase17BTreeReplacementAndMultiwayDeletion(t *testing.T) {
	tree := b_tree.NewBTreeFunc(3, p17Compare)
	for _, key := range []int{40, 20, 60, 10, 30, 50, 70, 25, 35, 65, 80} {
		tree.Insert(p17Record{Key: key, Payload: "old"})
	}
	if tree.Insert(p17Record{Key: 30, Payload: "new"}) {
		t.Fatal("duplicate B-tree insert reported an addition")
	}
	got, found := tree.Search(p17Record{Key: 30})
	if !found || got.Payload != "new" || tree.Len() != 11 {
		t.Fatalf("replacement = %+v,%v len=%d", got, found, tree.Len())
	}

	for order := 3; order <= 8; order++ {
		numbers := b_tree.NewBTree[int](order)
		for value := 0; value < 120; value++ {
			numbers.Insert(value)
		}
		for step := 0; step < 120; step++ {
			value := (step*73 + 17) % 120
			if !numbers.Delete(value) {
				t.Fatalf("order %d: Delete(%d) failed", order, value)
			}
			var forward, backward []int
			for index, item := range numbers.All() {
				if index != len(forward) {
					t.Fatalf("order %d: forward index %d at position %d", order, index, len(forward))
				}
				forward = append(forward, item)
			}
			for index, item := range numbers.Backward() {
				if index != len(backward) {
					t.Fatalf("order %d: backward index %d at position %d", order, index, len(backward))
				}
				backward = append(backward, item)
			}
			for i, j := 0, len(backward)-1; i < j; i, j = i+1, j-1 {
				backward[i], backward[j] = backward[j], backward[i]
			}
			if !reflect.DeepEqual(forward, backward) || numbers.Len() != len(forward) {
				t.Fatalf("order %d after Delete(%d): len=%d forward=%v reverse=%v", order, value, numbers.Len(), forward, backward)
			}
		}
		if !numbers.IsEmpty() {
			t.Fatalf("order %d did not empty", order)
		}
	}
}

func TestPhase17SkipListPositionsAndClosedRanges(t *testing.T) {
	list := skip_list.NewSkipListFunc(p17Compare)
	for key := 10; key <= 100; key += 10 {
		list.Insert(p17Record{Key: key, Payload: "old"})
	}
	if list.Insert(p17Record{Key: 50, Payload: "new"}) {
		t.Fatal("duplicate skip-list insert reported an addition")
	}
	if got, found := list.Search(p17Record{Key: 50}); !found || got.Payload != "new" || list.Len() != 10 {
		t.Fatalf("replacement = %+v,%v len=%d", got, found, list.Len())
	}

	numbers := skip_list.NewSkipList[int]()
	for value := 10; value <= 100; value += 10 {
		numbers.Insert(value)
	}
	for index, want := range []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100} {
		if got, found := numbers.AtIndex(index); !found || got != want {
			t.Fatalf("AtIndex(%d) = %d,%v", index, got, found)
		}
		if got, found := numbers.Rank(want); !found || got != index {
			t.Fatalf("Rank(%d) = %d,%v", want, got, found)
		}
	}
	if _, found := numbers.AtIndex(-1); found {
		t.Fatal("negative AtIndex succeeded")
	}
	if got, found := numbers.Rank(55); found || got != 0 {
		t.Fatalf("absent Rank = %d,%v", got, found)
	}
	if got, _ := numbers.Floor(25); got != 20 {
		t.Fatalf("Floor(25) = %d", got)
	}
	if got, _ := numbers.Ceil(25); got != 30 {
		t.Fatalf("Ceil(25) = %d", got)
	}
	if got, _ := numbers.Lower(20); got != 10 {
		t.Fatalf("Lower(20) = %d", got)
	}
	if got, _ := numbers.Higher(20); got != 30 {
		t.Fatalf("Higher(20) = %d", got)
	}
	var indexes, values []int
	for index, value := range numbers.Range(20, 60) {
		indexes = append(indexes, index)
		values = append(values, value)
	}
	if !reflect.DeepEqual(indexes, []int{1, 2, 3, 4, 5}) || !reflect.DeepEqual(values, []int{20, 30, 40, 50, 60}) {
		t.Fatalf("closed Range indexes=%v values=%v", indexes, values)
	}
	var reverse []int
	for _, value := range numbers.RangeBackward(20, 60) {
		reverse = append(reverse, value)
	}
	if !reflect.DeepEqual(reverse, []int{60, 50, 40, 30, 20}) || numbers.CountRange(20, 60) != 5 {
		t.Fatalf("RangeBackward=%v CountRange=%d", reverse, numbers.CountRange(20, 60))
	}
}

func TestPhase17SkipListBulkDeletionAndLevelRepair(t *testing.T) {
	list := skip_list.NewSkipList[int]()
	for value := 0; value < 200; value++ {
		list.Insert(value)
	}
	if got := list.DeleteByRank(20, 119); got != 100 || list.Len() != 100 {
		t.Fatalf("DeleteByRank removed %d, len=%d", got, list.Len())
	}
	for value := 0; value < 200; value++ {
		if list.Contains(value) != (value < 20 || value >= 120) {
			t.Fatalf("membership after DeleteByRank is wrong at %d", value)
		}
	}
	if got := list.DeleteRange(5, 164); got != 60 || list.Len() != 40 {
		t.Fatalf("DeleteRange removed %d, len=%d", got, list.Len())
	}
	want := []int{0, 1, 2, 3, 4}
	for value := 165; value < 200; value++ {
		want = append(want, value)
	}
	if got := list.Slice(); !reflect.DeepEqual(got, want) {
		t.Fatalf("remaining values = %v, want %v", got, want)
	}
	for index, value := range want {
		if got, found := list.AtIndex(index); !found || got != value {
			t.Fatalf("post-deletion AtIndex(%d) = %d,%v", index, got, found)
		}
	}
	if list.DeleteRange(9, 8) != 0 || list.DeleteByRank(-1, 2) != 0 || list.DeleteByRank(100, 200) != 0 {
		t.Fatal("invalid bulk deletion changed the list")
	}
	if got := list.DeleteByRank(0, 1000); got != len(want) || !list.IsEmpty() {
		t.Fatalf("clamped DeleteByRank removed %d, len=%d", got, list.Len())
	}
}

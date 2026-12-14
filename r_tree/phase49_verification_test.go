package r_tree

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/g_lib"
)

func phase49Bounds(index int) g_lib.RectHV {
	x := float64(index % 20)
	y := float64(index / 20)
	return g_lib.RectHV{Xmin: x, Ymin: y, Xmax: x + 0.5, Ymax: y + 0.5}
}

func phase49Validate(t *testing.T, tree *Tree[int]) {
	t.Helper()
	leafDepth := -1
	if got := validate(tree.root, true, 0, &leafDepth); got != tree.Len() {
		t.Fatalf("validate=%d len=%d", got, tree.Len())
	}
}

func TestPhase49SplitAndCompleteDeletionPreserveModel(t *testing.T) {
	tree := New[int]()
	for index := 0; index < 180; index++ {
		if err := tree.Insert(phase49Bounds(index), index); err != nil {
			t.Fatal(err)
		}
	}
	phase49Validate(t, tree)
	for next := 0; next < 180; next++ {
		if !tree.Delete(phase49Bounds(next), next) {
			t.Fatalf("delete %d", next)
		}
		phase49Validate(t, tree)
	}
	if tree.root != nil || tree.Len() != 0 || len(slices.Collect(tree.All())) != 0 {
		t.Fatal("complete deletion did not empty tree")
	}
}

func TestPhase49QuadraticSplitPreservesEntries(t *testing.T) {
	current := &node[int]{leaf: true}
	for index := 0; index <= maxEntries; index++ {
		current.items = append(current.items, item[int]{bounds: phase49Bounds(index), value: index, order: uint64(index)})
	}
	right := splitNode(current)
	if len(current.items) < minEntries || len(right.items) < minEntries || len(current.items)+len(right.items) != maxEntries+1 {
		t.Fatalf("split sizes %d and %d", len(current.items), len(right.items))
	}
	var got []int
	for _, entry := range append(append([]item[int]{}, current.items...), right.items...) {
		got = append(got, entry.value)
	}
	slices.Sort(got)
	want := make([]int, maxEntries+1)
	for index := range want {
		want[index] = index
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("split entries=%v", got)
	}
}

func TestPhase49OrderedSnapshotsAndExactDelete(t *testing.T) {
	tree := New[int]()
	for index := 0; index < 40; index++ {
		if err := tree.Insert(phase49Bounds(index), index); err != nil {
			t.Fatal(err)
		}
	}
	before := slices.Collect(tree.All())
	query := g_lib.RectHV{Xmin: 0.5, Ymin: 0.5, Xmax: 2, Ymax: 2}
	var overlapping []int
	for _, value := range tree.Overlaps(query) {
		overlapping = append(overlapping, value)
	}
	if err := tree.Insert(g_lib.RectHV{Xmin: 100, Ymin: 100, Xmax: 101, Ymax: 101}, 100); err != nil {
		t.Fatal(err)
	}
	if after := slices.Collect(tree.All()); !reflect.DeepEqual(before, after[:len(before)]) {
		t.Fatal("All snapshot changed after mutation")
	}
	if tree.Delete(phase49Bounds(0), 1) {
		t.Fatal("delete ignored exact value")
	}
	if !tree.Delete(phase49Bounds(0), 0) {
		t.Fatal("exact delete failed")
	}
	if len(overlapping) == 0 {
		t.Fatal("touching overlap returned no entries")
	}
}

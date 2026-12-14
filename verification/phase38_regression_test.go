package verification

import (
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/avl_tree_ts"
)

func TestPhase38AVLConcurrentInsertAndOrderedSnapshot(t *testing.T) {
	tree := avl_tree_ts.NewAvlTree[int]()
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				tree.Insert(worker*100 + i)
			}
		}()
	}
	wg.Wait()
	got := slices.Collect(tree.All())
	if len(got) != 800 || !slices.IsSorted(got) {
		t.Fatalf("concurrent inserts did not produce 800 ordered values: length=%d sorted=%v", len(got), slices.IsSorted(got))
	}
	for i, v := range got {
		if i != v {
			t.Fatalf("ordered model mismatch at %d: got %d", i, v)
		}
	}
}

func TestPhase38AVLIteratorSnapshot(t *testing.T) {
	tree := avl_tree_ts.NewAvlTree[int]()
	for i := 0; i < 32; i++ {
		tree.Insert(i)
	}
	seq := tree.All()
	for i := 100; i < 132; i++ {
		tree.Insert(i)
	}
	got := slices.Collect(seq)
	if len(got) != 32 {
		t.Fatalf("snapshot changed after later inserts: %d values", len(got))
	}
	for i, v := range got {
		if i != v {
			t.Fatalf("snapshot[%d]=%d", i, v)
		}
	}
}

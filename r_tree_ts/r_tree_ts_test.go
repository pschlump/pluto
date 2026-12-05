package r_tree_ts_test

import (
	"sync"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/r_tree_ts"
)

func TestConcurrentUseAndCompound(t *testing.T) {
	tree := r_tree_ts.New[int]()
	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := 0; index < 100; index++ {
				value := worker*100 + index
				x := float64(value)
				if err := tree.Insert(g_lib.RectHV{Xmin: x, Ymin: x, Xmax: x + 1, Ymax: x + 1}, value); err != nil {
					t.Error(err)
					return
				}
				for range tree.Overlaps(g_lib.RectHV{Xmin: x, Ymin: x, Xmax: x, Ymax: x}) {
				}
			}
		}()
	}
	wait.Wait()
	if tree.Len() != 800 {
		t.Fatalf("len=%d", tree.Len())
	}
	tree.Lock()
	bounds := g_lib.RectHV{Xmin: 1, Ymin: 1, Xmax: 2, Ymax: 2}
	if !tree.NlDelete(bounds, 1) || tree.NlLen() != 799 {
		t.Fatal("Nl compound")
	}
	tree.Unlock()
	if tree.IsEmpty() {
		t.Fatal("unexpected empty")
	}
	tree.Clear()
	if !tree.IsEmpty() {
		t.Fatal("clear")
	}
}

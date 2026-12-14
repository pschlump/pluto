package verification

import (
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/cuckoo_filter_ts"
	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/hashing"
	"github.com/pschlump/pluto/r_tree_ts"
	"github.com/pschlump/pluto/roaring_ts"
)

func TestPhase51RoaringOppositeWayAlgebraAndSnapshots(t *testing.T) {
	left := roaring_ts.New(1, 2, 3)
	right := roaring_ts.New(3, 4)
	iterator := left.All()
	left.Add(5)
	if got := slices.Collect(iterator); !reflect.DeepEqual(got, []uint32{1, 2, 3}) {
		t.Fatalf("snapshot=%v", got)
	}
	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(2)
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				if got := left.Union(right).ToSlice(); !reflect.DeepEqual(got, []uint32{1, 2, 3, 4, 5}) {
					t.Errorf("left union=%v", got)
					return
				}
			}
		}()
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				if got := right.Union(left).ToSlice(); !reflect.DeepEqual(got, []uint32{1, 2, 3, 4, 5}) {
					t.Errorf("right union=%v", got)
					return
				}
			}
		}()
	}
	wait.Wait()
}

func TestPhase51FilterAndTreeCompounds(t *testing.T) {
	filter, err := cuckoo_filter_ts.New[string](1000, .001, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	filter.Lock()
	if !filter.NlInsert("compound") || !filter.NlContains("compound") || filter.NlCount() != 1 {
		t.Fatal("filter compound")
	}
	filter.Unlock()
	if !filter.Delete("compound") {
		t.Fatal("filter delete")
	}

	tree := r_tree_ts.New[int]()
	for value := 0; value < 32; value++ {
		x := float64(value)
		if err := tree.Insert(g_lib.RectHV{Xmin: x, Ymin: x, Xmax: x + 1, Ymax: x + 1}, value); err != nil {
			t.Fatal(err)
		}
	}
	all := tree.All()
	overlaps := tree.Overlaps(g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 4, Ymax: 4})
	for value := 32; value < 64; value++ {
		x := float64(value)
		if err := tree.Insert(g_lib.RectHV{Xmin: x, Ymin: x, Xmax: x + 1, Ymax: x + 1}, value); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(slices.Collect(all)); got != 32 {
		t.Fatalf("All snapshot length=%d", got)
	}
	count := 0
	for range overlaps {
		count++
	}
	if count != 5 {
		t.Fatalf("Overlaps snapshot count=%d", count)
	}
	tree.Lock()
	if tree.NlLen() != 64 {
		t.Fatalf("tree compound len=%d", tree.NlLen())
	}
	tree.Unlock()
}

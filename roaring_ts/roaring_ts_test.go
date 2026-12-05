package roaring_ts_test

import (
	"reflect"
	"sync"
	"testing"

	"github.com/pschlump/pluto/roaring"
	"github.com/pschlump/pluto/roaring_ts"
)

func TestTwinAPIAndSnapshots(t *testing.T) {
	var bitmap roaring_ts.Bitmap
	for _, value := range []uint32{3, 1, 2} {
		bitmap.Add(value)
	}
	iterator := bitmap.All()
	clone := bitmap.Clone()
	frozen := bitmap.Freeze()
	bitmap.Add(4)
	if got := bitmap.ToSlice(); !reflect.DeepEqual(got, []uint32{1, 2, 3, 4}) {
		t.Fatal(got)
	}
	var iterated []uint32
	for value := range iterator {
		iterated = append(iterated, value)
	}
	if !reflect.DeepEqual(iterated, []uint32{1, 2, 3}) || clone.Cardinality() != 3 || !frozen.Equal(roaring.New(1, 2, 3).Freeze()) {
		t.Fatal("snapshot semantics")
	}
	if bitmap.Rank(2) != 2 || bitmap.Len() != 4 || bitmap.IsEmpty() {
		t.Fatal("rank/len")
	}
	if value, found := bitmap.Select(3); !found || value != 4 {
		t.Fatal("select")
	}
	if minimum, _ := bitmap.Minimum(); minimum != 1 {
		t.Fatal("minimum")
	}
	if maximum, _ := bitmap.Maximum(); maximum != 4 {
		t.Fatal("maximum")
	}
	clone.Add(100)
	if bitmap.Contains(100) {
		t.Fatal("clone alias")
	}
	bitmap.Lock()
	bitmap.NlAdd(8)
	if !bitmap.NlContains(8) || bitmap.NlCardinality() != 5 {
		t.Fatal("Nl compound")
	}
	bitmap.NlRemove(8)
	bitmap.Unlock()
	if bitmap.Contains(8) {
		t.Fatal("NlRemove")
	}
}

func TestAlgebraAndSelfOperations(t *testing.T) {
	left := roaring_ts.New(1, 2, 3)
	right := roaring_ts.New(3, 4)
	for name, test := range map[string]struct {
		got  *roaring_ts.Bitmap
		want []uint32
	}{
		"intersection": {left.Intersection(right), []uint32{3}},
		"union":        {left.Union(right), []uint32{1, 2, 3, 4}},
		"difference":   {left.Difference(right), []uint32{1, 2}},
		"xor":          {left.Xor(right), []uint32{1, 2, 4}},
		"self":         {left.Union(left), []uint32{1, 2, 3}},
	} {
		if !reflect.DeepEqual(test.got.ToSlice(), test.want) {
			t.Fatalf("%s=%v want=%v", name, test.got.ToSlice(), test.want)
		}
	}
	if !left.Equal(left.Clone()) || left.Equal(right) {
		t.Fatal("equal")
	}
}

func TestConcurrentUse(t *testing.T) {
	var bitmap roaring_ts.Bitmap
	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for value := uint32(0); value < 2000; value++ {
				bitmap.Add(value)
				bitmap.Contains(value)
				if value%100 == 0 {
					_ = bitmap.All()
					_ = bitmap.Rank(value)
				}
			}
		}()
	}
	wait.Wait()
	if bitmap.Cardinality() != 2000 {
		t.Fatalf("cardinality=%d", bitmap.Cardinality())
	}
	for value := uint32(0); value < 2000; value++ {
		if !bitmap.Contains(value) {
			t.Fatalf("missing %d", value)
		}
	}
}

func TestNilReads(t *testing.T) {
	var bitmap *roaring_ts.Bitmap
	if !bitmap.IsEmpty() || bitmap.Contains(1) || bitmap.ToSlice() != nil || bitmap.Freeze() != nil {
		t.Fatal("nil reads")
	}
	if !bitmap.Union(nil).IsEmpty() {
		t.Fatal("nil algebra")
	}
}

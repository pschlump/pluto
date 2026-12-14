package count_min

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/hashing"
)

func TestPhase48CounterOverflowIsAtomic(t *testing.T) {
	sketch := &Sketch[string]{funnel: hashing.StringFunnel, width: 1, depth: 1, cells: []uint64{math.MaxUint64 - 1}}
	before := append([]uint64(nil), sketch.cells...)
	if err := sketch.Add("overflow", 2); !errors.Is(err, ErrOverflow) {
		t.Fatalf("got %v, want ErrOverflow", err)
	}
	if sketch.total != 0 || !reflect.DeepEqual(sketch.cells, before) {
		t.Fatal("overflow changed counters or total")
	}
}

func TestPhase48MergeOverflowIsAtomic(t *testing.T) {
	left := &Sketch[string]{funnel: hashing.StringFunnel, width: 1, depth: 1, cells: []uint64{math.MaxUint64}, total: math.MaxUint64 - 1}
	right := &Sketch[string]{funnel: hashing.StringFunnel, width: 1, depth: 1, cells: []uint64{1}, total: 0}
	if err := left.Merge(right); !errors.Is(err, ErrOverflow) {
		t.Fatalf("got %v, want ErrOverflow", err)
	}
	if left.cells[0] != math.MaxUint64 || left.total != math.MaxUint64-1 {
		t.Fatal("overflow changed merge destination")
	}
}

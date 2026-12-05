package count_min_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/pschlump/pluto/count_min"
	"github.com/pschlump/pluto/hashing"
)

func TestCountsAndMerge(t *testing.T) {
	left, err := count_min.New[string](.01, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	right, _ := count_min.New[string](.01, .01, hashing.StringFunnel)
	actual := make(map[string]uint64)
	for index := range 10000 {
		value := fmt.Sprintf("key-%d", index%100)
		count := uint64(index%7 + 1)
		if index%2 == 0 {
			if err := left.Add(value, count); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := right.Add(value, count); err != nil {
				t.Fatal(err)
			}
		}
		actual[value] += count
	}
	if err := left.Merge(right); err != nil {
		t.Fatal(err)
	}
	for value, count := range actual {
		estimate := left.Estimate(value)
		if estimate < count || estimate-count > uint64(.01*float64(left.Count())) {
			t.Fatalf("%s estimate=%d actual=%d total=%d", value, estimate, count, left.Count())
		}
	}
	before := left.Estimate("key-0")
	if err := left.Add("key-0", 0); err != nil || left.Estimate("key-0") != before {
		t.Fatal("zero add changed sketch")
	}
	if !left.Compatible(right) || left.Depth() < 1 || left.Width() < 3 {
		t.Fatal("shape")
	}
}

func TestErrorsAndAtomicOverflow(t *testing.T) {
	if _, err := count_min.New[string](0, .1, hashing.StringFunnel); !errors.Is(err, count_min.ErrInvalidShape) {
		t.Fatal("invalid epsilon")
	}
	if _, err := count_min.New[string](.1, .1, nil); !errors.Is(err, count_min.ErrInvalidShape) {
		t.Fatal("nil funnel")
	}
	var zero count_min.Sketch[string]
	if zero.Estimate("x") != 0 || zero.Count() != 0 || !errors.Is(zero.Increment("x"), count_min.ErrInvalidShape) {
		t.Fatal("zero sketch")
	}
	sketch, _ := count_min.New[string](.1, .1, hashing.StringFunnel)
	if err := sketch.Add("x", math.MaxUint64); err != nil {
		t.Fatal(err)
	}
	before := sketch.Estimate("x")
	if err := sketch.Increment("x"); !errors.Is(err, count_min.ErrOverflow) || sketch.Estimate("x") != before {
		t.Fatal("overflow mutated sketch")
	}
	other, _ := count_min.New[string](.2, .1, hashing.StringFunnel)
	if err := sketch.Merge(other); !errors.Is(err, count_min.ErrIncompatible) {
		t.Fatal("incompatible merge")
	}
	sketch.Clear()
	if sketch.Count() != 0 || sketch.Estimate("x") != 0 {
		t.Fatal("clear")
	}
}

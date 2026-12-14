package ddsketch

import (
	"errors"
	"math"
	"testing"
)

func TestPhase48BucketOverflowIsAtomic(t *testing.T) {
	sketch, err := New(.01)
	if err != nil {
		t.Fatal(err)
	}
	index := int(math.Ceil(math.Log(10) / sketch.logGamma))
	sketch.positive[index] = math.MaxUint64
	sketch.total = math.MaxUint64 - 1
	if err := sketch.Add(10); !errors.Is(err, ErrOverflow) {
		t.Fatalf("got %v, want ErrOverflow", err)
	}
	if sketch.positive[index] != math.MaxUint64 || sketch.total != math.MaxUint64-1 {
		t.Fatal("overflow changed bucket or total")
	}
}

func TestPhase48SignedNearestRankOrder(t *testing.T) {
	sketch, _ := New(.01)
	for _, value := range []float64{-100, -2, -1, 0, 0, 1, 2, 100} {
		if err := sketch.Add(value); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		quantile float64
		positive bool
		zero     bool
	}{{0, false, false}, {.5, false, true}, {.625, false, true}, {1, true, false}} {
		value, err := sketch.Quantile(test.quantile)
		if err != nil {
			t.Fatal(err)
		}
		if test.zero && value != 0 {
			t.Fatalf("q=%g got %g, want zero", test.quantile, value)
		}
		if test.positive && value <= 0 {
			t.Fatalf("q=%g got nonpositive %g", test.quantile, value)
		}
		if !test.positive && !test.zero && value >= 0 {
			t.Fatalf("q=%g got nonnegative %g", test.quantile, value)
		}
	}
}

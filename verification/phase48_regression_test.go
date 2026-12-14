package verification_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/pschlump/pluto/count_min"
	"github.com/pschlump/pluto/ddsketch"
	"github.com/pschlump/pluto/hashing"
)

func TestPhase48CountMinReferenceModel(t *testing.T) {
	left, _ := count_min.New[string](.01, .01, hashing.StringFunnel)
	right, _ := count_min.New[string](.01, .01, hashing.StringFunnel)
	exact := make(map[string]uint64)
	for index := 0; index < 5000; index++ {
		value := fmt.Sprintf("key-%d", index%97)
		count := uint64(index%5 + 1)
		target := left
		if index%2 == 1 {
			target = right
		}
		if err := target.Add(value, count); err != nil {
			t.Fatal(err)
		}
		exact[value] += count
	}
	if err := left.Merge(right); err != nil {
		t.Fatal(err)
	}
	var total uint64
	for value, count := range exact {
		total += count
		if estimate := left.Estimate(value); estimate < count {
			t.Fatalf("%s underestimated: %d < %d", value, estimate, count)
		}
	}
	if left.Count() != total {
		t.Fatalf("total=%d, want %d", left.Count(), total)
	}
}

func TestPhase48DDSketchMergedRelativeAccuracy(t *testing.T) {
	left, _ := ddsketch.New(.01)
	right, _ := ddsketch.New(.01)
	direct, _ := ddsketch.New(.01)
	for index := -500; index <= 500; index++ {
		value := float64(index) / 10
		target := left
		if index%2 == 1 {
			target = right
		}
		if err := target.Add(value); err != nil {
			t.Fatal(err)
		}
		if err := direct.Add(value); err != nil {
			t.Fatal(err)
		}
	}
	if err := left.Merge(right); err != nil {
		t.Fatal(err)
	}
	if left.Count() != direct.Count() {
		t.Fatal("merge count mismatch")
	}
	for _, q := range []float64{0, .01, .1, .25, .5, .75, .9, .99, 1} {
		got, err := left.Quantile(q)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := direct.Quantile(q)
		if math.Float64bits(got) != math.Float64bits(want) {
			t.Fatalf("q=%g merged=%g direct=%g", q, got, want)
		}
	}
}

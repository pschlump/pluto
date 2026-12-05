package ddsketch_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/pschlump/pluto/ddsketch"
	"github.com/pschlump/pluto/stats"
)

func TestRelativeAccuracyAgainstExact(t *testing.T) {
	const alpha = .01
	sketch, err := ddsketch.New(alpha)
	if err != nil {
		t.Fatal(err)
	}
	values := make([]float64, 10000)
	for index := range values {
		values[index] = math.Pow(10, -6+12*float64(index)/float64(len(values)-1))
		if err := sketch.Add(values[index]); err != nil {
			t.Fatal(err)
		}
	}
	for _, quantile := range []float64{0, .001, .01, .1, .5, .9, .99, .999, 1} {
		got, err := sketch.Quantile(quantile)
		if err != nil {
			t.Fatal(err)
		}
		exact := values[int(math.Floor(quantile*float64(len(values)-1)))]
		if math.Abs(got-exact)/math.Abs(exact) > alpha+1e-12 {
			t.Fatalf("q=%g got=%g exact=%g relative=%g", quantile, got, exact, math.Abs(got-exact)/math.Abs(exact))
		}
		interpolated, err := stats.Quantile(values, 1000, int(quantile*1000))
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(got-interpolated)/math.Abs(interpolated) > 2*alpha+1e-12 {
			t.Fatalf("Type-7 q=%g got=%g exact=%g", quantile, got, interpolated)
		}
	}
	if sketch.Count() != uint64(len(values)) || sketch.BucketCount() == 0 || sketch.BucketCount() >= len(values) {
		t.Fatalf("count=%d buckets=%d", sketch.Count(), sketch.BucketCount())
	}
}

func TestSignedZeroAndMergeTrees(t *testing.T) {
	left, _ := ddsketch.New(.02)
	right, _ := ddsketch.New(.02)
	direct, _ := ddsketch.New(.02)
	var values []float64
	for index := -1000; index <= 1000; index++ {
		value := float64(index) * float64(index) * float64(index)
		values = append(values, value)
		for _, sketch := range []*ddsketch.Sketch{left, direct} {
			if err := sketch.Add(value); err != nil {
				t.Fatal(err)
			}
		}
	}
	for index := 2000; index < 3000; index++ {
		value := float64(index)
		values = append(values, value)
		if err := right.Add(value); err != nil {
			t.Fatal(err)
		}
		if err := direct.Add(value); err != nil {
			t.Fatal(err)
		}
	}
	if err := left.Merge(right); err != nil {
		t.Fatal(err)
	}
	for _, q := range []float64{0, .01, .25, .5, .75, .99, 1} {
		got, _ := left.Quantile(q)
		want, _ := direct.Quantile(q)
		if math.Float64bits(got) != math.Float64bits(want) {
			t.Fatalf("merge q=%g got=%g want=%g", q, got, want)
		}
	}
	slices.Sort(values)
	for _, q := range []float64{.01, .1, .5, .9, .99} {
		got, _ := left.Quantile(q)
		exact := values[int(math.Floor(q*float64(len(values)-1)))]
		if exact != 0 && math.Abs(got-exact)/math.Abs(exact) > .02+1e-12 {
			t.Fatalf("signed q=%g got=%g exact=%g", q, got, exact)
		}
	}
}

func TestValidation(t *testing.T) {
	if _, err := ddsketch.New(0); !errors.Is(err, ddsketch.ErrInvalidAccuracy) {
		t.Fatal("invalid accuracy")
	}
	sketch, _ := ddsketch.New(.01)
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if err := sketch.Add(value); !errors.Is(err, ddsketch.ErrInvalidValue) {
			t.Fatal("invalid value")
		}
	}
	if _, err := sketch.Quantile(.5); !errors.Is(err, ddsketch.ErrEmpty) {
		t.Fatal("empty")
	}
	if _, err := sketch.Quantile(2); !errors.Is(err, ddsketch.ErrInvalidQuantile) {
		t.Fatal("invalid quantile")
	}
	other, _ := ddsketch.New(.02)
	if err := sketch.Merge(other); !errors.Is(err, ddsketch.ErrIncompatible) {
		t.Fatal("incompatible merge")
	}
	if err := sketch.Add(0); err != nil {
		t.Fatal(err)
	}
	if value, err := sketch.Min(); err != nil || value != 0 {
		t.Fatal("zero")
	}
}

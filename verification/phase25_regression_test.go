package verification_test

import (
	"errors"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/stats"
)

func phase25Close(got, want float64) bool {
	return got == want || (math.IsNaN(got) && math.IsNaN(want)) || math.Abs(got-want) <= 1e-9*math.Max(1, math.Max(math.Abs(got), math.Abs(want)))
}

func TestPhase25WelfordMergeMatchesDirect(t *testing.T) {
	rng := rand.New(rand.NewSource(2502))
	for trial := 0; trial < 100; trial++ {
		n := 1 + rng.Intn(80)
		values := make([]float64, n)
		for i := range values {
			values[i] = float64(rng.Intn(2001)-1000) / 8
		}
		var direct stats.Accumulator
		direct.AddAll(values...)
		for split := 0; split <= n; split++ {
			var left, right stats.Accumulator
			left.AddAll(values[:split]...)
			right.AddAll(values[split:]...)
			left.Merge(right.Snapshot())
			got, want := left.Snapshot(), direct.Snapshot()
			if got.Count() != uint64(n) || !phase25Close(got.Mean(), want.Mean()) ||
				!phase25Close(got.PopulationVariance(), want.PopulationVariance()) ||
				!phase25Close(got.SampleVariance(), want.SampleVariance()) ||
				got.Min() != want.Min() || got.Max() != want.Max() {
				t.Fatalf("trial %d split %d: merged count=%d mean=%v variance=%v; direct count=%d mean=%v variance=%v",
					trial, split, got.Count(), got.Mean(), got.PopulationVariance(), want.Count(), want.Mean(), want.PopulationVariance())
			}
		}
	}
}

func TestPhase25ExtremaBitParity(t *testing.T) {
	nan := math.Float64frombits(0x7ff8000000000042)
	values := []float64{math.Inf(-1), -1, math.Copysign(0, -1), 0, 1, math.Inf(1), nan}
	for _, x := range values {
		for _, y := range values {
			var xy, yx stats.Accumulator
			xy.AddAll(x, y)
			yx.AddAll(y, x)
			xyStats, yxStats := xy.Snapshot(), yx.Snapshot()
			for name, got := range map[string]float64{"xy min": xyStats.Min(), "yx min": yxStats.Min(), "xy max": xyStats.Max(), "yx max": yxStats.Max()} {
				var want float64
				switch name[len(name)-3:] {
				case "min":
					want = math.Min(x, y)
				default:
					want = math.Max(x, y)
				}
				if math.Float64bits(got) != math.Float64bits(want) {
					t.Fatalf("%s(%v,%v): got bits %x want %x", name, x, y, math.Float64bits(got), math.Float64bits(want))
				}
			}
		}
	}
}

func TestPhase25NaNPrescanAndErrors(t *testing.T) {
	values := []float64{3, math.NaN(), -2, 7}
	original := slices.Clone(values)
	got, err := stats.QuantilesInPlace(values, 4, 4, 0, 2, 2)
	if err != nil || len(got) != 4 {
		t.Fatalf("NaN quantiles: %v, %v", got, err)
	}
	for _, value := range got {
		if !math.IsNaN(value) {
			t.Fatalf("NaN input produced %v", got)
		}
	}
	if !slices.EqualFunc(values, original, func(a, b float64) bool { return math.Float64bits(a) == math.Float64bits(b) }) {
		t.Fatalf("NaN pre-scan reordered input: %v", values)
	}
	if _, err := stats.Quantiles(nil, 1, 0); !errors.Is(err, stats.ErrEmptyDataset) {
		t.Fatalf("empty error: %v", err)
	}
	if _, err := stats.Quantiles([]float64{1}, 0, 0); !errors.Is(err, stats.ErrScale) {
		t.Fatalf("scale error: %v", err)
	}
	if _, err := stats.Quantiles([]float64{1}, 1); !errors.Is(err, stats.ErrEmptyIndexes) {
		t.Fatalf("indexes error: %v", err)
	}
	if _, err := stats.Quantiles([]float64{1}, 2, 3); !errors.Is(err, stats.ErrIndex) {
		t.Fatalf("index error: %v", err)
	}
}

func TestPhase25SelectionAdversarialShapes(t *testing.T) {
	for n := 17; n <= 257; n += 40 {
		shapes := [][]float64{make([]float64, n), make([]float64, n), make([]float64, n), make([]float64, n)}
		for i := 0; i < n; i++ {
			shapes[0][i] = float64(i)
			shapes[1][i] = float64(n - i)
			shapes[2][i] = float64(min(i, n-1-i))
			shapes[3][i] = float64((i * 7) % 3)
		}
		for shape, values := range shapes {
			sorted := slices.Clone(values)
			slices.Sort(sorted)
			indexes := []int{0, n / 3, n / 2, n / 2, n - 1}
			got, err := stats.Quantiles(values, n-1, indexes...)
			if err != nil {
				t.Fatal(err)
			}
			for i, index := range indexes {
				if got[i] != sorted[index] {
					t.Fatalf("n=%d shape=%d index=%d: got %v want %v", n, shape, index, got[i], sorted[index])
				}
			}
		}
	}
}

func TestPhase25InfinityInterpolation(t *testing.T) {
	got, err := stats.Quantiles([]float64{math.Inf(-1), 0, math.Inf(1)}, 2, 0, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsInf(got[0], -1) || !math.IsInf(got[2], 1) || got[1] != 0 {
		t.Fatalf("unexpected infinity endpoints/median: %v", got)
	}
	got, err = stats.Quantiles([]float64{math.Inf(-1), math.Inf(1)}, 1, 0, 1)
	if err != nil || !math.IsInf(got[0], -1) || !math.IsInf(got[1], 1) {
		t.Fatalf("infinite exact ranks: %v, %v", got, err)
	}
	got, err = stats.Quantiles([]float64{math.Inf(-1), math.Inf(1)}, 2, 1)
	if err != nil || !math.IsNaN(got[0]) {
		t.Fatalf("opposite-infinity interpolation: %v, %v", got, err)
	}
}

func TestPhase25PairedMergeAndTransformations(t *testing.T) {
	var direct stats.PairedAccumulator
	var left, right stats.PairedAccumulator
	for i := 0; i < 50; i++ {
		x, y := float64(i-20), float64(3*(i-20)+2)
		direct.Add(x, y)
		if i < 17 {
			left.Add(x, y)
		} else {
			right.Add(x, y)
		}
	}
	left.Merge(right.Snapshot())
	merged := left.Snapshot()
	directStats := direct.Snapshot()
	if merged.Count() != directStats.Count() || !phase25Close(merged.X.Mean(), directStats.X.Mean()) ||
		!phase25Close(merged.Y.Mean(), directStats.Y.Mean()) || !phase25Close(merged.PearsonCorrelation(), 1) {
		t.Fatalf("paired merge mismatch: merged=%v direct=%v correlation=%v", merged, direct, merged.PearsonCorrelation())
	}
	fit := merged.LeastSquaresFit()
	slope, ok := fit.Slope()
	if !ok || !phase25Close(slope, 3) {
		directSlope, _ := directStats.LeastSquaresFit().Slope()
		t.Fatalf("fit slope=%v, %v; direct slope=%v; merged correlation=%v direct correlation=%v; X variance merged=%v direct=%v; Y variance merged=%v direct=%v", slope, ok, directSlope, merged.PearsonCorrelation(), directStats.PearsonCorrelation(), merged.X.PopulationVariance(), directStats.X.PopulationVariance(), merged.Y.PopulationVariance(), directStats.Y.PopulationVariance())
	}
	for _, x := range []float64{-10, 0, 12} {
		y, ok := fit.Transform(x)
		if !ok || !phase25Close(y, 3*x+2) {
			t.Fatalf("Transform(%v)=%v, %v", x, y, ok)
		}
		inverse := fit.Inverse()
		roundTrip, ok := inverse.Transform(y)
		if !ok || !phase25Close(roundTrip, x) {
			t.Fatalf("inverse round trip %v: %v, %v", x, roundTrip, ok)
		}
	}
	if !stats.Horizontal(4).Inverse().IsVertical() || !stats.Vertical(4).Inverse().IsHorizontal() {
		t.Fatal("horizontal/vertical inverse mismatch")
	}
}

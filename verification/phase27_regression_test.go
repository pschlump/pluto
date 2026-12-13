package verification_test

import (
	"math"
	"math/rand"
	"testing"

	g_lib "github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/stats"
)

func TestPhase27DegenerateCCW(t *testing.T) {
	rng := rand.New(rand.NewSource(2701))
	points := []g_lib.Point2D{{0, 0}, {0.1, 0.2}, {math.Nextafter(1, 2), math.Pi}, {1e200, -1e-200}}
	for len(points) < 100 {
		points = append(points, g_lib.Point2D{X: math.Float64frombits(rng.Uint64()), Y: math.Float64frombits(rng.Uint64())})
	}
	for i, a := range points {
		for j, b := range points {
			if math.IsNaN(a.X) || math.IsNaN(a.Y) || math.IsNaN(b.X) || math.IsNaN(b.Y) ||
				math.IsInf(a.X, 0) || math.IsInf(a.Y, 0) || math.IsInf(b.X, 0) || math.IsInf(b.Y, 0) {
				continue
			}
			if got := g_lib.Area2(a, b, b); got != 0 && !math.IsNaN(got) {
				t.Fatalf("finite degenerate Area2(%d,%d) = %v, bits=%x", i, j, got, math.Float64bits(got))
			}
			if got := g_lib.CCW(a, b, b); got != 0 {
				t.Fatalf("finite degenerate CCW(%d,%d) = %d", i, j, got)
			}
		}
	}
}

func TestPhase27SpecialValueGeometry(t *testing.T) {
	nan := math.NaN()
	values := []float64{nan, math.Inf(-1), math.Inf(1)}
	for _, special := range values {
		points := [][3]g_lib.Point2D{
			{{X: special, Y: 0}, {X: 1, Y: 1}, {X: 2, Y: 0}},
			{{X: 0, Y: 0}, {X: special, Y: 1}, {X: 2, Y: 0}},
			{{X: 0, Y: 0}, {X: 1, Y: 1}, {X: 2, Y: special}},
		}
		for _, triple := range points {
			got := g_lib.CCW(triple[0], triple[1], triple[2])
			if got < -1 || got > 1 {
				t.Fatalf("CCW with %v returned %d", special, got)
			}
			if math.IsNaN(special) && got != 0 {
				t.Fatalf("NaN CCW returned %d", got)
			}
		}
	}
	plane := g_lib.RectHV{Xmin: math.Inf(-1), Ymin: math.Inf(-1), Xmax: math.Inf(1), Ymax: math.Inf(1)}
	if !plane.Contains(g_lib.Point2D{X: math.MaxFloat64, Y: -math.MaxFloat64}) ||
		!plane.Intersects(g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 1, Ymax: 1}) {
		t.Fatal("infinite bounds do not form the whole plane")
	}
	for _, r := range []g_lib.RectHV{{Xmin: nan, Ymin: 0, Xmax: 1, Ymax: 1}, {Xmin: 0, Ymin: 0, Xmax: 1, Ymax: nan}} {
		if r.Contains(g_lib.Point2D{X: 0.5, Y: 0.5}) || r.Intersects(plane) {
			t.Fatalf("NaN rectangle ordered by predicate: %+v", r)
		}
	}
}

func TestPhase27NonFiniteStatistics(t *testing.T) {
	cases := []struct {
		values  []float64
		meanNaN bool
		meanInf int
		varNaN  bool
	}{
		{[]float64{math.Inf(1)}, false, 1, true},
		{[]float64{math.Inf(-1)}, false, -1, true},
		{[]float64{math.Inf(1), 2}, false, 1, true},
		{[]float64{math.Inf(-1), 2}, false, -1, true},
		{[]float64{math.Inf(1), math.Inf(1)}, false, 1, true},
		{[]float64{math.Inf(-1), math.Inf(-1)}, false, -1, true},
		{[]float64{math.Inf(1), math.Inf(-1)}, true, 0, true},
		{[]float64{1, math.NaN()}, true, 0, true},
	}
	for _, test := range cases {
		var direct, left, right stats.Accumulator
		direct.AddAll(test.values...)
		left.Add(test.values[0])
		right.AddAll(test.values[1:]...)
		left.Merge(right.Snapshot())
		for _, got := range []stats.Stats{direct.Snapshot(), left.Snapshot()} {
			if math.IsNaN(got.Mean()) != test.meanNaN || (test.meanInf != 0 && !math.IsInf(got.Mean(), test.meanInf)) ||
				math.IsNaN(got.PopulationVariance()) != test.varNaN {
				t.Fatalf("non-finite statistics for %v: mean=%v variance=%v", test.values, got.Mean(), got.PopulationVariance())
			}
		}
	}
}

func TestPhase27SignedZeroAndSpecialExtrema(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	values := []float64{negativeZero, 0, math.Inf(-1), math.Inf(1), math.NaN()}
	for _, x := range values {
		for _, y := range values {
			var accumulator stats.Accumulator
			accumulator.AddAll(x, y)
			got := accumulator.Snapshot()
			if math.Float64bits(got.Min()) != math.Float64bits(math.Min(x, y)) ||
				math.Float64bits(got.Max()) != math.Float64bits(math.Max(x, y)) {
				t.Fatalf("extrema(%v,%v): min=%x/%x max=%x/%x", x, y,
					math.Float64bits(got.Min()), math.Float64bits(math.Min(x, y)),
					math.Float64bits(got.Max()), math.Float64bits(math.Max(x, y)))
			}
		}
	}
}

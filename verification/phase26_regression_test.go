package verification

import (
	"math"
	"math/cmplx"
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/fft"
	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/gauss"
	"github.com/pschlump/pluto/geo"
	"github.com/pschlump/pluto/geometry"
	"github.com/pschlump/pluto/kd_tree"
)

func TestPhase26FFTAgainstDirectDFT(t *testing.T) {
	rng := rand.New(rand.NewSource(2604))
	for n := 1; n <= 16; n *= 2 {
		x := make([]complex128, n)
		for i := range x {
			x[i] = complex(rng.Float64()*2-1, rng.Float64()*2-1)
		}
		got := fft.FFT(x)
		for k := 0; k < n; k++ {
			var want complex128
			for j, value := range x {
				want += value * cmplx.Exp(complex(0, -2*float64(j*k)*math.Pi/float64(n)))
			}
			if cmplx.Abs(got[k]-want) > 1e-9 {
				t.Fatalf("n=%d k=%d: got %v want %v", n, k, got[k], want)
			}
		}
		roundTrip := fft.IFFT(got)
		for i := range x {
			if cmplx.Abs(roundTrip[i]-x[i]) > 1e-9 {
				t.Fatalf("round trip n=%d i=%d: got %v want %v", n, i, roundTrip[i], x[i])
			}
		}
	}
}

func TestPhase26GaussianExactSolutionAndCertificates(t *testing.T) {
	a := [][]float64{{3, 2, -1}, {2, -2, 4}, {-1, 0.5, -1}}
	b := []float64{1, -2, 0}
	g := gauss.NewGaussianElimination(a, b)
	if !g.IsFeasible() {
		t.Fatal("nonsingular system reported infeasible")
	}
	x, ok := g.Primal()
	if !ok {
		t.Fatal("missing primal solution")
	}
	for i := range a {
		var sum float64
		for j := range x {
			sum += a[i][j] * x[j]
		}
		if math.Abs(sum-b[i]) > 1e-9 {
			t.Fatalf("row %d: got %v want %v", i, sum, b[i])
		}
	}
	j := gauss.NewGaussJordanElimination(a, b)
	xj, ok := j.Primal()
	if !ok || !j.IsNonsingular() {
		t.Fatal("Gauss-Jordan rejected nonsingular system")
	}
	for i := range x {
		if math.Abs(x[i]-xj[i]) > 1e-9 {
			t.Fatalf("solution mismatch %v vs %v", x, xj)
		}
	}
	infeasible := gauss.NewGaussJordanElimination([][]float64{{1, 1}, {1, 1}}, []float64{1, 2})
	y, ok := infeasible.Dual()
	if !ok || infeasible.IsFeasible() {
		t.Fatal("missing infeasibility certificate")
	}
	if math.Abs(y[0]+y[1]) > 1e-9 || math.Abs(y[0]+y[1]) > 1e-9 || math.Abs(y[0]+2*y[1]) <= 1e-9 {
		t.Fatalf("invalid Farkas certificate %v", y)
	}
}

func TestPhase26ConvexHullCertificate(t *testing.T) {
	points := []g_lib.Point2D{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 4, Y: 4}, {X: 0, Y: 4}, {X: 2, Y: 2}, {X: 1, Y: 0}, {X: 4, Y: 2}}
	hull := geometry.NewGrahamScan(points).Hull()
	want := []g_lib.Point2D{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 4, Y: 4}, {X: 0, Y: 4}}
	if !slices.Equal(hull, want) {
		t.Fatalf("hull got %v want %v", hull, want)
	}
	for i := range hull {
		a, b, c := hull[i], hull[(i+1)%len(hull)], hull[(i+2)%len(hull)]
		if g_lib.CCW(a, b, c) <= 0 {
			t.Fatalf("hull is not counterclockwise at %d", i)
		}
	}
	collinear := geometry.NewGrahamScan([]g_lib.Point2D{{X: 0, Y: 0}, {X: 1, Y: 1}, {X: 2, Y: 2}, {X: 3, Y: 3}}).Hull()
	if !slices.Equal(collinear, []g_lib.Point2D{{X: 0, Y: 0}, {X: 3, Y: 3}}) {
		t.Fatalf("collinear hull %v", collinear)
	}
}

func TestPhase26KdTreeAgainstPointSet(t *testing.T) {
	rng := rand.New(rand.NewSource(2605))
	for trial := 0; trial < 40; trial++ {
		tree, set := kd_tree.NewKdTree(), kd_tree.NewPointSet()
		for i := 0; i < 60; i++ {
			p := g_lib.Point2D{X: float64(rng.Intn(30) - 15), Y: float64(rng.Intn(30) - 15)}
			if tree.Insert(p) != set.Insert(p) {
				t.Fatal("insert disagreement")
			}
		}
		if tree.Len() != set.Len() {
			t.Fatalf("length %d want %d", tree.Len(), set.Len())
		}
		for q := 0; q < 10; q++ {
			query := g_lib.Point2D{X: float64(rng.Intn(40) - 20), Y: float64(rng.Intn(40) - 20)}
			got, want := tree.NearestK(query, 7), set.NearestK(query, 7)
			if len(got) != len(want) {
				t.Fatalf("nearest-k trial %d query %v: got %v want %v", trial, query, got, want)
			}
			for i := range got {
				if query.DistanceSquaredTo(got[i]) != query.DistanceSquaredTo(want[i]) {
					t.Fatalf("nearest-k trial %d query %v: got %v want %v", trial, query, got, want)
				}
				if i > 0 && (query.DistanceSquaredTo(got[i-1]) > query.DistanceSquaredTo(got[i]) ||
					(query.DistanceSquaredTo(got[i-1]) == query.DistanceSquaredTo(got[i]) && (got[i-1].X > got[i].X || (got[i-1].X == got[i].X && got[i-1].Y > got[i].Y)))) {
					t.Fatalf("nearest-k order violation: %v", got)
				}
			}
			gotPoint, gok := tree.Nearest(query)
			wantPoint, wok := set.Nearest(query)
			if gok != wok || gotPoint.DistanceSquaredTo(query) != wantPoint.DistanceSquaredTo(query) {
				t.Fatal("nearest distance disagreement")
			}
		}
		r := g_lib.RectHV{Xmin: -7, Ymin: -5, Xmax: 8, Ymax: 11}
		got, want := tree.Range(r), set.Range(r)
		less := func(a, b g_lib.Point2D) int {
			if a.X != b.X {
				if a.X < b.X {
					return -1
				}
				return 1
			}
			if a.Y < b.Y {
				return -1
			}
			if a.Y > b.Y {
				return 1
			}
			return 0
		}
		slices.SortFunc(got, less)
		slices.SortFunc(want, less)
		if !slices.Equal(got, want) {
			t.Fatalf("range trial %d: got %v want %v", trial, got, want)
		}
	}
}

func TestPhase26GeohashCellsNeighborsAndRanges(t *testing.T) {
	for _, c := range [][2]float64{{0, 0}, {45, 45}, {-45, -120}, {geo.LatMax, 180}, {geo.LatMin, -180}} {
		score, err := geo.Encode(c[0], c[1])
		if err != nil {
			t.Fatal(err)
		}
		lat, lon := geo.Decode(score)
		again, err := geo.Encode(lat, lon)
		if err != nil || again != score {
			t.Fatalf("cell round trip %d became %d", score, again)
		}
	}
	var zero uint64
	neighbors := geo.Neighbors(zero)
	if neighbors[0] != 1 || neighbors[1] != 3 || neighbors[2] != 2 || neighbors[4] == 0 {
		t.Fatalf("unexpected zero-cell neighbors %v", neighbors)
	}
	for _, c := range [][2]float64{{0, 0}, {40, -73}, {-33, 151}} {
		score, _ := geo.Encode(c[0], c[1])
		ranges, err := geo.RangesForRadius(c[0], c[1], 0)
		if err != nil {
			t.Fatal(err)
		}
		covered := false
		for i, r := range ranges {
			if r[0] >= r[1] || (i > 0 && ranges[i-1][1] > r[0]) {
				t.Fatalf("noncanonical ranges %v", ranges)
			}
			covered = covered || (r[0] <= score && score < r[1])
		}
		if !covered {
			t.Fatalf("own score %d omitted from %v", score, ranges)
		}
	}
}

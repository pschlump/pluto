package tsp_test

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/tsp"
)

func TestSmallToursAndGeometry(t *testing.T) {
	for _, points := range [][]g_lib.Point2D{nil, {{X: 2, Y: 3}}, {{}, {X: 3, Y: 4}}} {
		matrix, err := tsp.FromPoints(points)
		if err != nil {
			t.Fatal(err)
		}
		tour, err := matrix.Improve(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(tour.Route()) != len(points) {
			t.Fatalf("route %v for %d points", tour.Route(), len(points))
		}
		wantCost := 0.0
		if len(points) == 2 {
			wantCost = 10
		}
		if tour.Cost() != wantCost {
			t.Fatalf("cost %v, want %v", tour.Cost(), wantCost)
		}
		exact, err := matrix.Exact(context.Background())
		if err != nil || exact.Cost() != wantCost {
			t.Fatalf("exact %+v, %v", exact, err)
		}
	}
}

func TestKnownSquareAndLine(t *testing.T) {
	square, err := tsp.FromPoints([]g_lib.Point2D{{}, {X: 1}, {X: 1, Y: 1}, {Y: 1}})
	if err != nil {
		t.Fatal(err)
	}
	tour, err := square.Improve(0)
	if err != nil {
		t.Fatal(err)
	}
	if tour.Cost() != 4 || !slices.Equal(tour.Route(), []int{0, 1, 2, 3}) {
		t.Fatalf("square tour %+v", tour)
	}
	crossed, err := square.TwoOpt([]int{0, 2, 1, 3})
	if err != nil {
		t.Fatal(err)
	}
	if crossed.Cost() != 4 || !slices.Equal(crossed.Route(), []int{0, 1, 2, 3}) {
		t.Fatalf("uncrossed tour %+v", crossed)
	}
	line, err := tsp.FromPoints([]g_lib.Point2D{{}, {X: 1}, {X: 2}, {X: 3}})
	if err != nil {
		t.Fatal(err)
	}
	exact, err := line.Exact(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if exact.Cost() != 6 || !slices.Equal(exact.Route(), []int{0, 1, 2, 3}) {
		t.Fatalf("line tour %+v", exact)
	}
}

func TestMatrixAndRouteValidation(t *testing.T) {
	invalid := [][][]float64{
		{{0, 1}},
		{{0, 2}, {1, 0}},
		{{1, 0}, {0, 0}},
		{{0, -1}, {-1, 0}},
		{{0, math.NaN()}, {math.NaN(), 0}},
		{{0, math.Inf(1)}, {math.Inf(1), 0}},
	}
	for _, rows := range invalid {
		if _, err := tsp.NewMatrix(rows); !errors.Is(err, tsp.ErrInvalidMatrix) {
			t.Fatalf("NewMatrix(%v): %v", rows, err)
		}
	}
	matrix := mustMatrix(t, [][]float64{{0, 1, 2}, {1, 0, 1}, {2, 1, 0}})
	if _, err := matrix.NearestNeighbor(3); !errors.Is(err, tsp.ErrInvalidStart) {
		t.Fatalf("invalid start: %v", err)
	}
	for _, route := range [][]int{{0, 1}, {0, 0, 1}, {0, 1, 3}, {0, 1, -1}} {
		if _, err := tsp.NewTour(matrix, route); !errors.Is(err, tsp.ErrInvalidTour) {
			t.Fatalf("NewTour(%v): %v", route, err)
		}
	}
	if _, err := tsp.NewTour(nil, nil); !errors.Is(err, tsp.ErrInvalidMatrix) {
		t.Fatalf("nil matrix: %v", err)
	}
	if _, ok := matrix.Distance(-1, 0); ok {
		t.Fatal("invalid distance lookup succeeded")
	}
}

func TestTourDefensiveCopy(t *testing.T) {
	matrix := mustMatrix(t, [][]float64{{0, 1}, {1, 0}})
	route := []int{0, 1}
	tour, err := tsp.NewTour(matrix, route)
	if err != nil {
		t.Fatal(err)
	}
	route[0] = 1
	got := tour.Route()
	got[1] = 0
	if !slices.Equal(tour.Route(), []int{0, 1}) {
		t.Fatalf("tour changed: %v", tour.Route())
	}
}

func TestTwoOptRandomizedImprovementAndDeterminism(t *testing.T) {
	rng := rand.New(rand.NewPCG(12, 18))
	for n := 4; n <= 14; n++ {
		for trial := 0; trial < 30; trial++ {
			matrix := randomMatrix(rng, n)
			route := rng.Perm(n)
			original, err := tsp.NewTour(matrix, route)
			if err != nil {
				t.Fatal(err)
			}
			improved, err := matrix.TwoOpt(route)
			if err != nil {
				t.Fatal(err)
			}
			if improved.Cost() > original.Cost() {
				t.Fatalf("cost increased from %v to %v", original.Cost(), improved.Cost())
			}
			assertTwoOptLocalOptimum(t, matrix, improved)
			again, err := matrix.TwoOpt(route)
			if err != nil {
				t.Fatal(err)
			}
			if again.Cost() != improved.Cost() || !slices.Equal(again.Route(), improved.Route()) {
				t.Fatalf("nondeterministic results %+v and %+v", improved, again)
			}
			if !slices.Equal(again.Route(), route) && original.Cost() == improved.Cost() {
				// Equal-cost moves are forbidden, so an unchanged cost implies no move.
				t.Fatalf("route changed without cost improvement: %v to %v", route, again.Route())
			}
		}
	}
}

func TestExactAgainstBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(90, 12))
	for n := 2; n <= 8; n++ {
		for trial := 0; trial < 40; trial++ {
			matrix := randomMatrix(rng, n)
			got, err := matrix.Exact(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			want := bruteForce(t, matrix)
			if got.Cost() != want {
				t.Fatalf("n=%d: exact cost %v, brute force %v, route %v", n, got.Cost(), want, got.Route())
			}
		}
	}
}

func TestExactCancellation(t *testing.T) {
	matrix := randomMatrix(rand.New(rand.NewPCG(1, 2)), 8)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := matrix.Exact(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestConcurrentIndependentSearches(t *testing.T) {
	matrix := randomMatrix(rand.New(rand.NewPCG(7, 9)), 7)
	want, err := matrix.Exact(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := matrix.Exact(context.Background())
			if err != nil || got.Cost() != want.Cost() || !slices.Equal(got.Route(), want.Route()) {
				t.Errorf("concurrent exact: %+v, %v", got, err)
			}
		}()
	}
	wg.Wait()
}

func assertTwoOptLocalOptimum(t *testing.T, matrix *tsp.Matrix, tour tsp.Tour) {
	t.Helper()
	route := tour.Route()
	n := len(route)
	for i := 0; i < n-1; i++ {
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			a, b := route[i], route[i+1]
			c, d := route[j], route[(j+1)%n]
			ab, _ := matrix.Distance(a, b)
			cd, _ := matrix.Distance(c, d)
			ac, _ := matrix.Distance(a, c)
			bd, _ := matrix.Distance(b, d)
			if ac+bd < ab+cd {
				t.Fatalf("improving exchange (%d,%d) remains in %v", i, j, route)
			}
		}
	}
}

func bruteForce(t *testing.T, matrix *tsp.Matrix) float64 {
	t.Helper()
	n := matrix.Len()
	used := make([]bool, n)
	used[0] = true
	path := []int{0}
	best := math.Inf(1)
	var visit func(int, float64)
	visit = func(current int, cost float64) {
		if len(path) == n {
			last, _ := matrix.Distance(current, 0)
			if cost+last < best {
				best = cost + last
			}
			return
		}
		for next := 0; next < n; next++ {
			if used[next] {
				continue
			}
			used[next] = true
			path = append(path, next)
			distance, _ := matrix.Distance(current, next)
			visit(next, cost+distance)
			path = path[:len(path)-1]
			used[next] = false
		}
	}
	visit(0, 0)
	return best
}

func randomMatrix(rng *rand.Rand, n int) *tsp.Matrix {
	rows := make([][]float64, n)
	for i := range rows {
		rows[i] = make([]float64, n)
	}
	for i := range rows {
		for j := i + 1; j < n; j++ {
			rows[i][j] = float64(rng.IntN(30))
			rows[j][i] = rows[i][j]
		}
	}
	matrix, err := tsp.NewMatrix(rows)
	if err != nil {
		panic(err)
	}
	return matrix
}

func mustMatrix(t *testing.T, rows [][]float64) *tsp.Matrix {
	t.Helper()
	matrix, err := tsp.NewMatrix(rows)
	if err != nil {
		t.Fatal(err)
	}
	return matrix
}

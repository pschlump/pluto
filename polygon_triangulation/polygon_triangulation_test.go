package polygon_triangulation_test

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"sync"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	pt "github.com/pschlump/pluto/polygon_triangulation"
)

func square() []g_lib.Point2D {
	return []g_lib.Point2D{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}
}

func TestPolygonTriangulationSmallAndDegenerateInputs(t *testing.T) {
	for n := 0; n < 3; n++ {
		result, err := pt.Triangulate(make([]int, n), func(a, b, c int) float64 {
			t.Fatal("cost called for input with fewer than three vertices")
			return 0
		})
		if err != nil {
			t.Fatal(err)
		}
		if result.Cost() != 0 || len(result.Triangles()) != 0 || len(result.Diagonals()) != 0 {
			t.Fatalf("n=%d result=%#v", n, result)
		}
	}

	triangle, err := pt.MinPerimeter(square()[:3])
	if err != nil {
		t.Fatal(err)
	}
	wantTriangle := []pt.Triangle{{A: 0, B: 1, C: 2}}
	if !reflect.DeepEqual(triangle.Triangles(), wantTriangle) || len(triangle.Diagonals()) != 0 {
		t.Fatalf("triangle=%v diagonals=%v", triangle.Triangles(), triangle.Diagonals())
	}

	quad, err := pt.MinPerimeter(square())
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(quad.Cost()-(4+2*math.Sqrt2)) > 1e-12 {
		t.Fatalf("quad cost=%v", quad.Cost())
	}
	if want := []pt.Diagonal{{A: 1, B: 3}}; !reflect.DeepEqual(quad.Diagonals(), want) {
		t.Fatalf("quad diagonals=%v, want deterministic %v", quad.Diagonals(), want)
	}

	negative, err := pt.Triangulate([]int{0, 1, 2, 3, 4}, func(a, b, c int) float64 { return -1 })
	if err != nil {
		t.Fatal(err)
	}
	if negative.Cost() != -3 || len(negative.Triangles()) != 3 {
		t.Fatalf("negative cost=%v triangles=%v", negative.Cost(), negative.Triangles())
	}
}

func TestPolygonTriangulationOrientationAndCollinearVertices(t *testing.T) {
	points := []g_lib.Point2D{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 2, Y: 0}, {X: 2, Y: 2}, {X: 0, Y: 2}}
	forward, err := pt.MinPerimeter(points)
	if err != nil {
		t.Fatal(err)
	}
	reversedPoints := make([]g_lib.Point2D, len(points))
	for i := range points {
		reversedPoints[len(points)-1-i] = points[i]
	}
	reverse, err := pt.MinPerimeter(reversedPoints)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(forward.Cost()-reverse.Cost()) > 1e-12 {
		t.Fatalf("orientation costs differ: %v != %v", forward.Cost(), reverse.Cost())
	}
	validateTriangulation(t, len(points), forward)
	validateTriangulation(t, len(points), reverse)
}

func TestPolygonTriangulationValidationAndCopies(t *testing.T) {
	if _, err := pt.Triangulate([]int{0, 1, 2}, nil); err != pt.ErrNilCost {
		t.Fatalf("nil cost error=%v", err)
	}
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := pt.Triangulate([]int{0, 1, 2}, func(a, b, c int) float64 { return value }); !errors.Is(err, pt.ErrInvalidCost) {
			t.Fatalf("cost %v error=%v", value, err)
		}
	}
	result, err := pt.Triangulate([]int{0, 1, 2, 3}, func(a, b, c int) float64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	triangles := result.Triangles()
	diagonals := result.Diagonals()
	triangles[0] = pt.Triangle{A: 99}
	diagonals[0] = pt.Diagonal{A: 99}
	if result.Triangles()[0].A == 99 || result.Diagonals()[0].A == 99 {
		t.Fatal("result slices alias caller memory")
	}
}

func enumerateTriangulations(i, j int) [][]pt.Triangle {
	if j-i < 2 {
		return [][]pt.Triangle{{}}
	}
	var result [][]pt.Triangle
	for k := i + 1; k < j; k++ {
		for _, left := range enumerateTriangulations(i, k) {
			for _, right := range enumerateTriangulations(k, j) {
				triangles := []pt.Triangle{{A: i, B: k, C: j}}
				triangles = append(triangles, left...)
				triangles = append(triangles, right...)
				result = append(result, triangles)
			}
		}
	}
	return result
}

func TestPolygonTriangulationRandomizedAgainstExhaustive(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 140; trial++ {
		n := 3 + rng.Intn(5)
		points := make([]g_lib.Point2D, n)
		for i := range points {
			angle := 2 * math.Pi * float64(i) / float64(n)
			points[i] = g_lib.Point2D{X: math.Cos(angle), Y: math.Sin(angle)}
		}
		cost := pt.Perimeter
		if trial%2 != 0 {
			cost = func(a, b, c g_lib.Point2D) float64 {
				ab := math.Hypot(a.X-b.X, a.Y-b.Y)
				bc := math.Hypot(b.X-c.X, b.Y-c.Y)
				ca := math.Hypot(c.X-a.X, c.Y-a.Y)
				return math.Max(ab, math.Max(bc, ca))
			}
		}
		result, err := pt.Triangulate(points, cost)
		if err != nil {
			t.Fatal(err)
		}
		best := math.Inf(1)
		for _, triangles := range enumerateTriangulations(0, n-1) {
			total := 0.0
			for _, triangle := range triangles {
				total += cost(points[triangle.A], points[triangle.B], points[triangle.C])
			}
			if total < best {
				best = total
			}
		}
		if math.Abs(result.Cost()-best) > 1e-12*(1+best) {
			t.Fatalf("trial %d n=%d cost=%v, exhaustive=%v", trial, n, result.Cost(), best)
		}
		validateTriangulation(t, n, result)
	}
}

func validateTriangulation(t *testing.T, n int, result *pt.Result) {
	t.Helper()
	triangles := result.Triangles()
	diagonals := result.Diagonals()
	if len(triangles) != n-2 || len(diagonals) != n-3 {
		t.Fatalf("n=%d triangles=%d diagonals=%d", n, len(triangles), len(diagonals))
	}
	edges := make(map[pt.Diagonal]int)
	for _, triangle := range triangles {
		if !(0 <= triangle.A && triangle.A < triangle.B && triangle.B < triangle.C && triangle.C < n) {
			t.Fatalf("invalid triangle: %#v", triangle)
		}
		for _, edge := range []pt.Diagonal{{triangle.A, triangle.B}, {triangle.A, triangle.C}, {triangle.B, triangle.C}} {
			edges[edge]++
		}
	}
	for edge, count := range edges {
		boundary := edge.B == edge.A+1 || (edge.A == 0 && edge.B == n-1)
		if boundary && count != 1 {
			t.Fatalf("boundary %v occurs %d times", edge, count)
		}
		if !boundary && count != 2 {
			t.Fatalf("diagonal %v occurs %d times", edge, count)
		}
	}
	for i, a := range diagonals {
		for _, b := range diagonals[i+1:] {
			crossing := (a.A < b.A && b.A < a.B && a.B < b.B) ||
				(b.A < a.A && a.A < b.B && b.B < a.B)
			if crossing {
				t.Fatalf("crossing diagonals %v and %v", a, b)
			}
		}
	}
}

func TestPolygonTriangulationConcurrentIndependentCalls(t *testing.T) {
	points := square()
	want, err := pt.MinPerimeter(points)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 12; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iteration := 0; iteration < 30; iteration++ {
				got, err := pt.MinPerimeter(points)
				if err != nil {
					t.Error(err)
					return
				}
				if got.Cost() != want.Cost() || !reflect.DeepEqual(got.Triangles(), want.Triangles()) {
					t.Errorf("result differs: %v, %v", got.Cost(), got.Triangles())
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkPolygonTriangulation(b *testing.B) {
	for _, n := range []int{16, 64} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			points := make([]g_lib.Point2D, n)
			for i := range points {
				angle := 2 * math.Pi * float64(i) / float64(n)
				points[i] = g_lib.Point2D{X: math.Cos(angle), Y: math.Sin(angle)}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := pt.MinPerimeter(points); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

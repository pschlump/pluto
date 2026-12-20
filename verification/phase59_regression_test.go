package verification

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/optimal_bst"
	"github.com/pschlump/pluto/polygon_triangulation"
	"github.com/pschlump/pluto/tsp"
)

func phase59BSTDP(successful, gaps []float64, i, j int) (float64, int) {
	if i == j {
		return 0, -1
	}
	weight := gaps[i]
	for k := i; k < j; k++ {
		weight += successful[k] + gaps[k+1]
	}
	best := math.Inf(1)
	bestRoot := i
	for root := i; root < j; root++ {
		left, _ := phase59BSTDP(successful, gaps, i, root)
		right, _ := phase59BSTDP(successful, gaps, root+1, j)
		if candidate := left + right; candidate < best {
			best, bestRoot = candidate, root
		}
	}
	return weight + best, bestRoot
}

func phase59BSTCost(node *optimal_bst.Node[int], successful, gaps []float64, depth int, nextGap *int) float64 {
	if node == nil {
		cost := float64(depth) * gaps[*nextGap]
		*nextGap++
		return cost
	}
	left := phase59BSTCost(node.Left(), successful, gaps, depth+1, nextGap)
	cost := float64(depth+1) * successful[node.Index()]
	right := phase59BSTCost(node.Right(), successful, gaps, depth+1, nextGap)
	return left + cost + right
}

func phase59CheckBSTShape(t *testing.T, node *optimal_bst.Node[int], lower, upper int, seen *[]int, preorder, postorder *[]int) {
	t.Helper()
	if node == nil {
		return
	}
	index := node.Index()
	if index < lower || index >= upper || node.Key() != index {
		t.Fatalf("invalid BST node index=%d interval=[%d,%d)", index, lower, upper)
	}
	*preorder = append(*preorder, index)
	phase59CheckBSTShape(t, node.Left(), lower, index, seen, preorder, postorder)
	*seen = append(*seen, index)
	phase59CheckBSTShape(t, node.Right(), index+1, upper, seen, preorder, postorder)
	*postorder = append(*postorder, index)
}

func TestPhase59OptimalBSTDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(59))
	for n := 0; n <= 8; n++ {
		for trial := range 40 {
			keys := make([]int, n)
			successful := make([]float64, n)
			gaps := make([]float64, n+1)
			for i := range keys {
				keys[i] = i
				successful[i] = float64(rng.Intn(8))
			}
			for i := range gaps {
				gaps[i] = float64(rng.Intn(8))
			}
			if trial%3 == 0 {
				gaps = nil
			}
			actualGaps := gaps
			if actualGaps == nil {
				actualGaps = make([]float64, n+1)
			}
			result, err := optimal_bst.BuildOrdered(keys, successful, gaps)
			if err != nil {
				t.Fatal(err)
			}
			want, _ := phase59BSTDP(successful, actualGaps, 0, n)
			if n == 0 {
				want = actualGaps[0]
			}
			if result.Len() != n || result.ExpectedCost() != want {
				t.Fatalf("n=%d cost=%v want=%v", n, result.ExpectedCost(), want)
			}
			var inorder, preorder, postorder []int
			phase59CheckBSTShape(t, result.Root(), 0, n, &inorder, &preorder, &postorder)
			if !slices.Equal(inorder, keys) {
				t.Fatalf("n=%d inorder=%v", n, inorder)
			}
			nextGap := 0
			reconstructed := phase59BSTCost(result.Root(), successful, actualGaps, 0, &nextGap)
			if n == 0 {
				reconstructed = actualGaps[0]
			}
			if reconstructed != want || nextGap != n+1 {
				t.Fatalf("n=%d reconstructed cost=%v want=%v gaps=%d", n, reconstructed, want, nextGap)
			}
			for i := 0; i <= n; i++ {
				if root, ok := result.RootIndex(i, i); ok || root != -1 {
					t.Fatal("empty root interval accepted")
				}
				for j := i + 1; j <= n; j++ {
					_, wantRoot := phase59BSTDP(successful, actualGaps, i, j)
					if root, ok := result.RootIndex(i, j); !ok || root != wantRoot {
						t.Fatalf("interval [%d,%d) root=%d,%v want=%d", i, j, root, ok, wantRoot)
					}
				}
			}
			tree, err := result.BinaryTree(func(a, b int) int { return a - b })
			if err != nil {
				t.Fatal(err)
			}
			var gotPre, gotPost, gotIn []int
			tree.WalkPreOrder(func(_, _ int, value int) bool { gotPre = append(gotPre, value); return true })
			tree.WalkPostOrder(func(_, _ int, value int) bool { gotPost = append(gotPost, value); return true })
			for value := range tree.All() {
				gotIn = append(gotIn, value)
			}
			if !slices.Equal(gotPre, preorder) || !slices.Equal(gotPost, postorder) || !slices.Equal(gotIn, keys) {
				t.Fatalf("adapter shape mismatch pre=%v/%v post=%v/%v in=%v", gotPre, preorder, gotPost, postorder, gotIn)
			}
		}
	}
	if _, err := optimal_bst.BuildOrdered([]int{0, 0}, []float64{1, 1}, nil); !errors.Is(err, optimal_bst.ErrUnorderedKeys) {
		t.Fatalf("unordered keys: %v", err)
	}
	if _, err := optimal_bst.BuildOrdered([]int{0}, []float64{math.NaN()}, nil); !errors.Is(err, optimal_bst.ErrInvalidWeight) {
		t.Fatalf("invalid weight: %v", err)
	}
	if _, err := optimal_bst.BuildOrdered([]int{0}, nil, []float64{0}); !errors.Is(err, optimal_bst.ErrWeightLength) {
		t.Fatalf("weight lengths: %v", err)
	}
}

func phase59PolygonDP(costs [][][]float64, i, j int) (float64, int) {
	if j-i < 2 {
		return 0, -1
	}
	best := math.Inf(1)
	bestK := i + 1
	for k := i + 1; k < j; k++ {
		left, _ := phase59PolygonDP(costs, i, k)
		right, _ := phase59PolygonDP(costs, k, j)
		candidate := left + right + costs[i][k][j]
		if candidate < best {
			best, bestK = candidate, k
		}
	}
	return best, bestK
}

func phase59Cross(a, b, c, d int) bool {
	if a > b {
		a, b = b, a
	}
	if c > d {
		c, d = d, c
	}
	return a < c && c < b && b < d || c < a && a < d && d < b
}

func TestPhase59PolygonTriangulationDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(590))
	for n := 0; n <= 9; n++ {
		for range 30 {
			vertices := make([]int, n)
			for i := range vertices {
				vertices[i] = i
			}
			costs := make([][][]float64, n)
			for i := range costs {
				costs[i] = make([][]float64, n)
				for j := range costs[i] {
					costs[i][j] = make([]float64, n)
					for k := range costs[i][j] {
						costs[i][j][k] = float64(rng.Intn(17) - 8)
					}
				}
			}
			calls := 0
			result, err := polygon_triangulation.Triangulate(vertices, func(a, b, c int) float64 {
				calls++
				return costs[a][b][c]
			})
			if err != nil {
				t.Fatal(err)
			}
			want, _ := phase59PolygonDP(costs, 0, max(0, n-1))
			if n < 3 {
				want = 0
			}
			if result.Cost() != want {
				t.Fatalf("n=%d cost=%v want=%v", n, result.Cost(), want)
			}
			wantCalls := 0
			if n >= 3 {
				wantCalls = n * (n - 1) * (n - 2) / 6
			}
			if calls != wantCalls {
				t.Fatalf("n=%d calls=%d want=%d", n, calls, wantCalls)
			}
			triangles := result.Triangles()
			diagonals := result.Diagonals()
			if len(triangles) != max(0, n-2) || len(diagonals) != max(0, n-3) {
				t.Fatalf("n=%d triangles=%d diagonals=%d", n, len(triangles), len(diagonals))
			}
			incidence := make(map[[2]int]int)
			sum := 0.0
			for _, triangle := range triangles {
				a, b, c := triangle.A, triangle.B, triangle.C
				if !(0 <= a && a < b && b < c && c < n) {
					t.Fatalf("invalid triangle %+v", triangle)
				}
				sum += costs[a][b][c]
				for _, edge := range [][2]int{{a, b}, {a, c}, {b, c}} {
					incidence[edge]++
				}
			}
			if sum != result.Cost() {
				t.Fatalf("n=%d reconstructed cost=%v result=%v", n, sum, result.Cost())
			}
			for edge, count := range incidence {
				boundary := edge[1] == edge[0]+1 || edge[0] == 0 && edge[1] == n-1
				if boundary && count != 1 || !boundary && count != 2 {
					t.Fatalf("n=%d edge=%v incidence=%d", n, edge, count)
				}
			}
			for i, a := range diagonals {
				if i > 0 && (diagonals[i-1].A > a.A || diagonals[i-1].A == a.A && diagonals[i-1].B > a.B) {
					t.Fatal("diagonals are not sorted")
				}
				for _, b := range diagonals[i+1:] {
					if phase59Cross(a.A, a.B, b.A, b.B) {
						t.Fatalf("crossing diagonals %+v %+v", a, b)
					}
				}
			}
			if len(triangles) > 0 {
				triangles[0].A = -1
				if result.Triangles()[0].A == -1 {
					t.Fatal("triangle result aliases internal storage")
				}
			}
		}
	}
	if _, err := polygon_triangulation.Triangulate([]int{0, 1, 2}, nil); !errors.Is(err, polygon_triangulation.ErrNilCost) {
		t.Fatalf("nil cost: %v", err)
	}
	if _, err := polygon_triangulation.Triangulate([]int{0, 1, 2}, func(_, _, _ int) float64 { return math.NaN() }); !errors.Is(err, polygon_triangulation.ErrInvalidCost) {
		t.Fatalf("NaN cost: %v", err)
	}
	points := []g_lib.Point2D{{X: 0, Y: 0}, {X: 1, Y: 0}, {X: 1, Y: 1}, {X: 0, Y: 1}}
	if result, err := polygon_triangulation.MinPerimeter(points); err != nil || len(result.Triangles()) != 2 {
		t.Fatalf("perimeter: %+v %v", result, err)
	}
}

func phase59TourCost(matrix *tsp.Matrix, route []int) float64 {
	if len(route) < 2 {
		return 0
	}
	cost := 0.0
	for i, a := range route {
		distance, _ := matrix.Distance(a, route[(i+1)%len(route)])
		cost += distance
	}
	return cost
}

func phase59Permutations(items []int, visit func([]int) bool) bool {
	if len(items) == 0 {
		return visit(nil)
	}
	for i, item := range items {
		rest := make([]int, 0, len(items)-1)
		rest = append(rest, items[:i]...)
		rest = append(rest, items[i+1:]...)
		if !phase59Permutations(rest, func(suffix []int) bool {
			return visit(append([]int{item}, suffix...))
		}) {
			return false
		}
	}
	return true
}

func phase59BruteTour(matrix *tsp.Matrix) (float64, []int) {
	n := matrix.Len()
	if n == 0 {
		return 0, nil
	}
	best := math.Inf(1)
	var bestRoute []int
	remaining := make([]int, n-1)
	for i := range remaining {
		remaining[i] = i
	}
	phase59Permutations(remaining, func(suffix []int) bool {
		route := append([]int{0}, suffix...)
		for i := range route[1:] {
			route[1+i]++
		}
		cost := phase59TourCost(matrix, route)
		if cost < best || cost == best && slices.Compare(route, bestRoute) < 0 {
			best, bestRoute = cost, slices.Clone(route)
		}
		return true
	})
	return best, bestRoute
}

func phase59Matrix(rng *rand.Rand, n int) [][]float64 {
	rows := make([][]float64, n)
	for i := range rows {
		rows[i] = make([]float64, n)
	}
	for i := range rows {
		for j := i + 1; j < n; j++ {
			rows[i][j] = float64(rng.Intn(10))
			rows[j][i] = rows[i][j]
		}
	}
	return rows
}

func TestPhase59TSPExactDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(591))
	for n := 0; n <= 8; n++ {
		for range 20 {
			matrix, err := tsp.NewMatrix(phase59Matrix(rng, n))
			if err != nil {
				t.Fatal(err)
			}
			got, err := matrix.Exact(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			want, route := phase59BruteTour(matrix)
			if got.Cost() != want || !slices.Equal(got.Route(), route) {
				t.Fatalf("n=%d exact=%v,%v want=%v,%v", n, got.Cost(), got.Route(), want, route)
			}
			if n > 0 {
				nn, err := matrix.NearestNeighbor(n - 1)
				if err != nil || len(nn.Route()) != n || nn.Route()[0] != n-1 || nn.Cost() != phase59TourCost(matrix, nn.Route()) {
					t.Fatalf("nearest neighbor=%+v %v", nn, err)
				}
				improved, err := matrix.TwoOpt(nn.Route())
				if err != nil || improved.Cost() > nn.Cost() || improved.Cost() != phase59TourCost(matrix, improved.Route()) {
					t.Fatalf("2opt=%+v original=%+v err=%v", improved, nn, err)
				}
				route := improved.Route()
				for i := 0; i < n-1; i++ {
					for j := i + 2; j < n; j++ {
						if i == 0 && j == n-1 {
							continue
						}
						candidate := slices.Clone(route)
						slices.Reverse(candidate[i+1 : j+1])
						if phase59TourCost(matrix, candidate) < improved.Cost() {
							t.Fatalf("2opt result is not locally optimal: %v -> %v", route, candidate)
						}
					}
				}
			}
		}
	}
	bad := [][]float64{{0, 1}, {2, 0}}
	if _, err := tsp.NewMatrix(bad); !errors.Is(err, tsp.ErrInvalidMatrix) {
		t.Fatalf("asymmetric matrix: %v", err)
	}
	matrix, _ := tsp.NewMatrix(phase59Matrix(rng, 4))
	if _, err := tsp.NewTour(matrix, []int{0, 1, 2}); !errors.Is(err, tsp.ErrInvalidTour) {
		t.Fatalf("short tour: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := matrix.Exact(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestPhase59MatrixDefensiveCopy(t *testing.T) {
	rows := phase59Matrix(rand.New(rand.NewSource(592)), 5)
	original := make([][]float64, len(rows))
	for i := range rows {
		original[i] = slices.Clone(rows[i])
	}
	matrix, err := tsp.NewMatrix(rows)
	if err != nil {
		t.Fatal(err)
	}
	rows[0][1] = 1000
	if distance, _ := matrix.Distance(0, 1); distance != original[0][1] || !reflect.DeepEqual(original[0][1], distance) {
		t.Fatal("matrix retained input")
	}
}

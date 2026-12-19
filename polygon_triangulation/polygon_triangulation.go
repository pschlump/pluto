/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package polygon_triangulation computes minimum-cost triangulations of
// convex polygons whose vertices are supplied in cyclic order.
package polygon_triangulation

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/pschlump/pluto/g_lib"
)

var (
	ErrNilCost     = errors.New("polygon_triangulation: nil cost function")
	ErrInvalidCost = errors.New("polygon_triangulation: non-finite triangulation cost")
)

// CostFunc returns the cost of triangle (a,b,c). It must be deterministic and
// finite for every supplied triangle. Negative costs are supported.
type CostFunc[T any] func(a, b, c T) float64

// Triangle contains original vertex indexes in increasing cyclic order.
type Triangle struct {
	A, B, C int
}

// Diagonal contains original vertex indexes with A < B.
type Diagonal struct {
	A, B int
}

// Result is an immutable minimum-cost triangulation.
type Result struct {
	cost      float64
	triangles []Triangle
	diagonals []Diagonal
}

// Triangulate minimizes the sum of triangle costs. Vertices must be in convex
// cyclic order, either clockwise or counterclockwise; collinear consecutive
// vertices are allowed. Inputs with fewer than three vertices have an empty
// zero-cost triangulation.
//
// Triangulate uses O(n^3) time and O(n^2) space. Equal-cost choices select the
// lowest intermediate vertex index. The callback is called exactly once for
// each triple i < k < j.
func Triangulate[T any](vertices []T, cost CostFunc[T]) (*Result, error) {
	if cost == nil {
		return nil, ErrNilCost
	}
	n := len(vertices)
	result := &Result{}
	if n < 3 {
		return result, nil
	}
	at := func(i, j int) int { return i*n + j }
	costs := make([]float64, n*n)
	roots := make([]int, n*n)
	for length := 2; length < n; length++ {
		for i := 0; i+length < n; i++ {
			j := i + length
			best := math.Inf(1)
			bestRoot := i + 1
			for k := i + 1; k < j; k++ {
				triangleCost := cost(vertices[i], vertices[k], vertices[j])
				if math.IsNaN(triangleCost) || math.IsInf(triangleCost, 0) {
					return nil, fmt.Errorf("%w: triangle (%d,%d,%d)", ErrInvalidCost, i, k, j)
				}
				candidate := costs[at(i, k)] + costs[at(k, j)] + triangleCost
				if candidate < best {
					best = candidate
					bestRoot = k
				}
			}
			if math.IsNaN(best) || math.IsInf(best, 0) {
				return nil, fmt.Errorf("%w: interval (%d,%d)", ErrInvalidCost, i, j)
			}
			costs[at(i, j)] = best
			roots[at(i, j)] = bestRoot
		}
	}
	result.cost = costs[at(0, n-1)]
	result.triangles = make([]Triangle, 0, n-2)
	var reconstruct func(int, int)
	reconstruct = func(i, j int) {
		if j-i < 2 {
			return
		}
		k := roots[at(i, j)]
		result.triangles = append(result.triangles, Triangle{A: i, B: k, C: j})
		reconstruct(i, k)
		reconstruct(k, j)
	}
	reconstruct(0, n-1)

	edges := make(map[Diagonal]int)
	for _, triangle := range result.triangles {
		edges[Diagonal{A: triangle.A, B: triangle.B}]++
		edges[Diagonal{A: triangle.A, B: triangle.C}]++
		edges[Diagonal{A: triangle.B, B: triangle.C}]++
	}
	for edge := range edges {
		if edge.B != edge.A+1 && !(edge.A == 0 && edge.B == n-1) {
			result.diagonals = append(result.diagonals, edge)
		}
	}
	sort.Slice(result.diagonals, func(i, j int) bool {
		if result.diagonals[i].A != result.diagonals[j].A {
			return result.diagonals[i].A < result.diagonals[j].A
		}
		return result.diagonals[i].B < result.diagonals[j].B
	})
	return result, nil
}

// Perimeter returns the perimeter of a point triangle.
func Perimeter(a, b, c g_lib.Point2D) float64 {
	return math.Hypot(a.X-b.X, a.Y-b.Y) +
		math.Hypot(b.X-c.X, b.Y-c.Y) +
		math.Hypot(c.X-a.X, c.Y-a.Y)
}

// MinPerimeter triangulates points with minimum total triangle perimeter.
func MinPerimeter(vertices []g_lib.Point2D) (*Result, error) {
	return Triangulate(vertices, Perimeter)
}

// Cost returns the minimum sum of triangle costs.
func (r *Result) Cost() float64 {
	if r == nil {
		return 0
	}
	return r.cost
}

// Triangles returns a defensive copy of the reconstructed triangles. Every
// triangle has A < B < C; exactly n-2 triangles are returned for n >= 3.
func (r *Result) Triangles() []Triangle {
	if r == nil {
		return nil
	}
	return append([]Triangle(nil), r.triangles...)
}

// Diagonals returns the n-3 internal diagonals in lexicographic order.
func (r *Result) Diagonals() []Diagonal {
	if r == nil {
		return nil
	}
	return append([]Diagonal(nil), r.diagonals...)
}

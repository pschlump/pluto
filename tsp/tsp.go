/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package tsp constructs and improves tours for symmetric traveling-salesman
// instances. It includes nearest-neighbor construction, deterministic 2-opt,
// and exact branch-and-bound for small instances.
package tsp

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/pschlump/pluto/g_lib"
)

var (
	ErrInvalidMatrix = errors.New("tsp: invalid distance matrix")
	ErrInvalidStart  = errors.New("tsp: invalid starting vertex")
	ErrInvalidTour   = errors.New("tsp: invalid tour")
)

// Matrix is an immutable symmetric distance matrix. Its zero value is an empty
// instance. Concurrent operations on a Matrix are safe.
type Matrix struct {
	distances []float64
	n         int
}

// Tour is a closed vertex permutation. Cost includes the edge from the last
// vertex back to the first. Empty and singleton tours have zero cost.
type Tour struct {
	route []int
	cost  float64
}

// NewMatrix validates and copies a square, symmetric, nonnegative distance
// matrix. Diagonal entries must be zero and every entry must be finite.
func NewMatrix(rows [][]float64) (*Matrix, error) {
	n := len(rows)
	m := &Matrix{distances: make([]float64, n*n), n: n}
	for i, row := range rows {
		if len(row) != n {
			return nil, fmt.Errorf("%w: row %d has length %d, want %d", ErrInvalidMatrix, i, len(row), n)
		}
		for j, distance := range row {
			if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 {
				return nil, fmt.Errorf("%w: entry (%d,%d) is %v", ErrInvalidMatrix, i, j, distance)
			}
			m.distances[i*n+j] = distance
		}
		if m.distances[i*n+i] != 0 {
			return nil, fmt.Errorf("%w: diagonal entry %d is nonzero", ErrInvalidMatrix, i)
		}
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if m.distances[i*n+j] != m.distances[j*n+i] {
				return nil, fmt.Errorf("%w: entries (%d,%d) and (%d,%d) differ", ErrInvalidMatrix, i, j, j, i)
			}
		}
	}
	return m, nil
}

// FromPoints constructs a Euclidean distance matrix. Vertex indexes retain the
// order of points.
func FromPoints(points []g_lib.Point2D) (*Matrix, error) {
	rows := make([][]float64, len(points))
	for i := range points {
		rows[i] = make([]float64, len(points))
	}
	for i := range points {
		for j := i + 1; j < len(points); j++ {
			distance := math.Hypot(points[i].X-points[j].X, points[i].Y-points[j].Y)
			rows[i][j] = distance
			rows[j][i] = distance
		}
	}
	return NewMatrix(rows)
}

// Len returns the number of vertices.
func (m *Matrix) Len() int {
	if m == nil {
		return 0
	}
	return m.n
}

// Distance returns an edge length and whether both indexes are valid.
func (m *Matrix) Distance(i, j int) (float64, bool) {
	if m == nil || i < 0 || j < 0 || i >= m.n || j >= m.n {
		return 0, false
	}
	return m.distances[i*m.n+j], true
}

// Route returns a copy of the tour's vertices in visit order.
func (t Tour) Route() []int { return append([]int(nil), t.route...) }

// Cost returns the closed-tour length.
func (t Tour) Cost() float64 { return t.cost }

// NewTour validates a vertex permutation and computes its closed-tour cost.
func NewTour(m *Matrix, route []int) (Tour, error) {
	if err := m.validate(); err != nil {
		return Tour{}, err
	}
	if err := m.validateRoute(route); err != nil {
		return Tour{}, err
	}
	return Tour{route: append([]int(nil), route...), cost: m.tourCost(route)}, nil
}

// NearestNeighbor constructs a tour by repeatedly selecting the nearest
// unvisited vertex. Ties select the lowest vertex index. An empty matrix
// returns an empty tour without inspecting start.
func (m *Matrix) NearestNeighbor(start int) (Tour, error) {
	if err := m.validate(); err != nil {
		return Tour{}, err
	}
	if m.n == 0 {
		return Tour{}, nil
	}
	if start < 0 || start >= m.n {
		return Tour{}, fmt.Errorf("%w: %d", ErrInvalidStart, start)
	}
	route := make([]int, 0, m.n)
	used := make([]bool, m.n)
	route = append(route, start)
	used[start] = true
	current := start
	for len(route) < m.n {
		next := -1
		best := math.Inf(1)
		for candidate := 0; candidate < m.n; candidate++ {
			if used[candidate] {
				continue
			}
			distance := m.distances[current*m.n+candidate]
			if distance < best {
				best = distance
				next = candidate
			}
		}
		route = append(route, next)
		used[next] = true
		current = next
	}
	return Tour{route: route, cost: m.tourCost(route)}, nil
}

// TwoOpt applies best-improvement 2-opt until no strictly shorter exchange
// remains. The input must be a complete vertex permutation. Equal-cost exchanges
// are ignored, and deterministic tie handling chooses the lexicographically
// smallest equally improving route. The result is locally optimal, not
// guaranteed globally optimal.
func (m *Matrix) TwoOpt(route []int) (Tour, error) {
	tour, err := NewTour(m, route)
	if err != nil {
		return Tour{}, err
	}
	n := len(tour.route)
	for n >= 4 {
		bestDelta := 0.0
		bestI := -1
		var bestRoute []int
		for i := 0; i < n-1; i++ {
			for j := i + 2; j < n; j++ {
				if i == 0 && j == n-1 {
					continue
				}
				a, b := tour.route[i], tour.route[i+1]
				c, d := tour.route[j], tour.route[(j+1)%n]
				delta := m.distances[a*n+c] + m.distances[b*n+d] - m.distances[a*n+b] - m.distances[c*n+d]
				if delta > 0 || delta == 0 {
					continue
				}
				if delta < bestDelta || bestI < 0 {
					bestDelta, bestI = delta, i
					bestRoute = reversedCopy(tour.route, i, j)
				} else if delta == bestDelta && reversedLess(tour.route, i, j, bestRoute) {
					bestI = i
					bestRoute = reversedCopy(tour.route, i, j)
				}
			}
		}
		if bestI < 0 {
			break
		}
		tour.route = bestRoute
		tour.cost += bestDelta
	}
	tour.cost = m.tourCost(tour.route)
	return tour, nil
}

// Improve constructs a nearest-neighbor tour and improves it with TwoOpt.
func (m *Matrix) Improve(start int) (Tour, error) {
	tour, err := m.NearestNeighbor(start)
	if err != nil {
		return Tour{}, err
	}
	return m.TwoOpt(tour.route)
}

// Exact returns a minimum-cost tour using depth-first branch-and-bound. Vertex
// zero is fixed as the start to remove rotational duplicates. Among equal-cost
// tours it returns the lexicographically smallest route. The search is intended
// for small instances and supports context cancellation.
func (m *Matrix) Exact(ctx context.Context) (Tour, error) {
	if err := m.validate(); err != nil {
		return Tour{}, err
	}
	if ctx == nil {
		return Tour{}, errors.New("tsp: nil context")
	}
	if err := ctx.Err(); err != nil {
		return Tour{}, err
	}
	if m.n == 0 {
		return Tour{}, nil
	}
	best, err := m.Improve(0)
	if err != nil {
		return Tour{}, err
	}
	if m.n <= 2 {
		return best, nil
	}
	minOutgoing := make([]float64, m.n)
	for i := range minOutgoing {
		minOutgoing[i] = math.Inf(1)
		for j := 0; j < m.n; j++ {
			if i != j && m.distances[i*m.n+j] < minOutgoing[i] {
				minOutgoing[i] = m.distances[i*m.n+j]
			}
		}
	}
	used := make([]bool, m.n)
	used[0] = true
	path := make([]int, 1, m.n)
	var search func(int, float64) error
	search = func(current int, cost float64) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(path) == m.n {
			total := cost + m.distances[current*m.n]
			candidate := Tour{route: append([]int(nil), path...), cost: total}
			if total < best.cost || total == best.cost && lexLess(candidate.route, best.route) {
				best = candidate
			}
			return nil
		}
		bound := cost
		nextEdge := math.Inf(1)
		for vertex := 0; vertex < m.n; vertex++ {
			if used[vertex] {
				continue
			}
			bound += minOutgoing[vertex]
			if distance := m.distances[current*m.n+vertex]; distance < nextEdge {
				nextEdge = distance
			}
		}
		bound += nextEdge
		tolerance := 1e-12 * math.Max(1, math.Abs(best.cost))
		if bound > best.cost+tolerance {
			return nil
		}
		for next := 0; next < m.n; next++ {
			if used[next] {
				continue
			}
			used[next] = true
			path = append(path, next)
			if err := search(next, cost+m.distances[current*m.n+next]); err != nil {
				return err
			}
			path = path[:len(path)-1]
			used[next] = false
		}
		return nil
	}
	if err := search(0, 0); err != nil {
		return Tour{}, err
	}
	return best, nil
}

func (m *Matrix) validate() error {
	if m == nil {
		return ErrInvalidMatrix
	}
	return nil
}

func (m *Matrix) validateRoute(route []int) error {
	if len(route) != m.n {
		return fmt.Errorf("%w: got %d vertices, want %d", ErrInvalidTour, len(route), m.n)
	}
	seen := make([]bool, m.n)
	for _, vertex := range route {
		if vertex < 0 || vertex >= m.n {
			return fmt.Errorf("%w: vertex %d", ErrInvalidTour, vertex)
		}
		if seen[vertex] {
			return fmt.Errorf("%w: duplicate vertex %d", ErrInvalidTour, vertex)
		}
		seen[vertex] = true
	}
	return nil
}

func (m *Matrix) tourCost(route []int) float64 {
	if len(route) < 2 {
		return 0
	}
	cost := 0.0
	for i, from := range route {
		cost += m.distances[from*m.n+route[(i+1)%len(route)]]
	}
	return cost
}

func reversedCopy(route []int, i, j int) []int {
	result := append([]int(nil), route...)
	for left, right := i+1, j; left < right; left, right = left+1, right-1 {
		result[left], result[right] = result[right], result[left]
	}
	return result
}

func reversedLess(route []int, i, j int, other []int) bool {
	for position, value := range route {
		if position > i && position <= j {
			value = route[j-(position-i-1)]
		}
		if value != other[position] {
			return value < other[position]
		}
	}
	return false
}

func lexLess(a, b []int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

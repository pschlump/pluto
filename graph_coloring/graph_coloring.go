/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package graph_coloring computes deterministic proper colorings of undirected
// graphs. Its algorithms are heuristics and do not promise a minimum number of
// colors.
package graph_coloring

import (
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/pschlump/pluto/graph"
)

var (
	ErrSelfLoop      = errors.New("graph_coloring: a self-loop has no proper coloring")
	ErrWrongLength   = errors.New("graph_coloring: color count does not match vertex count")
	ErrNegativeColor = errors.New("graph_coloring: colors must be nonnegative")
	ErrConflict      = errors.New("graph_coloring: adjacent vertices have the same color")
)

// Assignment is an immutable snapshot of a graph coloring. Colors are
// consecutive integers starting at zero.
type Assignment struct {
	colors    []int
	numColors int
}

// Colors returns a fresh copy of the color per vertex.
func (a *Assignment) Colors() []int {
	if a == nil {
		return nil
	}
	return slices.Clone(a.colors)
}

// Color returns the color of v, or false when v is out of range.
func (a *Assignment) Color(v int) (int, bool) {
	if a == nil || v < 0 || v >= len(a.colors) {
		return 0, false
	}
	return a.colors[v], true
}

// NumColors returns the number of distinct colors used by the assignment.
func (a *Assignment) NumColors() int {
	if a == nil {
		return 0
	}
	return a.numColors
}

// Validate checks that this assignment is proper for g.
func (a *Assignment) Validate(g *graph.Graph) error {
	if a == nil {
		return Validate(g, nil)
	}
	return Validate(g, a.colors)
}

// Greedy colors vertices in increasing vertex-number order, assigning each the
// smallest color unused by its already-colored neighbors.
func Greedy(g *graph.Graph) (*Assignment, error) {
	adjacency, err := snapshot(g)
	if err != nil {
		return nil, err
	}
	order := make([]int, len(adjacency))
	for i := range order {
		order[i] = i
	}
	return greedyOrder(adjacency, order), nil
}

// LargestDegreeFirst applies greedy coloring in descending degree order.
// Equal-degree vertices are ordered by increasing vertex number.
func LargestDegreeFirst(g *graph.Graph) (*Assignment, error) {
	adjacency, err := snapshot(g)
	if err != nil {
		return nil, err
	}
	order := make([]int, len(adjacency))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		left, right := order[i], order[j]
		if len(adjacency[left]) != len(adjacency[right]) {
			return len(adjacency[left]) > len(adjacency[right])
		}
		return left < right
	})
	return greedyOrder(adjacency, order), nil
}

// DSATUR repeatedly colors an uncolored vertex adjacent to the most distinct
// neighbor colors. Ties are broken by greater total degree and then by smaller
// vertex number. Each selected vertex receives its smallest available color.
func DSATUR(g *graph.Graph) (*Assignment, error) {
	adjacency, err := snapshot(g)
	if err != nil {
		return nil, err
	}
	n := len(adjacency)
	if n == 0 {
		return &Assignment{colors: []int{}}, nil
	}
	colors := make([]int, n)
	for i := range colors {
		colors[i] = -1
	}
	neighborColors := make([]map[int]struct{}, n)
	numColors := 0
	for range n {
		selected := -1
		for v := range n {
			if colors[v] >= 0 {
				continue
			}
			if selected < 0 || betterDSATUR(adjacency, neighborColors, v, selected) {
				selected = v
			}
		}
		color := 0
		for {
			if _, used := neighborColors[selected][color]; !used {
				break
			}
			color++
		}
		colors[selected] = color
		if color == numColors {
			numColors++
		}
		for _, neighbor := range adjacency[selected] {
			if colors[neighbor] >= 0 {
				continue
			}
			if neighborColors[neighbor] == nil {
				neighborColors[neighbor] = make(map[int]struct{})
			}
			neighborColors[neighbor][color] = struct{}{}
		}
	}
	return &Assignment{colors: colors, numColors: numColors}, nil
}

// Validate checks that colors contains one nonnegative color per vertex, that
// adjacent vertices differ, and that g has no self-loop. Colors need not be
// consecutive. A nil or empty graph requires an empty color slice.
func Validate(g *graph.Graph, colors []int) error {
	adjacency, err := snapshot(g)
	if err != nil {
		return err
	}
	if len(colors) != len(adjacency) {
		return fmt.Errorf("%w: got %d colors for %d vertices", ErrWrongLength, len(colors), len(adjacency))
	}
	for v, color := range colors {
		if color < 0 {
			return fmt.Errorf("%w: vertex %d has color %d", ErrNegativeColor, v, color)
		}
	}
	for v, neighbors := range adjacency {
		for _, neighbor := range neighbors {
			if colors[v] == colors[neighbor] {
				return fmt.Errorf("%w: vertices %d and %d have color %d", ErrConflict, v, neighbor, colors[v])
			}
		}
	}
	return nil
}

func snapshot(g *graph.Graph) ([][]int, error) {
	if g == nil || g.V() == 0 {
		return [][]int{}, nil
	}
	adjacency := make([][]int, g.V())
	for v := range g.V() {
		for neighbor := range g.Adj(v) {
			if neighbor == v {
				return nil, fmt.Errorf("%w: vertex %d", ErrSelfLoop, v)
			}
			adjacency[v] = append(adjacency[v], neighbor)
		}
	}
	return adjacency, nil
}

func greedyOrder(adjacency [][]int, order []int) *Assignment {
	n := len(adjacency)
	colors := make([]int, n)
	for i := range colors {
		colors[i] = -1
	}
	forbidden := make([]int, n)
	numColors := 0
	for step, vertex := range order {
		stamp := step + 1
		for _, neighbor := range adjacency[vertex] {
			if color := colors[neighbor]; color >= 0 {
				forbidden[color] = stamp
			}
		}
		color := 0
		for forbidden[color] == stamp {
			color++
		}
		colors[vertex] = color
		if color == numColors {
			numColors++
		}
	}
	return &Assignment{colors: colors, numColors: numColors}
}

func betterDSATUR(adjacency [][]int, neighborColors []map[int]struct{}, candidate, current int) bool {
	candidateSaturation := len(neighborColors[candidate])
	currentSaturation := len(neighborColors[current])
	if candidateSaturation != currentSaturation {
		return candidateSaturation > currentSaturation
	}
	if len(adjacency[candidate]) != len(adjacency[current]) {
		return len(adjacency[candidate]) > len(adjacency[current])
	}
	return candidate < current
}

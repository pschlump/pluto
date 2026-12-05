/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package astar implements A* goal-directed least-cost search over generic
// comparable nodes. Neighbors are generated lazily, so implicit graphs such as
// grids, puzzles, and state spaces do not need a materialized adjacency list.
//
// Search orders frontier nodes by known path cost g(n) plus heuristic h(n).
// A nil heuristic is the zero heuristic, making the search Dijkstra's algorithm
// with early goal termination. Nonnegative, non-overestimating (admissible)
// heuristics preserve least-cost results. Cheaper routes reopen already expanded
// nodes, so optimality does not require heuristic consistency. An
// overestimating heuristic can return a nonoptimal path; a poor heuristic can
// make A* slower than Dijkstra.
//
// Edge costs and heuristic values must be nonnegative and finite. Overflow to
// infinity is an error rather than a silently incorrect answer. Search has no
// global state and independent calls are safe for concurrent use.
package astar

import (
	"container/heap"
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
)

var (
	ErrNilNeighbors     = errors.New("astar: nil Neighbors function")
	ErrNegativeCost     = errors.New("astar: negative edge cost")
	ErrNonFiniteCost    = errors.New("astar: non-finite edge or path cost")
	ErrInvalidHeuristic = errors.New("astar: heuristic must be nonnegative and finite")
)

// Edge is a lazily discovered neighbor and its nonnegative traversal cost.
type Edge[N comparable] struct {
	Node N
	Cost float64
}

// Neighbors generates outgoing edges from node. Iteration may stop early when
// Search finds an invalid edge. The function must not mutate Search's state;
// independent caller-owned graphs must not be mutated during a search.
type Neighbors[N comparable] func(node N) iter.Seq[Edge[N]]

// Heuristic estimates the remaining cost from node to the goal. Values must be
// nonnegative and finite. A nil Heuristic means zero for every node.
type Heuristic[N comparable] func(node N) float64

// Path is a successful search result. Nodes includes both start and goal.
// Expanded counts calls to Neighbors, including repeated expansion of reopened
// nodes; the returned goal itself is not expanded.
type Path[N comparable] struct {
	Nodes    []N
	Cost     float64
	Expanded int
}

// Search finds a path from start to goal. found is false with a nil error when
// goal is unreachable. Invalid functions, costs, heuristics, and arithmetic
// overflow return errors. If start==goal, no callback is invoked and the result
// contains just start at zero cost.
func Search[N comparable](start, goal N, neighbors Neighbors[N], heuristic Heuristic[N]) (path Path[N], found bool, err error) {
	if start == goal {
		return Path[N]{Nodes: []N{start}}, true, nil
	}
	if neighbors == nil {
		return Path[N]{}, false, ErrNilNeighbors
	}
	if heuristic == nil {
		heuristic = func(N) float64 { return 0 }
	}

	distance := map[N]float64{start: 0}
	previous := make(map[N]N)
	heuristics := make(map[N]float64)
	startHeuristic := heuristic(start)
	if err := validateHeuristic(start, startHeuristic); err != nil {
		return Path[N]{}, false, err
	}
	heuristics[start] = startHeuristic
	frontier := priorityQueue[N]{}
	sequence := uint64(0)
	heap.Push(&frontier, queueItem[N]{node: start, cost: 0, estimate: startHeuristic, sequence: sequence})
	expanded := 0

	for frontier.Len() != 0 {
		current := heap.Pop(&frontier).(queueItem[N])
		known, discovered := distance[current.node]
		if !discovered || current.cost != known {
			continue
		}
		if current.node == goal {
			return Path[N]{Nodes: reconstruct(previous, start, goal), Cost: current.cost, Expanded: expanded}, true, nil
		}
		expanded++
		var iterationErr error
		for edge := range neighbors(current.node) {
			if math.IsNaN(edge.Cost) || math.IsInf(edge.Cost, 0) {
				iterationErr = fmt.Errorf("%w: %v -> %v has cost %g", ErrNonFiniteCost, current.node, edge.Node, edge.Cost)
				break
			}
			if edge.Cost < 0 {
				iterationErr = fmt.Errorf("%w: %v -> %v has cost %g", ErrNegativeCost, current.node, edge.Node, edge.Cost)
				break
			}
			candidate := current.cost + edge.Cost
			if math.IsInf(candidate, 0) || math.IsNaN(candidate) {
				iterationErr = fmt.Errorf("%w: path through %v overflows float64", ErrNonFiniteCost, edge.Node)
				break
			}
			old, exists := distance[edge.Node]
			if exists && candidate >= old {
				continue
			}
			estimate, computed := heuristics[edge.Node]
			if !computed {
				estimate = heuristic(edge.Node)
				if err := validateHeuristic(edge.Node, estimate); err != nil {
					iterationErr = err
					break
				}
				heuristics[edge.Node] = estimate
			}
			priority := candidate + estimate
			if math.IsInf(priority, 0) || math.IsNaN(priority) {
				iterationErr = fmt.Errorf("%w: g+h for %v overflows float64", ErrNonFiniteCost, edge.Node)
				break
			}
			distance[edge.Node] = candidate
			previous[edge.Node] = current.node
			sequence++
			heap.Push(&frontier, queueItem[N]{node: edge.Node, cost: candidate, estimate: priority, sequence: sequence})
		}
		if iterationErr != nil {
			return Path[N]{}, false, iterationErr
		}
	}
	return Path[N]{Expanded: expanded}, false, nil
}

func validateHeuristic[N comparable](node N, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return fmt.Errorf("%w: h(%v)=%g", ErrInvalidHeuristic, node, value)
	}
	return nil
}

func reconstruct[N comparable](previous map[N]N, start, goal N) []N {
	path := []N{goal}
	for path[len(path)-1] != start {
		path = append(path, previous[path[len(path)-1]])
	}
	slices.Reverse(path)
	return path
}

type queueItem[N comparable] struct {
	node     N
	cost     float64
	estimate float64
	sequence uint64
}

type priorityQueue[N comparable] []queueItem[N]

func (q priorityQueue[N]) Len() int { return len(q) }
func (q priorityQueue[N]) Less(a, b int) bool {
	if q[a].estimate != q[b].estimate {
		return q[a].estimate < q[b].estimate
	}
	if q[a].cost != q[b].cost {
		return q[a].cost > q[b].cost
	}
	return q[a].sequence < q[b].sequence
}
func (q priorityQueue[N]) Swap(a, b int)   { q[a], q[b] = q[b], q[a] }
func (q *priorityQueue[N]) Push(value any) { *q = append(*q, value.(queueItem[N])) }
func (q *priorityQueue[N]) Pop() any {
	old := *q
	last := len(old) - 1
	value := old[last]
	var zero queueItem[N]
	old[last] = zero
	*q = old[:last]
	return value
}

// GridPoint is an integer coordinate suitable for grid-based A* searches.
type GridPoint struct {
	X, Y int
}

// Manhattan returns the four-direction Manhattan-distance heuristic to goal.
// It is admissible and consistent when each horizontal/vertical step costs at
// least one. The subtraction is performed without signed-integer overflow.
func Manhattan(goal GridPoint) Heuristic[GridPoint] {
	return func(node GridPoint) float64 {
		return float64(unsignedDifference(node.X, goal.X)) + float64(unsignedDifference(node.Y, goal.Y))
	}
}

func unsignedDifference(a, b int) uint64 {
	if a >= b {
		return uint64(a) - uint64(b)
	}
	return uint64(b) - uint64(a)
}

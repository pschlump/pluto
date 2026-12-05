/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package astar_test

import (
	"errors"
	"iter"
	"math"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/astar"
	"github.com/pschlump/pluto/generic_graph"
)

func TestStartGoalUnreachableAndNil(t *testing.T) {
	path, found, err := astar.Search(1, 1, nil, nil)
	if err != nil || !found || path.Cost != 0 || path.Expanded != 0 || !reflect.DeepEqual(path.Nodes, []int{1}) {
		t.Fatalf("start==goal: %+v %t %v", path, found, err)
	}
	if _, _, err := astar.Search(1, 2, nil, nil); !errors.Is(err, astar.ErrNilNeighbors) {
		t.Fatalf("nil neighbors error=%v", err)
	}
	empty := func(int) iter.Seq[astar.Edge[int]] { return func(func(astar.Edge[int]) bool) {} }
	path, found, err = astar.Search(1, 2, empty, nil)
	if err != nil || found || path.Expanded != 1 {
		t.Fatalf("unreachable: %+v %t %v", path, found, err)
	}
}

func TestInconsistentAdmissibleHeuristicReopens(t *testing.T) {
	edges := map[string][]astar.Edge[string]{
		"S": {{Node: "A", Cost: 2}, {Node: "B", Cost: 5}},
		"A": {{Node: "C", Cost: 2}},
		"B": {{Node: "C", Cost: 1}},
		"C": {{Node: "G", Cost: 3}},
	}
	neighbors := func(node string) iter.Seq[astar.Edge[string]] { return slicesValues(edges[node]) }
	heuristics := map[string]float64{"S": 7, "A": 5, "B": 0, "C": 0, "G": 0}
	path, found, err := astar.Search("S", "G", neighbors, func(node string) float64 { return heuristics[node] })
	if err != nil || !found || path.Cost != 7 || path.Expanded != 5 {
		t.Fatalf("path=%+v found=%t err=%v", path, found, err)
	}
	if !reflect.DeepEqual(path.Nodes, []string{"S", "A", "C", "G"}) {
		t.Fatalf("nodes=%v", path.Nodes)
	}
}

func TestInvalidInputs(t *testing.T) {
	oneEdge := func(cost float64) astar.Neighbors[int] {
		return func(int) iter.Seq[astar.Edge[int]] {
			return func(yield func(astar.Edge[int]) bool) { yield(astar.Edge[int]{Node: 2, Cost: cost}) }
		}
	}
	for _, test := range []struct {
		cost float64
		want error
	}{{-1, astar.ErrNegativeCost}, {math.NaN(), astar.ErrNonFiniteCost}, {math.Inf(1), astar.ErrNonFiniteCost}} {
		if _, _, err := astar.Search(1, 2, oneEdge(test.cost), nil); !errors.Is(err, test.want) {
			t.Errorf("cost=%g error=%v want=%v", test.cost, err, test.want)
		}
	}
	for _, value := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, _, err := astar.Search(1, 2, oneEdge(1), func(int) float64 { return value }); !errors.Is(err, astar.ErrInvalidHeuristic) {
			t.Errorf("heuristic=%g error=%v", value, err)
		}
	}
	if _, _, err := astar.Search(1, 2, oneEdge(math.MaxFloat64), func(int) float64 {
		return 0
	}); err != nil {
		t.Fatal(err)
	}
	overflowEdges := func(node int) iter.Seq[astar.Edge[int]] {
		return func(yield func(astar.Edge[int]) bool) {
			if node == 1 {
				yield(astar.Edge[int]{Node: 3, Cost: math.MaxFloat64})
				yield(astar.Edge[int]{Node: 2, Cost: 1})
			} else if node == 2 {
				yield(astar.Edge[int]{Node: 3, Cost: 1})
			}
		}
	}
	if _, _, err := astar.Search(1, 3, overflowEdges, nil); err != nil {
		t.Fatal("finite alternate path rejected", err)
	}
	if _, _, err := astar.Search(1, 2, oneEdge(math.MaxFloat64), func(node int) float64 {
		if node == 2 {
			return math.MaxFloat64
		}
		return 0
	}); !errors.Is(err, astar.ErrNonFiniteCost) {
		t.Fatalf("g+h overflow error=%v", err)
	}
	pathOverflow := func(node int) iter.Seq[astar.Edge[int]] {
		return func(yield func(astar.Edge[int]) bool) {
			yield(astar.Edge[int]{Node: node + 1, Cost: math.MaxFloat64})
		}
	}
	if _, _, err := astar.Search(1, 3, pathOverflow, nil); !errors.Is(err, astar.ErrNonFiniteCost) {
		t.Fatalf("path overflow error=%v", err)
	}
}

func TestManhattanReducesGridExpansions(t *testing.T) {
	goal := astar.GridPoint{X: 19, Y: 19}
	guided, found, err := astar.Search(astar.GridPoint{}, goal, gridNeighbors(20), astar.Manhattan(goal))
	if err != nil || !found {
		t.Fatal(found, err)
	}
	plain, found, err := astar.Search(astar.GridPoint{}, goal, gridNeighbors(20), nil)
	if err != nil || !found {
		t.Fatal(found, err)
	}
	if guided.Cost != plain.Cost || guided.Expanded >= plain.Expanded {
		t.Fatalf("guided cost/expansions=%g/%d zero=%g/%d", guided.Cost, guided.Expanded, plain.Cost, plain.Expanded)
	}
}

func TestValueGraphAdapter(t *testing.T) {
	graph := generic_graph.NewValueGraph[string, float64](true, false)
	for _, node := range []string{"a", "b", "c"} {
		if err := graph.AddNode(node); err != nil {
			t.Fatal(err)
		}
	}
	if err := graph.AddEdge("a", "b", 2); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddEdge("b", "c", 3); err != nil {
		t.Fatal(err)
	}
	path, found, err := astar.Search("a", "c", astar.ValueGraphNeighbors(graph), nil)
	if err != nil || !found || path.Cost != 5 || !reflect.DeepEqual(path.Nodes, []string{"a", "b", "c"}) {
		t.Fatalf("path=%+v found=%t err=%v", path, found, err)
	}
}

func slicesValues[T any](values []T) iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, value := range values {
			if !yield(value) {
				return
			}
		}
	}
}

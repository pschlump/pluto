package astar_test

import (
	"iter"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/pschlump/pluto/astar"
	"github.com/pschlump/pluto/dijkstra"
)

func TestDifferentialDijkstra(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	for trial := 0; trial < 200; trial++ {
		vertices := 2 + rng.IntN(25)
		graph := dijkstra.NewEdgeWeightedDigraph(vertices)
		adjacency := make([][]astar.Edge[int], vertices)
		for range rng.IntN(vertices * 5) {
			from, to := rng.IntN(vertices), rng.IntN(vertices)
			cost := float64(rng.IntN(20))
			graph.AddEdge(dijkstra.DirectedEdge{From: from, To: to, Weight: cost})
			adjacency[from] = append(adjacency[from], astar.Edge[int]{Node: to, Cost: cost})
		}
		start, goal := rng.IntN(vertices), rng.IntN(vertices)
		neighbors := func(node int) iter.Seq[astar.Edge[int]] { return slicesValues(adjacency[node]) }
		path, found, err := astar.Search(start, goal, neighbors, nil)
		if err != nil {
			t.Fatal(err)
		}
		reference := dijkstra.NewDijkstraSP(graph, start)
		if found != reference.HasPathTo(goal) {
			t.Fatalf("trial=%d found=%t reference=%t", trial, found, reference.HasPathTo(goal))
		}
		if !found {
			continue
		}
		if math.Abs(path.Cost-reference.DistTo(goal)) > 1e-12 {
			t.Fatalf("trial=%d cost=%g reference=%g", trial, path.Cost, reference.DistTo(goal))
		}
		if path.Nodes[0] != start || path.Nodes[len(path.Nodes)-1] != goal {
			t.Fatalf("bad endpoints: %v", path.Nodes)
		}
		cost := 0.0
		for n := 1; n < len(path.Nodes); n++ {
			minimum := math.Inf(1)
			for _, edge := range adjacency[path.Nodes[n-1]] {
				if edge.Node == path.Nodes[n] && edge.Cost < minimum {
					minimum = edge.Cost
				}
			}
			if math.IsInf(minimum, 1) {
				t.Fatalf("non-edge in path: %v", path.Nodes)
			}
			cost += minimum
		}
		if start != goal && math.Abs(cost-path.Cost) > 1e-12 {
			t.Fatalf("path cost sum=%g recorded=%g path=%v", cost, path.Cost, path.Nodes)
		}
	}
}

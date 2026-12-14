package verification_test

import (
	"testing"

	"github.com/pschlump/pluto/assignment_problem"
	"github.com/pschlump/pluto/bipartite"
	"github.com/pschlump/pluto/dijkstra"
	"github.com/pschlump/pluto/global_mincut"
	"github.com/pschlump/pluto/graph"
	"github.com/pschlump/pluto/maxflow"
)

func TestPhase24GlobalMincutCertificate(t *testing.T) {
	g := dijkstra.NewEdgeWeightedGraph(5)
	edges := []dijkstra.Edge{
		{V: 0, W: 1, Weight: 8}, {V: 1, W: 2, Weight: 8}, {V: 2, W: 0, Weight: 8},
		{V: 2, W: 3, Weight: 2}, {V: 3, W: 4, Weight: 7}, {V: 4, W: 3, Weight: 7},
		{V: 2, W: 3, Weight: 1}, {V: 0, W: 0, Weight: 100},
	}
	for _, e := range edges {
		g.AddEdge(e)
	}
	cut := global_mincut.NewGlobalMincut(g)
	if cut.Weight() != 3 {
		t.Fatalf("minimum cut weight = %v, want 3", cut.Weight())
	}
	if len(cut.Cut()) == 0 || len(cut.Cut()) == g.V() {
		t.Fatalf("cut is not a proper nonempty side: %v", cut.Cut())
	}
	var crossing float64
	for _, e := range edges {
		if e.V != e.W && cut.InCut(e.V) != cut.InCut(e.W) {
			crossing += e.Weight
		}
	}
	if crossing != cut.Weight() {
		t.Fatalf("certificate weight = %v, reported %v", crossing, cut.Weight())
	}
}

func TestPhase24MaxflowCertificates(t *testing.T) {
	g := maxflow.NewFlowNetwork(6)
	edges := [][3]int{{0, 1, 3}, {0, 2, 2}, {1, 2, 1}, {1, 3, 2}, {2, 3, 4}, {3, 4, 3}, {2, 5, 2}, {4, 5, 4}, {1, 4, 1}}
	for _, e := range edges {
		g.AddEdge(e[0], e[1], float64(e[2]))
	}
	ff := maxflow.NewFordFulkerson(g, 0, 5)
	if ff.Value() != 5 {
		t.Fatalf("max flow = %v, want 5", ff.Value())
	}
	balance := make([]float64, g.V())
	var cutCapacity float64
	for _, e := range ff.Edges() {
		if e.Flow < 0 || e.Flow > e.Capacity {
			t.Fatalf("edge violates capacity bounds: %+v", e)
		}
		balance[e.From] -= e.Flow
		balance[e.To] += e.Flow
		if ff.InMinCut(e.From) && !ff.InMinCut(e.To) {
			cutCapacity += e.Capacity
		}
	}
	for v, b := range balance {
		want := 0.0
		if v == 0 {
			want = -ff.Value()
		} else if v == 5 {
			want = ff.Value()
		}
		if b != want {
			t.Errorf("flow balance at %d = %v, want %v", v, b, want)
		}
	}
	if cutCapacity != ff.Value() {
		t.Fatalf("min-cut capacity = %v, flow value = %v", cutCapacity, ff.Value())
	}
}

func TestPhase24MatchingCertificate(t *testing.T) {
	g := graph.NewGraph(8)
	for _, e := range [][2]int{{0, 4}, {0, 5}, {1, 4}, {1, 6}, {2, 5}, {2, 7}, {3, 6}, {3, 7}} {
		g.AddEdge(e[0], e[1])
	}
	matching := bipartite.NewHopcroftKarp(g)
	if matching.Cardinality() != 4 {
		t.Fatalf("matching size = %d, want 4", matching.Cardinality())
	}
	seen := make([]bool, g.V())
	for v := 0; v < g.V(); v++ {
		w := matching.Mate(v)
		if w < 0 || matching.Mate(w) != v {
			t.Fatalf("invalid mutual mate for %d: %d", v, w)
		}
		if w < v {
			continue
		}
		if seen[v] || seen[w] {
			t.Fatalf("vertex reused in matching at %d: %d", v, w)
		}
		seen[v], seen[w] = true, true
		found := false
		for next := range g.Adj(v) {
			found = found || next == w
		}
		if !found {
			t.Fatalf("matched edge %d-%d absent from graph", v, w)
		}
	}
}

func TestPhase24AssignmentPrimalDualCertificate(t *testing.T) {
	weights := [][]float64{{9, 2, 7, 8}, {6, 4, 3, 7}, {5, 8, 1, 8}, {7, 6, 9, 4}}
	assignment := assignment_problem.NewAssignmentProblem(weights)
	seen := make([]bool, 4)
	var weight, dual float64
	for i := range weights {
		j := assignment.Sol(i)
		if j < 0 || j >= 4 || seen[j] || assignment.RowOf(j) != i {
			t.Fatalf("invalid assignment row %d column %d", i, j)
		}
		seen[j] = true
		weight += weights[i][j]
		dual += assignment.DualRow(i) + assignment.DualCol(j)
		if assignment.DualRow(i)+assignment.DualCol(j) != weights[i][j] {
			t.Errorf("matched dual constraint is not tight at %d,%d", i, j)
		}
	}
	if weight != assignment.Weight() || dual != weight || weight != 13 {
		t.Fatalf("primal/dual weights = %v/%v/%v, want 13", weight, dual, assignment.Weight())
	}
	for i := range weights {
		for j := range weights[i] {
			if assignment.DualRow(i)+assignment.DualCol(j) > weights[i][j] {
				t.Errorf("dual constraint violated at %d,%d", i, j)
			}
		}
	}
}

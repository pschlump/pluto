/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"fmt"
	"iter"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/digraph"
	"github.com/pschlump/pluto/graph"
	"github.com/pschlump/pluto/internal/testgraphs"
	"github.com/pschlump/pluto/symbol_graph"
)

func p21Adj(seq iter.Seq[int]) []int {
	var out []int
	for v := range seq {
		out = append(out, v)
	}
	return out
}

func p21CheckWalk(t *testing.T, walk []int, hasEdge func(int, int) bool) {
	t.Helper()
	if len(walk) < 2 || walk[0] != walk[len(walk)-1] {
		t.Fatalf("invalid closed walk %v", walk)
	}
	for i := 0; i+1 < len(walk); i++ {
		if !hasEdge(walk[i], walk[i+1]) {
			t.Fatalf("non-edge %d->%d in walk %v", walk[i], walk[i+1], walk)
		}
	}
}

func TestPhase21UndirectedInvariants(t *testing.T) {
	rng := rand.New(rand.NewSource(2111))
	for trial := 0; trial < 150; trial++ {
		n := 1 + rng.Intn(9)
		g := graph.NewGraph(n)
		type edge struct{ v, w int }
		var edges []edge
		for j := 0; j < 3*n; j++ {
			v, w := rng.Intn(n), rng.Intn(n)
			if rng.Intn(3) > 0 {
				g.AddEdge(v, w)
				edges = append(edges, edge{v, w})
			}
		}
		if g.E() != len(edges) {
			t.Fatalf("trial %d: E=%d want %d", trial, g.E(), len(edges))
		}
		for _, e := range edges {
			if !g.HasEdge(e.v, e.w) || !g.HasEdge(e.w, e.v) {
				t.Fatalf("trial %d: missing reverse adjacency for %+v", trial, e)
			}
		}
		for s := 0; s < n; s++ {
			bfs := graph.NewBFSPaths(g, s)
			dfs := graph.NewDFSPaths(g, s)
			cc := graph.NewCC(g)
			for v := 0; v < n; v++ {
				if bfs.HasPathTo(v) != dfs.HasPathTo(v) || bfs.HasPathTo(v) != cc.Connected(s, v) {
					t.Fatalf("trial %d: reachability disagreement %d->%d", trial, s, v)
				}
				path, ok := bfs.PathTo(v)
				d, dok := bfs.DistTo(v)
				if ok != dok || ok && (len(path) != d+1 || path[0] != s || path[len(path)-1] != v) {
					t.Fatalf("trial %d: bad shortest path certificate %d->%d: %v %d", trial, s, v, path, d)
				}
				for i := 0; i+1 < len(path); i++ {
					if !g.HasEdge(path[i], path[i+1]) {
						t.Fatalf("trial %d: path uses non-edge: %v", trial, path)
					}
				}
			}
		}
		colors := graph.NewTwoColor(g)
		if colors.IsBipartite() {
			for _, e := range edges {
				a, _ := colors.Color(e.v)
				b, _ := colors.Color(e.w)
				if a == b {
					t.Fatalf("trial %d: bipartite certificate violates %+v", trial, e)
				}
			}
		}
		if cycle := graph.NewCycle(g); cycle.HasCycle() {
			p21CheckWalk(t, cycle.Cycle(), g.HasEdge)
		}
	}
}

func TestPhase21DirectedInvariants(t *testing.T) {
	rng := rand.New(rand.NewSource(2121))
	for trial := 0; trial < 150; trial++ {
		n := 1 + rng.Intn(9)
		g := digraph.NewDigraph(n)
		for j := 0; j < 3*n; j++ {
			g.AddEdge(rng.Intn(n), rng.Intn(n))
		}
		indeg := make([]int, n)
		for v := 0; v < n; v++ {
			for _, w := range p21Adj(g.Adj(v)) {
				indeg[w]++
				if !g.Reverse().HasEdge(w, v) {
					t.Fatalf("trial %d: reverse missing %d->%d", trial, w, v)
				}
			}
		}
		for v := 0; v < n; v++ {
			d, _ := g.InDegree(v)
			if d != indeg[v] {
				t.Fatalf("trial %d: indegree[%d]=%d want %d", trial, v, d, indeg[v])
			}
		}
		closure := digraph.NewTransitiveClosure(g)
		kosaraju := digraph.NewKosarajuSCC(g)
		tarjan := digraph.NewTarjanSCC(g)
		gabow := digraph.NewGabowSCC(g)
		for v := 0; v < n; v++ {
			if !closure.Reachable(v, v) {
				t.Fatalf("trial %d: reflexive closure missing %d", trial, v)
			}
			for w := 0; w < n; w++ {
				want := closure.Reachable(v, w) && closure.Reachable(w, v)
				if kosaraju.StronglyConnected(v, w) != want || tarjan.StronglyConnected(v, w) != want || gabow.StronglyConnected(v, w) != want {
					t.Fatalf("trial %d: SCC disagreement at %d,%d want %v", trial, v, w, want)
				}
			}
		}
	}

	for trial := 0; trial < 100; trial++ {
		n := 1 + rng.Intn(12)
		g := digraph.NewDigraph(n)
		for v := 0; v < n; v++ {
			for w := v + 1; w < n; w++ {
				if rng.Intn(3) == 0 {
					g.AddEdge(v, w)
				}
			}
		}
		order := digraph.NewTopological(g).Order()
		if len(order) != n {
			t.Fatalf("DAG trial %d: no topological order", trial)
		}
		pos := make([]int, n)
		for i, v := range order {
			pos[v] = i
		}
		for v := 0; v < n; v++ {
			for _, w := range p21Adj(g.Adj(v)) {
				if pos[v] >= pos[w] {
					t.Fatalf("DAG trial %d: order violates %d->%d", trial, v, w)
				}
			}
		}
	}
}

func TestPhase21GeneratedGraphOracles(t *testing.T) {
	rng := rand.New(rand.NewSource(2131))
	bipartite := testgraphs.Bipartite(rng, 4, 5, 12)
	g := graph.NewGraph(bipartite.V)
	for _, e := range bipartite.Edges {
		g.AddEdge(e[0], e[1])
	}
	colors := graph.NewTwoColor(g)
	if !colors.IsBipartite() {
		t.Fatal("generated bipartite graph rejected")
	}
	for v := 0; v < bipartite.V; v++ {
		color, _ := colors.Color(v)
		if color != (v >= bipartite.V1) {
			t.Fatalf("generated bipartition color mismatch at %d", v)
		}
	}

	strong := testgraphs.Strong(rng, 12, 35, 4)
	dg := digraph.NewDigraph(strong.V)
	for _, e := range strong.Edges {
		dg.AddEdge(e[0], e[1])
	}
	scc := digraph.NewTarjanSCC(dg)
	if scc.Count() != 4 {
		t.Fatalf("generated SCC count %d want 4", scc.Count())
	}
	for v := 0; v < strong.V; v++ {
		for w := 0; w < strong.V; w++ {
			if scc.StronglyConnected(v, w) != (strong.Label[v] == strong.Label[w]) {
				t.Fatalf("generated SCC oracle mismatch at %d,%d", v, w)
			}
		}
	}

	generated := testgraphs.EulerianCycle(rng, 8, 20)
	eg := graph.NewGraph(generated.V)
	for _, e := range generated.Edges {
		eg.AddEdge(e[0], e[1])
	}
	walk := graph.NewEulerianCycle(eg).Cycle()
	if len(walk) != len(generated.Edges)+1 {
		t.Fatalf("generated Eulerian cycle length %d want %d", len(walk), len(generated.Edges)+1)
	}
	p21CheckWalk(t, walk, eg.HasEdge)
}

func TestPhase21EulerAndSymbolCertificates(t *testing.T) {
	g := graph.NewGraph(3)
	g.AddEdge(0, 1)
	g.AddEdge(1, 2)
	g.AddEdge(2, 0)
	cycle := graph.NewEulerianCycle(g)
	if !cycle.HasEulerianCycle() {
		t.Fatal("triangle has an Eulerian cycle")
	}
	p21CheckWalk(t, cycle.Cycle(), g.HasEdge)
	if len(cycle.Cycle()) != g.E()+1 {
		t.Fatalf("Eulerian cycle length %d want %d", len(cycle.Cycle()), g.E()+1)
	}
	g.AddEdge(0, 1)
	if graph.NewEulerianCycle(g).HasEulerianCycle() {
		t.Fatal("odd-degree vertices must reject Eulerian cycle")
	}

	lines := []string{"JFK MCO ORD", "MCO JFK", "ATL", ""}
	sg := symbol_graph.NewSymbolGraph(lines, " ")
	if sg.Graph().V() != 4 || sg.Graph().E() != 3 {
		t.Fatalf("symbol graph V/E = %d/%d", sg.Graph().V(), sg.Graph().E())
	}
	for i, name := range []string{"JFK", "MCO", "ORD", "ATL"} {
		index, ok := sg.Index(name)
		if !ok || index != i {
			t.Fatalf("Index(%q)=%d,%v want %d,true", name, index, ok, i)
		}
		got, ok := sg.Name(index)
		if !ok || got != name {
			t.Fatalf("Name(%d)=%q,%v want %q,true", index, got, ok, name)
		}
	}
	if _, ok := sg.Index("LAX"); ok {
		t.Fatal("unknown name received an index")
	}
	sd := symbol_graph.NewSymbolDigraph(lines, " ")
	for _, e := range [][2]int{{0, 1}, {0, 2}, {1, 0}} {
		if !sd.Digraph().HasEdge(e[0], e[1]) {
			t.Fatal(fmt.Sprintf("missing symbol digraph edge %v", e))
		}
	}
	if sd.Digraph().HasEdge(2, 0) {
		t.Fatal("symbol digraph unexpectedly reversed ORD->JFK")
	}
}

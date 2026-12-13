/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/pschlump/pluto/bellman_ford"
	"github.com/pschlump/pluto/dijkstra"
	"github.com/pschlump/pluto/floyd_warshall"
	"github.com/pschlump/pluto/mst"
)

func phase23DirectedGraph(edges ...dijkstra.DirectedEdge) *dijkstra.EdgeWeightedDigraph {
	n := 0
	for _, e := range edges {
		n = max(n, e.From+1, e.To+1)
	}
	g := dijkstra.NewEdgeWeightedDigraph(max(1, n))
	for _, e := range edges {
		if !g.AddEdge(e) {
			panic("invalid directed fixture")
		}
	}
	return g
}

func phase23CheckDirectedPath(t *testing.T, s, w int, dist float64, path []dijkstra.DirectedEdge) {
	t.Helper()
	if math.IsInf(dist, 1) {
		if path != nil {
			t.Fatalf("unreachable %d->%d has path %v", s, w, path)
		}
		return
	}
	if path == nil {
		t.Fatalf("reachable %d->%d has nil path", s, w)
	}
	at, sum := s, 0.0
	for _, e := range path {
		if e.From != at {
			t.Fatalf("discontinuous path at %d: %v", at, path)
		}
		at = e.To
		sum += e.Weight
	}
	if at != w || sum != dist {
		t.Fatalf("path endpoint/weight %d/%v, want %d/%v: %v", at, sum, w, dist, path)
	}
}

func phase23CheckCycle(t *testing.T, cycle []dijkstra.DirectedEdge) {
	t.Helper()
	if len(cycle) == 0 {
		t.Fatal("empty negative-cycle certificate")
	}
	sum := 0.0
	for i, e := range cycle {
		if e.To != cycle[(i+1)%len(cycle)].From {
			t.Fatalf("cycle is discontinuous: %v", cycle)
		}
		sum += e.Weight
	}
	if sum >= 0 {
		t.Fatalf("cycle weight is %v: %v", sum, cycle)
	}
}

func TestPhase23ShortestPathCertificates(t *testing.T) {
	g := phase23DirectedGraph(
		dijkstra.DirectedEdge{From: 0, To: 1, Weight: 7},
		dijkstra.DirectedEdge{From: 0, To: 2, Weight: 2},
		dijkstra.DirectedEdge{From: 2, To: 1, Weight: 1},
		dijkstra.DirectedEdge{From: 1, To: 3, Weight: 2},
		dijkstra.DirectedEdge{From: 2, To: 3, Weight: 9},
	)
	d := dijkstra.NewDijkstraSP(g, 0)
	bf := bellman_ford.NewBellmanFordSP(g, 0)
	sp := bellman_ford.NewAcyclicSP(g, 0)
	lp := bellman_ford.NewAcyclicLP(g, 0)
	fw := floyd_warshall.NewFloydWarshall(g)
	wantDist := []float64{0, 3, 2, 5}
	for w, want := range wantDist {
		if d.DistTo(w) != want || bf.DistTo(w) != want || sp.DistTo(w) != want || fw.Dist(0, w) != want {
			t.Fatalf("distance to %d: Dijkstra %v Bellman-Ford %v DAG %v Floyd %v, want %v", w, d.DistTo(w), bf.DistTo(w), sp.DistTo(w), fw.Dist(0, w), want)
		}
		phase23CheckDirectedPath(t, 0, w, d.DistTo(w), d.PathTo(w))
		phase23CheckDirectedPath(t, 0, w, bf.DistTo(w), bf.PathTo(w))
		phase23CheckDirectedPath(t, 0, w, sp.DistTo(w), sp.PathTo(w))
		phase23CheckDirectedPath(t, 0, w, fw.Dist(0, w), fw.Path(0, w))
	}
	if d.PathTo(0) == nil || len(d.PathTo(0)) != 0 || fw.Path(0, 0) == nil {
		t.Fatal("source-to-source path must be empty and non-nil")
	}
	if lp.DistTo(3) != 11 {
		t.Fatalf("longest 0->3 is %v, want 11", lp.DistTo(3))
	}
	phase23CheckDirectedPath(t, 0, 3, lp.DistTo(3), lp.PathTo(3))
	g.AddEdge(dijkstra.DirectedEdge{From: 0, To: 3, Weight: 1})
	if d.DistTo(3) != 5 || bf.DistTo(3) != 5 || sp.DistTo(3) != 5 || fw.Dist(0, 3) != 5 {
		t.Fatal("a query changed after its source graph was mutated")
	}
}

func TestPhase23UndirectedShortestPath(t *testing.T) {
	g := dijkstra.NewEdgeWeightedGraph(4)
	for _, e := range []dijkstra.Edge{{V: 0, W: 1, Weight: 5}, {V: 0, W: 2, Weight: 1}, {V: 2, W: 1, Weight: 1}, {V: 1, W: 3, Weight: 2}} {
		g.AddEdge(e)
	}
	sp := dijkstra.NewDijkstraUndirectedSP(g, 3)
	if sp.DistTo(0) != 4 {
		t.Fatalf("undirected distance is %v, want 4", sp.DistTo(0))
	}
	path := sp.PathTo(0)
	at, sum := 3, 0.0
	for _, e := range path {
		if e.V != at && e.W != at {
			t.Fatalf("undirected path is discontinuous: %v", path)
		}
		at = e.Other(at)
		sum += e.Weight
	}
	if at != 0 || sum != sp.DistTo(0) {
		t.Fatalf("invalid undirected path %v", path)
	}
}

func TestPhase23NegativeCycleCertificates(t *testing.T) {
	g := phase23DirectedGraph(
		dijkstra.DirectedEdge{From: 0, To: 1, Weight: 1},
		dijkstra.DirectedEdge{From: 1, To: 2, Weight: -4},
		dijkstra.DirectedEdge{From: 2, To: 1, Weight: 1},
	)
	bf := bellman_ford.NewBellmanFordSP(g, 0)
	if !bf.HasNegativeCycle() {
		t.Fatal("Bellman-Ford missed reachable negative cycle")
	}
	phase23CheckCycle(t, bf.NegativeCycle())
	for _, name := range []string{"DistTo", "PathTo"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("Bellman-Ford %s did not panic on negative cycle", name)
				}
			}()
			if name == "DistTo" {
				bf.DistTo(2)
			} else {
				bf.PathTo(2)
			}
		}()
	}
	fw := floyd_warshall.NewFloydWarshall(g)
	if !fw.HasNegativeCycle() {
		t.Fatal("Floyd-Warshall missed negative cycle")
	}
	phase23CheckCycle(t, fw.NegativeCycle())
	unreachable := phase23DirectedGraph(
		dijkstra.DirectedEdge{From: 0, To: 1, Weight: 1},
		dijkstra.DirectedEdge{From: 2, To: 3, Weight: -2},
		dijkstra.DirectedEdge{From: 3, To: 2, Weight: 1},
	)
	if bellman_ford.NewBellmanFordSP(unreachable, 0).HasNegativeCycle() {
		t.Fatal("source-rooted Bellman-Ford reported unreachable cycle")
	}
	if !floyd_warshall.NewFloydWarshall(unreachable).HasNegativeCycle() {
		t.Fatal("Floyd-Warshall must detect a cycle anywhere in the graph")
	}
}

func TestPhase23WeightAndDAGPreconditions(t *testing.T) {
	negative := phase23DirectedGraph(dijkstra.DirectedEdge{From: 0, To: 1, Weight: -1})
	for _, constructor := range []func(){
		func() { dijkstra.NewDijkstraSP(negative, 0) },
		func() { dijkstra.NewDijkstraAllPairsSP(negative) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("Dijkstra accepted a negative weight")
				}
			}()
			constructor()
		}()
	}
	for _, weight := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("Floyd-Warshall accepted %v", weight)
				}
			}()
			floyd_warshall.NewFloydWarshall(phase23DirectedGraph(dijkstra.DirectedEdge{From: 0, To: 1, Weight: weight}))
		}()
	}
	cyclic := phase23DirectedGraph(dijkstra.DirectedEdge{From: 0, To: 1}, dijkstra.DirectedEdge{From: 1, To: 0})
	for _, constructor := range []func(){func() { bellman_ford.NewAcyclicSP(cyclic, 0) }, func() { bellman_ford.NewAcyclicLP(cyclic, 0) }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Fatal("DAG algorithm accepted a cycle")
				}
			}()
			constructor()
		}()
	}
}

type phase23Tree struct {
	weight float64
	len    int
	edges  []dijkstra.Edge
}

func phase23ForestOracle(n int, edges []dijkstra.Edge) float64 {
	best := math.Inf(1)
	for mask := 0; mask < 1<<len(edges); mask++ {
		parent := make([]int, n)
		for i := range parent {
			parent[i] = i
		}
		var find func(int) int
		find = func(v int) int {
			if parent[v] != v {
				parent[v] = find(parent[v])
			}
			return parent[v]
		}
		weight, count, valid := 0.0, 0, true
		for i, e := range edges {
			if mask&(1<<i) == 0 {
				continue
			}
			rv, rw := find(e.V), find(e.W)
			if rv == rw {
				valid = false
				break
			}
			parent[rv] = rw
			weight += e.Weight
			count++
		}
		if !valid {
			continue
		}
		for _, e := range edges {
			if find(e.V) != find(e.W) {
				valid = false
				break
			}
		}
		if valid && count == n-len(func() map[int]bool {
			roots := map[int]bool{}
			for v := 0; v < n; v++ {
				roots[find(v)] = true
			}
			return roots
		}()) && weight < best {
			best = weight
		}
	}
	return best
}

func phase23CheckForest(t *testing.T, n int, tree phase23Tree) {
	t.Helper()
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(v int) int {
		if parent[v] != v {
			parent[v] = find(parent[v])
		}
		return parent[v]
	}
	weight := 0.0
	for _, e := range tree.edges {
		rv, rw := find(e.V), find(e.W)
		if rv == rw {
			t.Fatalf("forest contains cycle: %v", tree.edges)
		}
		parent[rv] = rw
		weight += e.Weight
	}
	if len(tree.edges) != tree.len || weight != tree.weight {
		t.Fatalf("forest certificate count/weight mismatch: %v %v %v", tree.len, len(tree.edges), tree.weight)
	}
}

func TestPhase23MinimumSpanningForestOracle(t *testing.T) {
	rng := rand.New(rand.NewSource(2304))
	for trial := 0; trial < 25; trial++ {
		n := 1 + rng.Intn(6)
		g := dijkstra.NewEdgeWeightedGraph(n)
		var edges []dijkstra.Edge
		for len(edges) < 10 && rng.Intn(4) != 0 {
			e := dijkstra.Edge{V: rng.Intn(n), W: rng.Intn(n), Weight: float64(rng.Intn(15) - 5)}
			edges = append(edges, e)
			g.AddEdge(e)
		}
		want := phase23ForestOracle(n, edges)
		lazy := mst.NewLazyPrimMST(g)
		eager := mst.NewPrimMST(g)
		kruskal := mst.NewKruskalMST(g)
		boruvka := mst.NewBoruvkaMST(g)
		results := []phase23Tree{
			{lazy.Weight(), lazy.Len(), lazy.Edges()},
			{eager.Weight(), eager.Len(), eager.Edges()},
			{kruskal.Weight(), kruskal.Len(), kruskal.Edges()},
			{boruvka.Weight(), boruvka.Len(), boruvka.Edges()},
		}
		for i, tree := range results {
			if tree.weight != want {
				t.Fatalf("trial %d algorithm %d weight %v, exhaustive forest %v; edges %v", trial, i, tree.weight, want, edges)
			}
			phase23CheckForest(t, n, tree)
		}
		if !slices.IsSortedFunc(kruskal.Edges(), func(a, b dijkstra.Edge) int { return int(a.Weight - b.Weight) }) {
			t.Fatal("Kruskal edges are not in ascending weight order")
		}
		g.AddEdge(dijkstra.Edge{V: 0, W: n - 1, Weight: -100})
		for _, weight := range []float64{lazy.Weight(), eager.Weight(), kruskal.Weight(), boruvka.Weight()} {
			if weight != want {
				t.Fatal("MST snapshot changed after graph mutation")
			}
		}
	}
}

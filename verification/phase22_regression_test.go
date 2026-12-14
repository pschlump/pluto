/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"errors"
	"iter"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/generic_graph"
)

func p22Nodes(t *testing.T, g interface{ AddNode(int) error }, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		if err := g.AddNode(i); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPhase22StableIDsAndIndexThreshold(t *testing.T) {
	g := generic_graph.NewGraph[int](true, true)
	p22Nodes(t, g, 3)
	for _, e := range [][2]int{{0, 1}, {1, 2}, {2, 0}} {
		if err := g.AddEdge(e[0], e[1]); err != nil {
			t.Fatal(err)
		}
	}
	before := g.Dense()
	if id, ok := before.NodeID(1); !ok || id != 1 {
		t.Fatalf("initial ID = %d,%v", id, ok)
	}
	if err := g.RemoveNode(1); err != nil {
		t.Fatal(err)
	}
	if g.EdgeCount() != 1 || g.HasEdge(0, 1) || g.HasEdge(1, 2) {
		t.Fatal("removed node left an incident edge")
	}
	if err := g.AddNode(1); err != nil {
		t.Fatal(err)
	}
	after := g.Dense()
	if id, ok := after.NodeID(1); !ok || id != 2 {
		t.Fatalf("reinserted dense ID = %d,%v; want contiguous ID 2", id, ok)
	}
	if got := after.Nodes(); !reflect.DeepEqual(got, []int{0, 2, 1}) {
		t.Fatalf("stable insertion order = %v", got)
	}

	indexed := generic_graph.NewGraph[int](true, false)
	p22Nodes(t, indexed, 25)
	for v := 1; v <= 20; v++ {
		if err := indexed.AddEdge(0, v); err != nil {
			t.Fatal(err)
		}
		for w := 1; w <= v; w++ {
			if !indexed.HasEdge(0, w) {
				t.Fatalf("lost indexed edge 0->%d at degree %d", w, v)
			}
			if indexed.HasEdge(w, 0) {
				t.Fatalf("invented reverse edge %d->0", w)
			}
		}
	}
	for v := 20; v >= 1; v-- {
		if err := indexed.RemoveEdge(0, v); err != nil {
			t.Fatal(err)
		}
		if indexed.HasEdge(0, v) {
			t.Fatalf("stale index hit after removing 0->%d", v)
		}
		for w := 1; w < v; w++ {
			if !indexed.HasEdge(0, w) {
				t.Fatalf("index rebuild lost 0->%d", w)
			}
		}
	}
}

func TestPhase22ArenaAndSnapshotIsolation(t *testing.T) {
	g := generic_graph.NewGraph[int](false, false)
	p22Nodes(t, g, 150)
	for v := 0; v < 150; v++ {
		for d := 1; d <= 4 && v+d < 150; d++ {
			if err := g.AddEdge(v, v+d); err != nil {
				t.Fatal(err)
			}
		}
	}
	snapshot := generic_graph.ImmutableGraphOf(g)
	copy := g.Copy()
	wantEdges := g.EdgeCount()
	for v := 0; v < 150; v++ {
		for d := 1; d <= 4 && v+d < 150; d++ {
			if !g.HasEdge(v, v+d) || !g.HasEdge(v+d, v) || !snapshot.HasEdge(v, v+d) || !copy.HasEdge(v, v+d) {
				t.Fatalf("arena/copy adjacency corrupted at %d-%d", v, v+d)
			}
		}
	}
	for v := 0; v < 150; v += 2 {
		if err := g.RemoveNode(v); err != nil {
			t.Fatal(err)
		}
	}
	if g.EdgeCount() == wantEdges || snapshot.EdgeCount() != wantEdges || copy.EdgeCount() != wantEdges {
		t.Fatal("snapshot changed with source mutation")
	}
	for v := 1; v < 150; v += 2 {
		for d := 2; d <= 4 && v+d < 150; d += 2 {
			if !g.HasEdge(v, v+d) {
				t.Fatalf("source graph lost surviving edge %d-%d", v, v+d)
			}
		}
	}
}

func TestPhase22ValueSlotsAndNetworkIdentities(t *testing.T) {
	g := generic_graph.NewValueGraph[int, string](true, true)
	p22Nodes(t, g, 4)
	for _, e := range []struct {
		v, w  int
		value string
	}{{0, 1, "a"}, {1, 2, "b"}, {2, 0, "c"}, {2, 2, "loop"}} {
		if err := g.AddEdge(e.v, e.w, e.value); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := generic_graph.ImmutableValueGraphOf(g)
	if err := g.RemoveEdge(1, 2); err != nil {
		t.Fatal(err)
	}
	if err := g.AddEdge(2, 1, "recycled"); err != nil {
		t.Fatal(err)
	}
	if err := g.SetEdgeValue(0, 1, "changed"); err != nil {
		t.Fatal(err)
	}
	for _, e := range []struct {
		v, w  int
		value string
	}{{0, 1, "changed"}, {2, 0, "c"}, {2, 1, "recycled"}, {2, 2, "loop"}} {
		if got, ok := g.EdgeValue(e.v, e.w); !ok || got != e.value {
			t.Fatalf("value %d->%d = %q,%v want %q", e.v, e.w, got, ok, e.value)
		}
	}
	if got, _ := snapshot.EdgeValue(0, 1); got != "a" {
		t.Fatalf("snapshot value = %q", got)
	}
	if got, ok := snapshot.EdgeValue(1, 2); !ok || got != "b" {
		t.Fatal("snapshot lost removed edge value")
	}
	if err := g.RemoveNode(2); err != nil {
		t.Fatal(err)
	}
	if g.EdgeCount() != 1 || snapshot.EdgeCount() != 4 {
		t.Fatal("valued node removal corrupted edge counts")
	}

	n := generic_graph.NewNetwork[int, string](true, false, true)
	p22Nodes(t, n, 2)
	if err := n.AddEdge(0, 1, "a"); err != nil {
		t.Fatal(err)
	}
	if err := n.AddEdge(0, 1, "b"); err != nil {
		t.Fatal(err)
	}
	if err := n.AddEdge(0, 1, "a"); !errors.Is(err, generic_graph.ErrDuplicateEdge) {
		t.Fatalf("duplicate identity error = %v", err)
	}
	ns := generic_graph.ImmutableNetworkOf(n)
	if err := n.RemoveEdge("a"); err != nil {
		t.Fatal(err)
	}
	if err := n.AddEdge(1, 0, "a"); err != nil {
		t.Fatal(err)
	}
	if pair, ok := n.Endpoints("a"); !ok || pair.Source != 1 || pair.Target != 0 {
		t.Fatalf("reused edge identity endpoints = %+v,%v", pair, ok)
	}
	if pair, _ := ns.Endpoints("a"); pair.Source != 0 || pair.Target != 1 || ns.EdgeCount() != 2 {
		t.Fatal("network snapshot changed")
	}
	if got := n.SuccessorsSlice(0); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("parallel successors not deduplicated: %v", got)
	}

	noParallel := generic_graph.NewNetwork[int, string](true, false, false)
	p22Nodes(t, noParallel, 2)
	if err := noParallel.AddEdge(0, 1, "a"); err != nil {
		t.Fatal(err)
	}
	if err := noParallel.AddEdge(0, 1, "b"); !errors.Is(err, generic_graph.ErrParallelEdge) {
		t.Fatalf("parallel edge error = %v", err)
	}
}

func TestPhase22LazyTraversalOrdersAndEarlyExit(t *testing.T) {
	g := generic_graph.NewGraph[int](true, false)
	p22Nodes(t, g, 5)
	for _, e := range [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}, {3, 0}, {3, 4}} {
		if err := g.AddEdge(e[0], e[1]); err != nil {
			t.Fatal(err)
		}
	}
	tr := generic_graph.ForGraph(g)
	if got := slices.Collect(tr.BreadthFirst(0)); !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("BFS = %v", got)
	}
	if got := slices.Collect(tr.DepthFirstPreOrder(0)); !reflect.DeepEqual(got, []int{0, 1, 3, 4, 2}) {
		t.Fatalf("DFS preorder = %v", got)
	}
	if got := slices.Collect(tr.DepthFirstPostOrder(0)); !reflect.DeepEqual(got, []int{4, 3, 1, 2, 0}) {
		t.Fatalf("DFS postorder = %v", got)
	}
	calls := 0
	tree := generic_graph.ForFunc(func(v int) iter.Seq[int] {
		calls++
		return slices.Values([]int{2 * v, 2*v + 1})
	})
	var got []int
	for v := range tree.BreadthFirst(1) {
		got = append(got, v)
		if len(got) == 1 {
			break
		}
	}
	if !reflect.DeepEqual(got, []int{1}) || calls != 0 {
		t.Fatalf("lazy early exit values=%v successor calls=%d", got, calls)
	}
}

func TestPhase22DenseAndDijkstraAdapters(t *testing.T) {
	g := generic_graph.NewValueGraph[int, float64](true, false)
	p22Nodes(t, g, 5)
	for _, e := range []struct {
		v, w int
		cost float64
	}{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}, {2, 3, 8}} {
		if err := g.AddEdge(e.v, e.w, e.cost); err != nil {
			t.Fatal(err)
		}
	}
	paths, err := generic_graph.Dijkstra(g, 0)
	if err != nil {
		t.Fatal(err)
	}
	if d, ok := paths.Distance(3); !ok || d != 4 {
		t.Fatalf("distance = %v,%v", d, ok)
	}
	if path, ok := paths.Path(3); !ok || !reflect.DeepEqual(path, []int{0, 2, 1, 3}) {
		t.Fatalf("path = %v,%v", path, ok)
	}
	if _, ok := paths.Path(4); ok {
		t.Fatal("unreachable node returned a path")
	}
	if d, ok := paths.Distance(4); !ok || !math.IsInf(d, 1) {
		t.Fatalf("unreachable distance = %v,%v", d, ok)
	}
	base := generic_graph.NewGraph[int](true, false)
	p22Nodes(t, base, 5)
	for pair := range g.Edges() {
		_ = base.AddEdge(pair.Source, pair.Target)
	}
	dense := base.Dense()
	if dense.Len() != 5 || dense.IntGraph() != nil || dense.IntDigraph().E() != 5 {
		t.Fatal("directed dense adapter mismatch")
	}
	if err := g.AddEdge(3, 4, -1); err != nil {
		t.Fatal(err)
	}
	if _, err := generic_graph.Dijkstra(g, 0); err == nil {
		t.Fatal("negative weight accepted")
	}
	if err := g.SetEdgeValue(3, 4, math.NaN()); err != nil {
		t.Fatal(err)
	}
	if _, err := generic_graph.Dijkstra(g, 0); err == nil {
		t.Fatal("NaN weight accepted")
	}

	u := generic_graph.NewValueGraph[int, float64](false, false)
	p22Nodes(t, u, 3)
	_ = u.AddEdge(0, 1, 2)
	_ = u.AddEdge(1, 2, 3)
	up, err := generic_graph.Dijkstra(u, 2)
	if err != nil {
		t.Fatal(err)
	}
	if path, ok := up.Path(0); !ok || !reflect.DeepEqual(path, []int{2, 1, 0}) {
		t.Fatalf("undirected adapter path = %v,%v", path, ok)
	}
}

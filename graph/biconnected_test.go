/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package graph

import (
	"math/rand"
	"reflect"
	"slices"
	"testing"
)

func TestBiconnectedExamples(t *testing.T) {
	tests := []struct {
		name       string
		n          int
		edges      []Edge
		points     []int
		bridges    []Edge
		components [][]Edge
	}{
		{
			name: "isolated vertices",
			n:    4,
		},
		{
			name:       "path",
			n:          3,
			edges:      []Edge{{V: 0, W: 1}, {V: 1, W: 2}},
			points:     []int{1},
			bridges:    []Edge{{V: 0, W: 1}, {V: 1, W: 2}},
			components: [][]Edge{{{V: 0, W: 1}}, {{V: 1, W: 2}}},
		},
		{
			name:       "articulation at DFS root",
			n:          4,
			edges:      []Edge{{V: 0, W: 1}, {V: 0, W: 2}, {V: 0, W: 3}},
			points:     []int{0},
			bridges:    []Edge{{V: 0, W: 1}, {V: 0, W: 2}, {V: 0, W: 3}},
			components: [][]Edge{{{V: 0, W: 1}}, {{V: 0, W: 2}}, {{V: 0, W: 3}}},
		},
		{
			name:       "triangle",
			n:          3,
			edges:      []Edge{{V: 2, W: 1}, {V: 0, W: 2}, {V: 1, W: 0}},
			components: [][]Edge{{{V: 0, W: 1}, {V: 0, W: 2}, {V: 1, W: 2}}},
		},
		{
			name:   "two triangles share a cut vertex",
			n:      5,
			edges:  []Edge{{V: 0, W: 1}, {V: 1, W: 2}, {V: 0, W: 2}, {V: 2, W: 3}, {V: 2, W: 4}, {V: 3, W: 4}},
			points: []int{2},
			components: [][]Edge{
				{{V: 0, W: 1}, {V: 0, W: 2}, {V: 1, W: 2}},
				{{V: 2, W: 3}, {V: 2, W: 4}, {V: 3, W: 4}},
			},
		},
		{
			name:    "bridge between cycles",
			n:       6,
			edges:   []Edge{{V: 0, W: 1}, {V: 1, W: 2}, {V: 0, W: 2}, {V: 2, W: 3}, {V: 3, W: 4}, {V: 4, W: 5}, {V: 3, W: 5}},
			points:  []int{2, 3},
			bridges: []Edge{{V: 2, W: 3}},
			components: [][]Edge{
				{{V: 0, W: 1}, {V: 0, W: 2}, {V: 1, W: 2}},
				{{V: 2, W: 3}},
				{{V: 3, W: 4}, {V: 3, W: 5}, {V: 4, W: 5}},
			},
		},
		{
			name:       "parallel edges form a cycle",
			n:          2,
			edges:      []Edge{{V: 0, W: 1}, {V: 0, W: 1}},
			components: [][]Edge{{{V: 0, W: 1}, {V: 0, W: 1}}},
		},
		{
			name:       "parallel edges and tail",
			n:          3,
			edges:      []Edge{{V: 0, W: 1}, {V: 0, W: 1}, {V: 1, W: 2}},
			points:     []int{1},
			bridges:    []Edge{{V: 1, W: 2}},
			components: [][]Edge{{{V: 0, W: 1}, {V: 0, W: 1}}, {{V: 1, W: 2}}},
		},
		{
			name:       "self loops do not affect connectivity",
			n:          3,
			edges:      []Edge{{V: 0, W: 0}, {V: 0, W: 1}, {V: 1, W: 1}, {V: 1, W: 2}},
			points:     []int{1},
			bridges:    []Edge{{V: 0, W: 1}, {V: 1, W: 2}},
			components: [][]Edge{{{V: 0, W: 1}}, {{V: 1, W: 2}}},
		},
		{
			name:    "disconnected graph",
			n:       7,
			edges:   []Edge{{V: 0, W: 1}, {V: 1, W: 2}, {V: 3, W: 4}, {V: 4, W: 5}, {V: 3, W: 5}},
			points:  []int{1},
			bridges: []Edge{{V: 0, W: 1}, {V: 1, W: 2}},
			components: [][]Edge{
				{{V: 0, W: 1}},
				{{V: 1, W: 2}},
				{{V: 3, W: 4}, {V: 3, W: 5}, {V: 4, W: 5}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			g := NewGraph(test.n)
			for _, edge := range test.edges {
				g.AddEdge(edge.V, edge.W)
			}
			got := NewBiconnected(g)
			if !slices.Equal(got.ArticulationPoints(), test.points) {
				t.Errorf("articulation points = %v, want %v", got.ArticulationPoints(), test.points)
			}
			if !slices.Equal(got.Bridges(), test.bridges) {
				t.Errorf("bridges = %v, want %v", got.Bridges(), test.bridges)
			}
			if !reflect.DeepEqual(got.BiconnectedComponents(), test.components) {
				t.Errorf("components = %v, want %v", got.BiconnectedComponents(), test.components)
			}
		})
	}
}

func TestBiconnectedRandomMultigraphs(t *testing.T) {
	rng := rand.New(rand.NewSource(0xB1C0))
	for n := 1; n <= 8; n++ {
		for trial := 0; trial < 150; trial++ {
			var edges []Edge
			for v := 0; v < n; v++ {
				for w := v; w < n; w++ {
					if rng.Intn(4) != 0 {
						continue
					}
					edges = append(edges, Edge{V: v, W: w})
					if rng.Intn(4) == 0 {
						edges = append(edges, Edge{V: v, W: w})
					}
				}
			}

			g := NewGraph(n)
			for _, edge := range edges {
				g.AddEdge(edge.V, edge.W)
			}
			got := NewBiconnected(g)
			wantPoints, wantBridges := naiveBiconnectivity(n, edges)
			if !slices.Equal(got.ArticulationPoints(), wantPoints) {
				t.Fatalf("n=%d trial=%d edges=%v: points = %v, want %v", n, trial, edges, got.ArticulationPoints(), wantPoints)
			}
			if !slices.Equal(got.Bridges(), wantBridges) {
				t.Fatalf("n=%d trial=%d edges=%v: bridges = %v, want %v", n, trial, edges, got.Bridges(), wantBridges)
			}
			checkBiconnectedComponents(t, edges, got.BiconnectedComponents())
		}
	}
}

func TestBiconnectedInsertionOrderIndependent(t *testing.T) {
	edges := []Edge{
		{V: 0, W: 1}, {V: 0, W: 1}, {V: 1, W: 2}, {V: 2, W: 3},
		{V: 2, W: 4}, {V: 3, W: 4}, {V: 4, W: 4}, {V: 4, W: 5},
	}
	componentsFor := func(edges []Edge) *Biconnected {
		g := NewGraph(6)
		for _, edge := range edges {
			g.AddEdge(edge.V, edge.W)
		}
		return NewBiconnected(g)
	}
	want := componentsFor(edges)
	shuffled := slices.Clone(edges)
	rng := rand.New(rand.NewSource(42))
	for range 50 {
		rng.Shuffle(len(shuffled), func(i, j int) {
			shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
		})
		got := componentsFor(shuffled)
		if !slices.Equal(got.ArticulationPoints(), want.ArticulationPoints()) ||
			!slices.Equal(got.Bridges(), want.Bridges()) ||
			!reflect.DeepEqual(got.BiconnectedComponents(), want.BiconnectedComponents()) {
			t.Fatalf("insertion order changed results: got %v %v %v", got.ArticulationPoints(), got.Bridges(), got.BiconnectedComponents())
		}
	}
}

func TestBiconnectedSnapshotAndResultCopies(t *testing.T) {
	g := NewGraph(3)
	g.AddEdge(0, 1)
	g.AddEdge(1, 2)
	got := NewBiconnected(g)
	g.AddEdge(0, 2)

	points := got.ArticulationPoints()
	bridges := got.Bridges()
	components := got.BiconnectedComponents()
	points[0] = 99
	bridges[0] = Edge{V: 99, W: 99}
	components[0][0] = Edge{V: 99, W: 99}

	if !slices.Equal(got.ArticulationPoints(), []int{1}) {
		t.Fatalf("points changed through result slice: %v", got.ArticulationPoints())
	}
	if !slices.Equal(got.Bridges(), []Edge{{V: 0, W: 1}, {V: 1, W: 2}}) {
		t.Fatalf("bridges changed through result slice: %v", got.Bridges())
	}
	wantComponents := [][]Edge{{{V: 0, W: 1}}, {{V: 1, W: 2}}}
	if !reflect.DeepEqual(got.BiconnectedComponents(), wantComponents) {
		t.Fatalf("snapshot or components changed: %v", got.BiconnectedComponents())
	}
}

func TestBiconnectedNilAndEmpty(t *testing.T) {
	for _, got := range []*Biconnected{NewBiconnected(nil), NewBiconnected(&Graph{})} {
		if len(got.ArticulationPoints()) != 0 || len(got.Bridges()) != 0 || len(got.BiconnectedComponents()) != 0 {
			t.Fatalf("empty graph returned non-empty results")
		}
	}
	var got *Biconnected
	if got.ArticulationPoints() != nil || got.Bridges() != nil || got.BiconnectedComponents() != nil {
		t.Fatalf("nil receiver returned non-nil results")
	}
}

func TestBiconnectedDeepChain(t *testing.T) {
	const n = 10000
	g := NewGraph(n)
	for v := 0; v+1 < n; v++ {
		g.AddEdge(v, v+1)
	}
	got := NewBiconnected(g)
	if len(got.ArticulationPoints()) != n-2 || len(got.Bridges()) != n-1 || len(got.BiconnectedComponents()) != n-1 {
		t.Fatalf("deep chain result sizes = %d points, %d bridges, %d components", len(got.ArticulationPoints()), len(got.Bridges()), len(got.BiconnectedComponents()))
	}
}

func naiveBiconnectivity(n int, edges []Edge) ([]int, []Edge) {
	base := countComponentsAfterRemoval(n, edges, -1, -1)
	var points []int
	for v := 0; v < n; v++ {
		if countComponentsAfterRemoval(n, edges, v, -1) > base {
			points = append(points, v)
		}
	}
	var bridges []Edge
	for i, edge := range edges {
		if countComponentsAfterRemoval(n, edges, -1, i) > base {
			bridges = append(bridges, edge)
		}
	}
	slices.SortFunc(bridges, compareBiconnectedEdges)
	return points, bridges
}

func countComponentsAfterRemoval(n int, edges []Edge, skipVertex, skipEdge int) int {
	adj := make([][]int, n)
	for i, edge := range edges {
		if i == skipEdge || edge.V == skipVertex || edge.W == skipVertex || edge.V == edge.W {
			continue
		}
		adj[edge.V] = append(adj[edge.V], edge.W)
		adj[edge.W] = append(adj[edge.W], edge.V)
	}

	seen := make([]bool, n)
	count := 0
	for root := 0; root < n; root++ {
		if root == skipVertex || seen[root] {
			continue
		}
		count++
		seen[root] = true
		stack := []int{root}
		for len(stack) > 0 {
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, w := range adj[v] {
				if !seen[w] {
					seen[w] = true
					stack = append(stack, w)
				}
			}
		}
	}
	return count
}

func checkBiconnectedComponents(t *testing.T, input []Edge, components [][]Edge) {
	t.Helper()
	var got, want []Edge
	for _, component := range components {
		if len(component) == 0 {
			t.Fatalf("empty component")
		}
		if !edgeSetConnected(component, -1) {
			t.Fatalf("disconnected component: %v", component)
		}
		if len(component) > 1 {
			for i := range component {
				if !edgeSetConnected(component, i) {
					t.Fatalf("component has an internal bridge: %v, edge %d", component, i)
				}
			}
		}
		got = append(got, component...)
	}
	for _, edge := range input {
		if edge.V != edge.W {
			want = append(want, edge)
		}
	}
	slices.SortFunc(got, compareBiconnectedEdges)
	slices.SortFunc(want, compareBiconnectedEdges)
	if !slices.Equal(got, want) {
		t.Fatalf("component edges = %v, want partition %v", got, want)
	}
}

func edgeSetConnected(edges []Edge, skipEdge int) bool {
	vertices := make(map[int]bool)
	adj := make(map[int][]int)
	for i, edge := range edges {
		vertices[edge.V], vertices[edge.W] = true, true
		if i == skipEdge {
			continue
		}
		adj[edge.V] = append(adj[edge.V], edge.W)
		adj[edge.W] = append(adj[edge.W], edge.V)
	}
	seen := map[int]bool{edges[0].V: true}
	stack := []int{edges[0].V}
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, w := range adj[v] {
			if !seen[w] {
				seen[w] = true
				stack = append(stack, w)
			}
		}
	}
	return len(seen) == len(vertices)
}

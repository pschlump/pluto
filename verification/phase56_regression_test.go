package verification_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"sync"
	"testing"

	"github.com/pschlump/pluto/graph"
	"github.com/pschlump/pluto/graph_coloring"
	"github.com/pschlump/pluto/graph_ts"
)

type phase56Edge struct{ u, v int }

func phase56NaiveComponents(n int, edges []phase56Edge, skipVertex, skipEdge int) int {
	seen := make([]bool, n)
	count := 0
	for start := 0; start < n; start++ {
		if start == skipVertex || seen[start] {
			continue
		}
		count++
		queue := []int{start}
		seen[start] = true
		for len(queue) > 0 {
			v := queue[0]
			queue = queue[1:]
			for id, e := range edges {
				if id == skipEdge || e.u == skipVertex || e.v == skipVertex {
					continue
				}
				w := -1
				if e.u == v {
					w = e.v
				} else if e.v == v {
					w = e.u
				}
				if w >= 0 && w != skipVertex && !seen[w] {
					seen[w] = true
					queue = append(queue, w)
				}
			}
		}
	}
	return count
}

func phase56NaiveArticulation(n int, edges []phase56Edge) []int {
	base := phase56NaiveComponents(n, edges, -1, -1)
	var out []int
	for v := 0; v < n; v++ {
		if phase56NaiveComponents(n, edges, v, -1) > base {
			out = append(out, v)
		}
	}
	return out
}

func phase56NaiveBridges(n int, edges []phase56Edge) []graph.Edge {
	base := phase56NaiveComponents(n, edges, -1, -1)
	var out []graph.Edge
	for id, e := range edges {
		if e.u != e.v && phase56NaiveComponents(n, edges, -1, id) > base {
			u, v := e.u, e.v
			if u > v {
				u, v = v, u
			}
			out = append(out, graph.Edge{V: u, W: v})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].V != out[j].V {
			return out[i].V < out[j].V
		}
		return out[i].W < out[j].W
	})
	return out
}

func phase56NaiveBiconnected(n int, edges []phase56Edge) [][]graph.Edge {
	parent := make([]int, len(edges))
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b int) {
		a, b = find(a), find(b)
		if a != b {
			if a > b {
				a, b = b, a
			}
			parent[b] = a
		}
	}
	for i, e := range edges {
		parent[i] = i
		if e.u == e.v {
			continue
		}
		for j := 0; j < i; j++ {
			f := edges[j]
			if f.u != f.v && ((e.u == f.u && e.v == f.v) || (e.u == f.v && e.v == f.u)) {
				union(i, j)
			}
		}
	}
	var visit func([]int, []int, []bool)
	visit = func(path, used []int, seen []bool) {
		v := path[len(path)-1]
		for id, e := range edges {
			if e.u == e.v || (e.u != v && e.v != v) {
				continue
			}
			w := e.u
			if w == v {
				w = e.v
			}
			if w == path[0] {
				if len(path) >= 3 {
					cycle := append(append([]int(nil), used...), id)
					for i := 1; i < len(cycle); i++ {
						union(cycle[0], cycle[i])
					}
				}
				continue
			}
			if !seen[w] {
				seen[w] = true
				visit(append(path, w), append(used, id), seen)
				seen[w] = false
			}
		}
	}
	for start := 0; start < n; start++ {
		seen := make([]bool, n)
		seen[start] = true
		visit([]int{start}, nil, seen)
	}
	groups := make(map[int][]int)
	for id, e := range edges {
		if e.u != e.v {
			root := find(id)
			groups[root] = append(groups[root], id)
		}
	}
	var out [][]graph.Edge
	for _, ids := range groups {
		component := make([]graph.Edge, len(ids))
		for i, id := range ids {
			u, v := edges[id].u, edges[id].v
			if u > v {
				u, v = v, u
			}
			component[i] = graph.Edge{V: u, W: v}
		}
		sort.Slice(component, func(i, j int) bool {
			return component[i].V < component[j].V || (component[i].V == component[j].V && component[i].W < component[j].W)
		})
		out = append(out, component)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		for k := 0; k < len(a) && k < len(b); k++ {
			if a[k].V != b[k].V {
				return a[k].V < b[k].V
			}
			if a[k].W != b[k].W {
				return a[k].W < b[k].W
			}
		}
		return len(a) < len(b)
	})
	return out
}

func phase56CheckGraph(t *testing.T, n int, edges []phase56Edge) {
	t.Helper()
	g := graph.NewGraph(n)
	for _, e := range edges {
		g.AddEdge(e.u, e.v)
	}
	b := graph.NewBiconnected(g)
	if got, want := b.ArticulationPoints(), phase56NaiveArticulation(n, edges); !reflect.DeepEqual(got, want) {
		t.Fatalf("articulation points n=%d edges=%v: got %v want %v", n, edges, got, want)
	}
	if got, want := b.Bridges(), phase56NaiveBridges(n, edges); !reflect.DeepEqual(got, want) {
		t.Fatalf("bridges n=%d edges=%v: got %v want %v", n, edges, got, want)
	}
	if got, want := b.BiconnectedComponents(), phase56NaiveBiconnected(n, edges); !reflect.DeepEqual(got, want) {
		t.Fatalf("components n=%d edges=%v: got %v want %v", n, edges, got, want)
	}
	points := b.ArticulationPoints()
	bridges := b.Bridges()
	components := b.BiconnectedComponents()
	if len(points) > 0 {
		points[0] = -100
	}
	if len(bridges) > 0 {
		bridges[0].V = -100
	}
	if len(components) > 0 && len(components[0]) > 0 {
		components[0][0].V = -100
	}
	if reflect.DeepEqual(points, b.ArticulationPoints()) && len(points) > 0 {
		t.Fatal("articulation result aliases internal state")
	}
	if reflect.DeepEqual(bridges, b.Bridges()) && len(bridges) > 0 {
		t.Fatal("bridge result aliases internal state")
	}
	if len(components) > 0 && reflect.DeepEqual(components, b.BiconnectedComponents()) {
		t.Fatal("component result aliases internal state")
	}
}

func TestPhase56BiconnectedExhaustiveSimpleGraphs(t *testing.T) {
	for n := 1; n <= 5; n++ {
		var pairs []phase56Edge
		for u := 0; u < n; u++ {
			for v := u + 1; v < n; v++ {
				pairs = append(pairs, phase56Edge{u, v})
			}
		}
		for mask := 0; mask < 1<<len(pairs); mask++ {
			var edges []phase56Edge
			for i, e := range pairs {
				if mask&(1<<i) != 0 {
					edges = append(edges, e)
				}
			}
			t.Run(fmt.Sprintf("n=%d/mask=%d", n, mask), func(t *testing.T) { phase56CheckGraph(t, n, edges) })
		}
	}
}

func TestPhase56BiconnectedMultigraphDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(56))
	for trial := 0; trial < 250; trial++ {
		n := 1 + rng.Intn(7)
		edges := make([]phase56Edge, rng.Intn(17))
		for i := range edges {
			edges[i] = phase56Edge{rng.Intn(n), rng.Intn(n)}
		}
		phase56CheckGraph(t, n, edges)
	}
}

type phase56ColorAlgorithm int

const (
	phase56Greedy phase56ColorAlgorithm = iota
	phase56LargestDegreeFirst
	phase56DSATUR
)

func phase56Color(g *graph.Graph, algorithm phase56ColorAlgorithm) (*graph_coloring.Assignment, error) {
	switch algorithm {
	case phase56Greedy:
		return graph_coloring.Greedy(g)
	case phase56LargestDegreeFirst:
		return graph_coloring.LargestDegreeFirst(g)
	default:
		return graph_coloring.DSATUR(g)
	}
}

func phase56ReferenceColoring(n int, edges []phase56Edge, mode phase56ColorAlgorithm) []int {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e.u] = append(adj[e.u], e.v)
		adj[e.v] = append(adj[e.v], e.u)
	}
	for v := range adj {
		sort.Ints(adj[v])
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if mode == phase56LargestDegreeFirst {
		sort.SliceStable(order, func(i, j int) bool { return len(adj[order[i]]) > len(adj[order[j]]) })
	}
	colors := make([]int, n)
	for i := range colors {
		colors[i] = -1
	}
	colored := 0
	for colored < n {
		var v int
		if mode != phase56DSATUR {
			v = order[colored]
		} else {
			v = -1
			bestSat, bestDegree := -1, -1
			for candidate := 0; candidate < n; candidate++ {
				if colors[candidate] >= 0 {
					continue
				}
				used := make(map[int]bool)
				for _, w := range adj[candidate] {
					if colors[w] >= 0 {
						used[colors[w]] = true
					}
				}
				if len(used) > bestSat || (len(used) == bestSat && len(adj[candidate]) > bestDegree) {
					v, bestSat, bestDegree = candidate, len(used), len(adj[candidate])
				}
			}
		}
		used := make(map[int]bool)
		for _, w := range adj[v] {
			if colors[w] >= 0 {
				used[colors[w]] = true
			}
		}
		c := 0
		for used[c] {
			c++
		}
		colors[v] = c
		colored++
	}
	return colors
}

func phase56CheckColoring(t *testing.T, n int, edges []phase56Edge) {
	t.Helper()
	g := graph.NewGraph(n)
	for _, e := range edges {
		g.AddEdge(e.u, e.v)
	}
	hasLoop := false
	for _, e := range edges {
		hasLoop = hasLoop || e.u == e.v
	}
	for _, algorithm := range []phase56ColorAlgorithm{phase56Greedy, phase56LargestDegreeFirst, phase56DSATUR} {
		assignment, err := phase56Color(g, algorithm)
		if hasLoop {
			if err == nil {
				t.Fatalf("%v accepted self-loop", algorithm)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%v: %v", algorithm, err)
		}
		colors, numColors := assignment.Colors(), assignment.NumColors()
		want := phase56ReferenceColoring(n, edges, algorithm)
		if !reflect.DeepEqual(colors, want) {
			t.Fatalf("%v colors=%v want %v edges=%v", algorithm, colors, want, edges)
		}
		seen := make(map[int]bool)
		for _, c := range colors {
			seen[c] = true
		}
		if numColors != len(seen) {
			t.Fatalf("%v numColors=%d seen=%v", algorithm, numColors, seen)
		}
		for c := 0; c < numColors; c++ {
			if !seen[c] {
				t.Fatalf("%v nonconsecutive colors=%v numColors=%d", algorithm, colors, numColors)
			}
		}
		if err := graph_coloring.Validate(g, colors); err != nil {
			t.Fatalf("generated coloring rejected: %v", err)
		}
		colors[0] = -100
		again := assignment.Colors()
		if again[0] == -100 || !reflect.DeepEqual(again, want) {
			t.Fatal("coloring result aliases internal state")
		}
	}
}

func TestPhase56ColoringDifferentialAndValidation(t *testing.T) {
	rng := rand.New(rand.NewSource(560))
	for trial := 0; trial < 300; trial++ {
		n := 1 + rng.Intn(8)
		edges := make([]phase56Edge, rng.Intn(20))
		for i := range edges {
			edges[i] = phase56Edge{rng.Intn(n), rng.Intn(n)}
		}
		phase56CheckColoring(t, n, edges)
	}
	g := graph.NewGraph(4)
	g.AddEdge(0, 1)
	g.AddEdge(1, 2)
	g.AddEdge(2, 3)
	if err := graph_coloring.Validate(g, []int{2, 0, 2, 0}); err != nil {
		t.Fatalf("sparse valid labels rejected: %v", err)
	}
	for name, colors := range map[string][]int{
		"length": {0, 1}, "negative": {0, -1, 0, 1}, "conflict": {0, 0, 1, 0},
	} {
		if err := graph_coloring.Validate(g, colors); err == nil {
			t.Fatalf("%s invalid coloring accepted", name)
		}
	}
	loop := graph.NewGraph(1)
	loop.AddEdge(0, 0)
	if err := graph_coloring.Validate(loop, []int{0}); err == nil {
		t.Fatal("self-loop coloring accepted")
	}
}

func TestPhase56ThreadSafeSnapshotsAndConcurrentReaders(t *testing.T) {
	n := 9
	initial := []phase56Edge{{0, 1}, {1, 2}, {2, 0}, {2, 3}, {3, 4}, {4, 5}, {5, 3}, {5, 6}, {6, 7}, {7, 8}}
	g := graph_ts.NewGraph(n)
	for _, e := range initial {
		g.AddEdge(e.u, e.v)
	}
	before := graph_ts.NewBiconnected(g)
	points, bridges, components := before.ArticulationPoints(), before.Bridges(), before.BiconnectedComponents()
	adj := slices.Collect(g.Adj(0))
	if len(adj) > 0 {
		adj[0] = 99
	}
	if reflect.DeepEqual(g.Adj(0), adj) {
		t.Fatal("Adj exposes mutable graph state")
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for reader := 0; reader < 8; reader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				b := graph_ts.NewBiconnected(g)
				_ = b.ArticulationPoints()
				_ = b.Bridges()
				_ = b.BiconnectedComponents()
			}
		}()
	}
	for i := 0; i < 300; i++ {
		g.AddEdge(8, i%8)
		g.AddEdge(i%7, (i+3)%7)
	}
	close(stop)
	wg.Wait()
	if !reflect.DeepEqual(points, before.ArticulationPoints()) || !reflect.DeepEqual(bridges, before.Bridges()) || !reflect.DeepEqual(components, before.BiconnectedComponents()) {
		t.Fatal("published snapshot changed after legal graph writes")
	}
	plain := graph_ts.NewGraph(n)
	for _, e := range initial {
		plain.AddEdge(e.u, e.v)
	}
	for i := 0; i < 20; i++ {
		a, b := graph_ts.NewBiconnected(plain), graph_ts.NewBiconnected(plain)
		if !reflect.DeepEqual(a.ArticulationPoints(), b.ArticulationPoints()) || !reflect.DeepEqual(a.Bridges(), b.Bridges()) || !reflect.DeepEqual(a.BiconnectedComponents(), b.BiconnectedComponents()) {
			t.Fatal("same snapshot produced nondeterministic results")
		}
	}
}

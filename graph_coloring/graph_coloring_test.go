/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package graph_coloring

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/graph"
)

func TestEmptyAndIsolatedVertices(t *testing.T) {
	algorithms := []struct {
		name string
		fn   func(*graph.Graph) (*Assignment, error)
	}{
		{"Greedy", Greedy},
		{"LargestDegreeFirst", LargestDegreeFirst},
		{"DSATUR", DSATUR},
	}
	for _, algorithm := range algorithms {
		t.Run(algorithm.name+"/Nil", func(t *testing.T) {
			assignment, err := algorithm.fn(nil)
			if err != nil || assignment.NumColors() != 0 || len(assignment.Colors()) != 0 {
				t.Fatalf("assignment = %v, %v", assignment, err)
			}
			if err := assignment.Validate(nil); err != nil {
				t.Fatal(err)
			}
		})
		t.Run(algorithm.name+"/ZeroValue", func(t *testing.T) {
			var g graph.Graph
			assignment, err := algorithm.fn(&g)
			if err != nil || assignment.NumColors() != 0 {
				t.Fatalf("NumColors = %d, err = %v", assignment.NumColors(), err)
			}
		})
		t.Run(algorithm.name+"/Isolated", func(t *testing.T) {
			g := graph.NewGraph(5)
			assignment, err := algorithm.fn(g)
			if err != nil {
				t.Fatal(err)
			}
			if assignment.NumColors() != 1 {
				t.Fatalf("NumColors = %d, want 1", assignment.NumColors())
			}
			if got := assignment.Colors(); !reflect.DeepEqual(got, []int{0, 0, 0, 0, 0}) {
				t.Fatalf("Colors = %v", got)
			}
			assertValid(t, g, assignment)
		})
	}
}

func TestStandardGraphFamilies(t *testing.T) {
	path := graph.NewGraph(5)
	for i := range 4 {
		path.AddEdge(i, i+1)
	}
	evenCycle := graph.NewGraph(6)
	oddCycle := graph.NewGraph(5)
	for i := range 6 {
		evenCycle.AddEdge(i, (i+1)%6)
	}
	for i := range 5 {
		oddCycle.AddEdge(i, (i+1)%5)
	}
	clique := graph.NewGraph(7)
	for v := range 7 {
		for w := v + 1; w < 7; w++ {
			clique.AddEdge(v, w)
		}
	}
	bipartite := graph.NewGraph(6)
	for left := range 3 {
		for right := 3; right < 6; right++ {
			bipartite.AddEdge(left, right)
		}
	}
	disconnected := graph.NewGraph(8)
	disconnected.AddEdge(0, 1)
	disconnected.AddEdge(2, 3)
	disconnected.AddEdge(3, 4)
	disconnected.AddEdge(4, 2)

	cases := []struct {
		name      string
		g         *graph.Graph
		maxColors int
		exact     int
	}{
		{"Path", path, 2, 0},
		{"EvenCycle", evenCycle, 2, 0},
		{"OddCycle", oddCycle, 3, 0},
		{"Clique", clique, 7, 7},
		{"Bipartite", bipartite, 2, 0},
		{"Disconnected", disconnected, 3, 0},
	}
	algorithms := []struct {
		name string
		fn   func(*graph.Graph) (*Assignment, error)
	}{
		{"Greedy", Greedy},
		{"LargestDegreeFirst", LargestDegreeFirst},
		{"DSATUR", DSATUR},
	}
	for _, test := range cases {
		for _, algorithm := range algorithms {
			t.Run(test.name+"/"+algorithm.name, func(t *testing.T) {
				assignment, err := algorithm.fn(test.g)
				if err != nil {
					t.Fatal(err)
				}
				assertValid(t, test.g, assignment)
				if assignment.NumColors() > test.maxColors {
					t.Fatalf("NumColors = %d, want <= %d; colors = %v", assignment.NumColors(), test.maxColors, assignment.Colors())
				}
				if test.exact != 0 && assignment.NumColors() != test.exact {
					t.Fatalf("NumColors = %d, want %d", assignment.NumColors(), test.exact)
				}
			})
		}
	}
}

func TestDeterministicAndDefensiveCopy(t *testing.T) {
	g := graph.NewGraph(6)
	for _, edge := range [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 0}, {0, 2}, {2, 4}, {4, 5}} {
		g.AddEdge(edge[0], edge[1])
	}
	for _, algorithm := range []func(*graph.Graph) (*Assignment, error){Greedy, LargestDegreeFirst, DSATUR} {
		first, err := algorithm(g)
		if err != nil {
			t.Fatal(err)
		}
		want := first.Colors()
		for range 20 {
			next, err := algorithm(g)
			if err != nil {
				t.Fatal(err)
			}
			if got := next.Colors(); !reflect.DeepEqual(got, want) {
				t.Fatalf("Colors changed from %v to %v", want, got)
			}
		}
		copyOfColors := first.Colors()
		copyOfColors[0] = 99
		if got, _ := first.Color(0); got == 99 {
			t.Fatal("Colors exposed internal storage")
		}
		if _, ok := first.Color(-1); ok {
			t.Fatal("negative vertex was accepted")
		}
		if _, ok := first.Color(g.V()); ok {
			t.Fatal("out-of-range vertex was accepted")
		}
	}
}

func TestSelfLoopsAndParallelEdges(t *testing.T) {
	for _, algorithm := range []func(*graph.Graph) (*Assignment, error){Greedy, LargestDegreeFirst, DSATUR} {
		g := graph.NewGraph(2)
		g.AddEdge(0, 0)
		assignment, err := algorithm(g)
		if !errors.Is(err, ErrSelfLoop) || assignment != nil {
			t.Fatalf("assignment = %v, err = %v", assignment, err)
		}
		if !errors.Is(Validate(g, []int{0, 1}), ErrSelfLoop) {
			t.Fatalf("Validate error = %v", Validate(g, []int{0, 1}))
		}
	}
	g := graph.NewGraph(2)
	for range 4 {
		g.AddEdge(0, 1)
	}
	assignment, err := DSATUR(g)
	if err != nil {
		t.Fatal(err)
	}
	assertValid(t, g, assignment)
	if assignment.NumColors() != 2 {
		t.Fatalf("NumColors = %d, want 2", assignment.NumColors())
	}
}

func TestValidate(t *testing.T) {
	g := graph.NewGraph(3)
	g.AddEdge(0, 1)
	if err := Validate(g, []int{4, 7, 4}); err != nil {
		t.Fatalf("valid sparse colors rejected: %v", err)
	}
	if err := Validate(g, nil); !errors.Is(err, ErrWrongLength) {
		t.Fatalf("wrong length error = %v", err)
	}
	if err := Validate(g, []int{0, -1, 0}); !errors.Is(err, ErrNegativeColor) {
		t.Fatalf("negative color error = %v", err)
	}
	if err := Validate(g, []int{0, 0, 1}); !errors.Is(err, ErrConflict) {
		t.Fatalf("conflict error = %v", err)
	}
	if err := Validate(nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := Validate(nil, []int{0}); !errors.Is(err, ErrWrongLength) {
		t.Fatalf("nonempty colors for nil graph error = %v", err)
	}
}

func TestRandomGraphsAlwaysProduceValidColorings(t *testing.T) {
	rng := newTestRandom(7001)
	algorithms := []func(*graph.Graph) (*Assignment, error){Greedy, LargestDegreeFirst, DSATUR}
	for trial := range 250 {
		n := 1 + rng.Intn(14)
		g := graph.NewGraph(n)
		for v := range n {
			for w := v + 1; w < n; w++ {
				if rng.Intn(4) == 0 {
					g.AddEdge(v, w)
					if rng.Intn(10) == 0 {
						g.AddEdge(v, w)
					}
				}
			}
		}
		for _, algorithm := range algorithms {
			assignment, err := algorithm(g)
			if err != nil {
				t.Fatalf("trial %d: %v", trial, err)
			}
			if err := assignment.Validate(g); err != nil {
				t.Fatalf("trial %d, colors %v: %v", trial, assignment.Colors(), err)
			}
			if assignment.NumColors() < 1 || assignment.NumColors() > n {
				t.Fatalf("trial %d: NumColors = %d", trial, assignment.NumColors())
			}
			used := slices.Clone(assignment.Colors())
			slices.Sort(used)
			used = slices.Compact(used)
			if len(used) != assignment.NumColors() {
				t.Fatalf("trial %d: colors %v, NumColors = %d", trial, assignment.Colors(), assignment.NumColors())
			}
		}
	}
}

func assertValid(t *testing.T, g *graph.Graph, assignment *Assignment) {
	t.Helper()
	if err := assignment.Validate(g); err != nil {
		t.Fatalf("invalid coloring %v: %v", assignment.Colors(), err)
	}
	colors := assignment.Colors()
	for v, color := range colors {
		got, ok := assignment.Color(v)
		if !ok || got != color {
			t.Fatalf("Color(%d) = %d, %v; Colors = %v", v, got, ok, colors)
		}
	}
}

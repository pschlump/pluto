/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package graph_coloring_test

import (
	"fmt"

	"github.com/pschlump/pluto/graph"
	"github.com/pschlump/pluto/graph_coloring"
)

func ExampleGreedy() {
	g := graph.NewGraph(4)
	g.AddEdge(0, 1)
	g.AddEdge(1, 2)
	g.AddEdge(2, 3)
	g.AddEdge(3, 0)

	assignment, err := graph_coloring.Greedy(g)
	if err != nil {
		panic(err)
	}
	fmt.Println(assignment.Colors())
	fmt.Println(assignment.NumColors())
	// Output:
	// [0 1 0 1]
	// 2
}

func ExampleLargestDegreeFirst() {
	g := graph.NewGraph(4)
	for v := range 4 {
		for w := v + 1; w < 4; w++ {
			g.AddEdge(v, w)
		}
	}

	assignment, err := graph_coloring.LargestDegreeFirst(g)
	if err != nil {
		panic(err)
	}
	fmt.Println(assignment.Colors())
	fmt.Println(assignment.NumColors())
	// Output:
	// [0 1 2 3]
	// 4
}

func ExampleDSATUR() {
	g := graph.NewGraph(5)
	for v := range 5 {
		g.AddEdge(v, (v+1)%5)
	}

	assignment, err := graph_coloring.DSATUR(g)
	if err != nil {
		panic(err)
	}
	fmt.Println(assignment.Colors())
	fmt.Println("colors:", assignment.NumColors())
	fmt.Println("valid:", assignment.Validate(g) == nil)
	// Output:
	// [0 1 0 1 2]
	// colors: 3
	// valid: true
}

func ExampleValidate() {
	g := graph.NewGraph(3)
	g.AddEdge(0, 1)
	fmt.Println(graph_coloring.Validate(g, []int{0, 1, 0}) == nil)
	fmt.Println(graph_coloring.Validate(g, []int{0, 0, 1}) == nil)
	// Output:
	// true
	// false
}

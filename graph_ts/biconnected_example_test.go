/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package graph_ts_test

import (
	"fmt"

	"github.com/pschlump/pluto/graph_ts"
)

func ExampleNewBiconnected() {
	g := graph_ts.NewGraph(6)
	for _, edge := range [][2]int{{0, 1}, {1, 2}, {0, 2}, {2, 3}, {3, 4}, {4, 5}, {3, 5}} {
		g.AddEdge(edge[0], edge[1])
	}

	b := graph_ts.NewBiconnected(g)
	fmt.Println("articulation points:", b.ArticulationPoints())
	fmt.Println("bridges:", b.Bridges())
	for i, component := range b.BiconnectedComponents() {
		fmt.Printf("component %d: %v\n", i, component)
	}
	// Output:
	// articulation points: [2 3]
	// bridges: [{2 3}]
	// component 0: [{0 1} {0 2} {1 2}]
	// component 1: [{2 3}]
	// component 2: [{3 4} {3 5} {4 5}]
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package astar_test

import (
	"fmt"
	"iter"

	"github.com/pschlump/pluto/astar"
)

func ExampleSearch() {
	blocked := map[astar.GridPoint]bool{{X: 1, Y: 0}: true, {X: 1, Y: 1}: true}
	neighbors := func(point astar.GridPoint) iter.Seq[astar.Edge[astar.GridPoint]] {
		return func(yield func(astar.Edge[astar.GridPoint]) bool) {
			for _, delta := range []astar.GridPoint{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}} {
				next := astar.GridPoint{X: point.X + delta.X, Y: point.Y + delta.Y}
				if next.X < 0 || next.Y < 0 || next.X > 2 || next.Y > 2 || blocked[next] {
					continue
				}
				if !yield(astar.Edge[astar.GridPoint]{Node: next, Cost: 1}) {
					return
				}
			}
		}
	}
	start, goal := astar.GridPoint{}, astar.GridPoint{X: 2, Y: 2}
	path, found, err := astar.Search(start, goal, neighbors, astar.Manhattan(goal))
	fmt.Println(found, err, path.Cost, path.Expanded)
	fmt.Println(path.Nodes)
	// Output:
	// true <nil> 4 4
	// [{0 0} {0 1} {0 2} {1 2} {2 2}]
}

func ExampleSearch_dijkstra() {
	neighbors := func(node string) iter.Seq[astar.Edge[string]] {
		return func(yield func(astar.Edge[string]) bool) {
			if node == "start" {
				yield(astar.Edge[string]{Node: "goal", Cost: 2.5})
			}
		}
	}
	path, found, err := astar.Search("start", "goal", neighbors, nil)
	fmt.Println(found, err, path.Cost, path.Nodes)
	// Output:
	// true <nil> 2.5 [start goal]
}

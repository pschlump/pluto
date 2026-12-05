/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package astar

import (
	"iter"

	"github.com/pschlump/pluto/generic_graph"
)

// ValueGraphNeighbors adapts a generic_graph.ValueGraph with float64 edge
// values to Neighbors. It reads the live graph, which must not be mutated during
// Search. A nil graph or an unknown node has no outgoing edges.
func ValueGraphNeighbors[N comparable](graph *generic_graph.ValueGraph[N, float64]) Neighbors[N] {
	return func(node N) iter.Seq[Edge[N]] {
		return func(yield func(Edge[N]) bool) {
			if graph == nil {
				return
			}
			for successor := range graph.Successors(node) {
				cost, exists := graph.EdgeValue(node, successor)
				if exists && !yield(Edge[N]{Node: successor, Cost: cost}) {
					return
				}
			}
		}
	}
}

package astar_test

import (
	"iter"
	"testing"

	"github.com/pschlump/pluto/astar"
)

func gridNeighbors(size int) astar.Neighbors[astar.GridPoint] {
	return func(point astar.GridPoint) iter.Seq[astar.Edge[astar.GridPoint]] {
		return func(yield func(astar.Edge[astar.GridPoint]) bool) {
			for _, delta := range []astar.GridPoint{{X: 1}, {Y: 1}, {X: -1}, {Y: -1}} {
				next := astar.GridPoint{X: point.X + delta.X, Y: point.Y + delta.Y}
				if next.X < 0 || next.Y < 0 || next.X >= size || next.Y >= size {
					continue
				}
				if !yield(astar.Edge[astar.GridPoint]{Node: next, Cost: 1}) {
					return
				}
			}
		}
	}
}

func BenchmarkManhattan(b *testing.B) {
	goal := astar.GridPoint{X: 39, Y: 39}
	for b.Loop() {
		_, found, err := astar.Search(astar.GridPoint{}, goal, gridNeighbors(40), astar.Manhattan(goal))
		if err != nil || !found {
			b.Fatal(found, err)
		}
	}
}

func BenchmarkZeroHeuristic(b *testing.B) {
	goal := astar.GridPoint{X: 39, Y: 39}
	for b.Loop() {
		_, found, err := astar.Search(astar.GridPoint{}, goal, gridNeighbors(40), nil)
		if err != nil || !found {
			b.Fatal(found, err)
		}
	}
}

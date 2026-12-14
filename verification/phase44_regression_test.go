package verification

import (
	"iter"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/astar"
	"github.com/pschlump/pluto/vector_search"
)

func TestPhase44ReopeningAndPathCost(t *testing.T) {
	edges := map[int][]astar.Edge[int]{0: {{Node: 1, Cost: 4}, {Node: 2, Cost: 1}}, 1: {{Node: 3, Cost: 1}}, 2: {{Node: 1, Cost: 2}, {Node: 3, Cost: 5}}}
	neighbors := func(node int) iter.Seq[astar.Edge[int]] {
		return func(yield func(astar.Edge[int]) bool) {
			for _, edge := range edges[node] {
				if !yield(edge) {
					return
				}
			}
		}
	}
	path, found, err := astar.Search(0, 3, neighbors, nil)
	if err != nil || !found {
		t.Fatalf("search: %+v %v %v", path, found, err)
	}
	if path.Cost != 4 || !reflect.DeepEqual(path.Nodes, []int{0, 2, 1, 3}) {
		t.Fatalf("unexpected path: %+v", path)
	}
}

func TestPhase44StableVectorTopK(t *testing.T) {
	documents := []vector_search.Document[string]{{ID: "origin", Vector: []float64{0, 0}}, {ID: "right", Vector: []float64{1, 0}}, {ID: "left", Vector: []float64{-1, 0}}}
	hits, err := vector_search.Search(documents, []float64{0, 0}, 2, vector_search.EuclideanDistance)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 || hits[0].ID != "origin" || hits[1].ID != "right" {
		t.Fatalf("unexpected hits: %v", hits)
	}
}

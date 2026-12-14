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

func TestPhase44ProductQuantizer(t *testing.T) {
	vectors := [][]float64{{0}, {2}, {10}, {12}}
	quantizer, err := vector_search.TrainProductQuantizer(vectors, 1, 2, 1, 42)
	if err != nil {
		t.Fatal(err)
	}
	code, err := quantizer.Encode([]float64{9})
	if err != nil || !reflect.DeepEqual(code, []byte{1}) {
		t.Fatalf("nearest code = %v, %v", code, err)
	}
	tie, err := quantizer.Encode([]float64{4})
	if err != nil || !reflect.DeepEqual(tie, []byte{0}) {
		t.Fatalf("tie code = %v, %v", tie, err)
	}
	decoded, err := quantizer.Decode(code)
	if err != nil || !reflect.DeepEqual(decoded, []float64{8}) {
		t.Fatalf("Lloyd mean decode = %v, %v", decoded, err)
	}
	decoded[0] = 99
	again, err := quantizer.Decode(code)
	if err != nil || !reflect.DeepEqual(again, []float64{8}) {
		t.Fatalf("decode retained caller mutation: %v, %v", again, err)
	}
	repeated, err := vector_search.TrainProductQuantizer(vectors, 1, 2, 1, 42)
	if err != nil {
		t.Fatal(err)
	}
	repeatedCode, err := repeated.Encode([]float64{9})
	if err != nil || !reflect.DeepEqual(repeatedCode, code) {
		t.Fatalf("deterministic code = %v, %v", repeatedCode, err)
	}
	invalid := [][][]float64{nil, {{0}, {1}}, {{0, 0}, {1, 1}}}
	if _, err := vector_search.TrainProductQuantizer(invalid[0], 1, 2, 1, 42); err == nil {
		t.Fatal("empty training set accepted")
	}
	if _, err := vector_search.TrainProductQuantizer(invalid[1], 0, 2, 1, 42); err == nil {
		t.Fatal("zero subvectors accepted")
	}
	if _, err := vector_search.TrainProductQuantizer(invalid[1], 1, 1, 1, 42); err == nil {
		t.Fatal("one cluster accepted")
	}
	if _, err := vector_search.TrainProductQuantizer(invalid[1], 1, 257, 1, 42); err == nil {
		t.Fatal("257 clusters accepted")
	}
	if _, err := vector_search.TrainProductQuantizer(invalid[2], 3, 2, 1, 42); err == nil {
		t.Fatal("indivisible dimensions accepted")
	}
}

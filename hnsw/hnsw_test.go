package hnsw_test

import (
	"errors"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/hnsw"
	"github.com/pschlump/pluto/vector_search"
)

func TestAddSearchAndDefensiveCopies(t *testing.T) {
	index, err := hnsw.New[string](hnsw.Config{Dim: 2, M: 8, EfConstruction: 50, Distance: hnsw.EuclideanDistance, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	vector := []float64{0, 0}
	if err := index.Add("origin", vector); err != nil {
		t.Fatal(err)
	}
	vector[0] = 100
	index.Add("x", []float64{1, 0})
	index.Add("y", []float64{0, 1})
	hits, err := index.Search([]float64{0, 0}, 2, 20)
	if err != nil || len(hits) != 2 || hits[0].ID != "origin" || hits[0].Distance != 0 {
		t.Fatalf("hits=%v err=%v", hits, err)
	}
	stored, err := index.Vector("origin")
	if err != nil || stored[0] != 0 {
		t.Fatal("Add aliases input")
	}
	stored[0] = 200
	again, _ := index.Vector("origin")
	if again[0] != 0 {
		t.Fatal("Vector aliases storage")
	}
	if index.Len() != 3 || index.Dim() != 2 || index.Config().M != 8 {
		t.Fatal("metadata")
	}
}

func TestDistanceToAndFilteredSearch(t *testing.T) {
	index, err := hnsw.New[int](hnsw.Config{Dim: 1, M: 8, EfConstruction: 50, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	for id := range 100 {
		if err := index.Add(id, []float64{float64(id)}); err != nil {
			t.Fatal(err)
		}
	}
	distance, err := index.DistanceTo(7, []float64{5})
	if err != nil || distance != 2 {
		t.Fatalf("DistanceTo = %g, %v", distance, err)
	}
	if _, err := index.DistanceTo(7, []float64{5, 6}); !errors.Is(err, hnsw.ErrDimension) {
		t.Fatalf("DistanceTo dimension error = %v", err)
	}
	if _, err := index.DistanceTo(1000, []float64{5}); !errors.Is(err, hnsw.ErrUnknownID) {
		t.Fatalf("DistanceTo unknown error = %v", err)
	}
	unfiltered, err := index.Search([]float64{50}, 10, 100)
	if err != nil {
		t.Fatal(err)
	}
	all, err := index.SearchFiltered([]float64{50}, 10, 100, nil)
	if err != nil || !reflect.DeepEqual(all, unfiltered) {
		t.Fatalf("nil filter = %v, %v; unfiltered %v", all, err, unfiltered)
	}
	even, err := index.SearchFiltered([]float64{50}, 10, 100, func(id int) bool { return id%2 == 0 })
	if err != nil || len(even) != 10 {
		t.Fatalf("filtered hits = %v, %v", even, err)
	}
	for _, hit := range even {
		if hit.ID%2 != 0 {
			t.Fatalf("filtered hit = %v", hit)
		}
	}
	exactEven, err := index.ExactSearch([]float64{50}, 10, func(id int) bool { return id%2 == 0 })
	if err != nil || !reflect.DeepEqual(exactEven, even) {
		t.Fatalf("exact even hits = %v, %v; approximate %v", exactEven, err, even)
	}
	if _, err := index.ExactSearch([]float64{50, 1}, 10, nil); !errors.Is(err, hnsw.ErrDimension) {
		t.Fatalf("exact dimension error = %v", err)
	}
	none, err := index.SearchFiltered([]float64{50}, 10, 10, func(int) bool { return false })
	if err != nil || len(none) != 0 {
		t.Fatalf("reject-all hits = %v, %v", none, err)
	}
}

func TestDefaultEuclideanExtremeValues(t *testing.T) {
	index, err := hnsw.New[int](hnsw.Config{Dim: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := index.Add(1, []float64{math.MaxFloat64, 0}); err != nil {
		t.Fatal(err)
	}
	if err := index.Add(2, []float64{1e-300, 0}); err != nil {
		t.Fatal(err)
	}
	if got, err := index.DistanceTo(1, []float64{0, 0}); err != nil || got != math.MaxFloat64 {
		t.Fatalf("maximum distance = %g, %v", got, err)
	}
	if got, err := index.DistanceTo(2, []float64{0, 0}); err != nil || got != 1e-300 {
		t.Fatalf("tiny distance = %g, %v", got, err)
	}
}

func TestValidationDeterminism(t *testing.T) {
	if _, err := hnsw.New[int](hnsw.Config{Dim: 0}); !errors.Is(err, hnsw.ErrInvalidConfig) {
		t.Fatal("invalid config")
	}
	index, _ := hnsw.New[int](hnsw.Config{Dim: 2})
	if err := index.Add(1, []float64{1}); !errors.Is(err, hnsw.ErrDimension) {
		t.Fatal("dimension")
	}
	if err := index.Add(1, []float64{1, 1}); err != nil {
		t.Fatal(err)
	}
	if err := index.Add(1, []float64{1, 1}); !errors.Is(err, hnsw.ErrDuplicateID) {
		t.Fatal("duplicate")
	}
	if _, err := index.Search([]float64{0, 0}, 1, 10); err != nil {
		t.Fatal(err)
	}
	if _, err := index.Search([]float64{0}, 1, 10); !errors.Is(err, hnsw.ErrDimension) {
		t.Fatal("query dimension")
	}
	if _, err := index.Vector(99); !errors.Is(err, hnsw.ErrUnknownID) {
		t.Fatal("unknown ID")
	}

	left, _ := hnsw.New[int](hnsw.Config{Dim: 2, Seed: 7})
	right, _ := hnsw.New[int](hnsw.Config{Dim: 2, Seed: 7})
	for n := 0; n < 100; n++ {
		vector := []float64{float64(n), float64(n % 9)}
		left.Add(n, vector)
		right.Add(n, vector)
	}
	leftHits, err := left.Search([]float64{50, 5}, 10, 50)
	if err != nil {
		t.Fatal(err)
	}
	rightHits, err := right.Search([]float64{50, 5}, 10, 50)
	if err != nil || !reflect.DeepEqual(leftHits, rightHits) {
		t.Fatal("seeded indexes differ")
	}
}

func sameVectorHits[ID comparable](left []hnsw.Hit[ID], right []vector_search.Hit[ID]) bool {
	if len(left) != len(right) {
		return false
	}
	for position := range left {
		if left[position].ID != right[position].ID || left[position].Distance != right[position].Distance {
			return false
		}
	}
	return true
}

func TestRecallAgainstExactOracle(t *testing.T) {
	const (
		count      = 600
		dimensions = 12
		queries    = 100
		k          = 10
	)
	rng := rand.New(rand.NewPCG(42, 99))
	index, err := hnsw.New[int](hnsw.Config{Dim: dimensions, M: 16, EfConstruction: 200, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	documents := make([]vector_search.Document[int], count)
	vectors := make([][]float64, count)
	for id := range count {
		vector := make([]float64, dimensions)
		center := float64(id % 6)
		for dimension := range vector {
			vector[dimension] = center + rng.NormFloat64()*.2
		}
		vectors[id] = vector
		documents[id] = vector_search.Document[int]{ID: id, Vector: vector}
		if err := index.Add(id, vector); err != nil {
			t.Fatal(err)
		}
	}
	evenDocuments := make([]vector_search.Document[int], 0, count/2)
	for _, document := range documents {
		if document.ID%2 == 0 {
			evenDocuments = append(evenDocuments, document)
		}
	}
	recall := 0.0
	for range queries {
		vector := vectors[rng.IntN(count)]
		approximate, err := index.Search(vector, k, 80)
		if err != nil {
			t.Fatal(err)
		}
		exact, err := vector_search.Search(documents, vector, k, vector_search.EuclideanDistance)
		if err != nil {
			t.Fatal(err)
		}
		scan, err := index.ExactSearch(vector, k, nil)
		if err != nil {
			t.Fatal(err)
		}
		filteredScan, err := index.ExactSearch(vector, k, func(id int) bool { return id%2 == 0 })
		if err != nil {
			t.Fatal(err)
		}
		filteredExact, err := vector_search.Search(evenDocuments, vector, k, vector_search.EuclideanDistance)
		if err != nil {
			t.Fatal(err)
		}
		if !sameVectorHits(scan, exact) || !sameVectorHits(filteredScan, filteredExact) {
			t.Fatal("exact HNSW scan disagrees with vector_search oracle")
		}
		matches := 0
		for _, hit := range approximate {
			if slices.ContainsFunc(exact, func(candidate vector_search.Hit[int]) bool { return candidate.ID == hit.ID }) {
				matches++
			}
		}
		recall += float64(matches) / k
	}
	recall /= queries
	if recall < .95 {
		t.Fatalf("recall@10=%g", recall)
	}
}

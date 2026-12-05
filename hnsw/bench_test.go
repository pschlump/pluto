package hnsw_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/pschlump/pluto/hnsw"
	"github.com/pschlump/pluto/vector_search"
)

type hnswBenchmarkData struct {
	index     *hnsw.Index[int]
	documents []vector_search.Document[int]
	query     []float64
}

func makeHNSWBenchmarkData(b *testing.B) hnswBenchmarkData {
	b.Helper()
	const dimensions = 16
	rng := rand.New(rand.NewPCG(42, 99))
	index, err := hnsw.New[int](hnsw.Config{Dim: dimensions, M: 16, EfConstruction: 200, Seed: 42})
	if err != nil {
		b.Fatal(err)
	}
	documents := make([]vector_search.Document[int], 1000)
	for id := range documents {
		vector := make([]float64, dimensions)
		for dimension := range vector {
			vector[dimension] = float64(id%10) + rng.Float64()
		}
		documents[id] = vector_search.Document[int]{ID: id, Vector: vector}
		if err := index.Add(id, vector); err != nil {
			b.Fatal(err)
		}
	}
	return hnswBenchmarkData{index: index, documents: documents, query: documents[777].Vector}
}

func BenchmarkSearch(b *testing.B) {
	data := makeHNSWBenchmarkData(b)
	exact, err := vector_search.Search(data.documents, data.query, 10, vector_search.EuclideanDistance)
	if err != nil {
		b.Fatal(err)
	}
	approximate, err := data.index.Search(data.query, 10, 80)
	if err != nil {
		b.Fatal(err)
	}
	matched := 0
	for _, hit := range approximate {
		if slices.ContainsFunc(exact, func(candidate vector_search.Hit[int]) bool { return candidate.ID == hit.ID }) {
			matched++
		}
	}
	b.ResetTimer()
	b.ReportMetric(float64(matched)/10, "recall@10")
	for b.Loop() {
		if _, err := data.index.Search(data.query, 10, 80); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExactSearch(b *testing.B) {
	data := makeHNSWBenchmarkData(b)
	b.ResetTimer()
	for b.Loop() {
		if _, err := vector_search.Search(data.documents, data.query, 10, vector_search.EuclideanDistance); err != nil {
			b.Fatal(err)
		}
	}
}

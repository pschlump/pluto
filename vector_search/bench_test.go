package vector_search_test

import (
	"testing"

	"github.com/pschlump/pluto/vector_search"
)

func BenchmarkSearch(b *testing.B) {
	documents := make([]vector_search.Document[int], 1000)
	for index := range documents {
		documents[index] = vector_search.Document[int]{ID: index, Vector: []float64{float64(index), float64(index % 17), 1}}
	}
	for b.Loop() {
		hits, err := vector_search.Search(documents, []float64{100, 4, 1}, 10, vector_search.EuclideanDistance)
		if err != nil || len(hits) != 10 {
			b.Fatal(err)
		}
	}
}

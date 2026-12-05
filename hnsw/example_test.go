package hnsw_test

import (
	"fmt"

	"github.com/pschlump/pluto/hnsw"
)

func Example() {
	index, err := hnsw.New[string](hnsw.Config{Dim: 2, M: 8, EfConstruction: 50, Distance: hnsw.CosineDistance, Seed: 42})
	if err != nil {
		panic(err)
	}
	for _, document := range []struct {
		id     string
		vector []float64
	}{{"red", []float64{1, 0}}, {"blue", []float64{0, 1}}, {"dark red", []float64{2, 0}}} {
		if err := index.Add(document.id, document.vector); err != nil {
			panic(err)
		}
	}
	hits, err := index.Search([]float64{1, .01}, 2, 20)
	if err != nil {
		panic(err)
	}
	for _, hit := range hits {
		fmt.Println(hit.ID)
	}
	// Output:
	// red
	// dark red
}

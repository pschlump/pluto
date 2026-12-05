package vector_search_test

import (
	"fmt"

	"github.com/pschlump/pluto/vector_search"
)

func ExampleSearch() {
	documents := []vector_search.Document[string]{
		{ID: "red", Vector: []float64{1, 0}},
		{ID: "blue", Vector: []float64{0, 1}},
		{ID: "dark-red", Vector: []float64{2, 0}},
	}
	hits, err := vector_search.Search(documents, []float64{1, 0.1}, 2, vector_search.CosineDistance)
	if err != nil {
		panic(err)
	}
	for _, hit := range hits {
		fmt.Println(hit.ID)
	}
	// Output:
	// red
	// dark-red
}

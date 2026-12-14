package verification

import (
	"reflect"
	"testing"

	"github.com/pschlump/pluto/hnsw"
)

func TestPhase50HNSWRegression(t *testing.T) {
	index, err := hnsw.New[int](hnsw.Config{Dim: 2, M: 4, EfConstruction: 30, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	for id := 0; id < 50; id++ {
		if err := index.Add(id, []float64{float64(id), float64(id % 5)}); err != nil {
			t.Fatal(err)
		}
	}
	first, err := index.Search([]float64{20, 0}, 5, 20)
	if err != nil {
		t.Fatal(err)
	}
	second, err := index.Search([]float64{20, 0}, 5, 20)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("search mutated results")
	}
	if len(first) != 5 {
		t.Fatalf("got %d hits", len(first))
	}
	for position := 1; position < len(first); position++ {
		if first[position-1].Distance > first[position].Distance {
			t.Fatal("hits not sorted")
		}
	}
}

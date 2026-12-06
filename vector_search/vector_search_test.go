package vector_search_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/vector_search"
)

func TestExactSearchAndTies(t *testing.T) {
	documents := []vector_search.Document[string]{
		{ID: "far", Vector: []float64{4, 0}},
		{ID: "first", Vector: []float64{1, 0}},
		{ID: "second", Vector: []float64{0, 1}},
	}
	hits, err := vector_search.Search(documents, []float64{0, 0}, 3, vector_search.EuclideanDistance)
	if err != nil {
		t.Fatal(err)
	}
	want := []vector_search.Hit[string]{{ID: "first", Distance: 1}, {ID: "second", Distance: 1}, {ID: "far", Distance: 4}}
	if !reflect.DeepEqual(hits, want) {
		t.Fatalf("hits=%v", hits)
	}
	cosine, err := vector_search.Search(documents, []float64{2, 0}, 2, vector_search.CosineDistance)
	if err != nil || cosine[0].ID != "far" || cosine[1].ID != "first" {
		t.Fatalf("cosine=%v err=%v", cosine, err)
	}
}

func TestValidation(t *testing.T) {
	documents := []vector_search.Document[int]{{ID: 1, Vector: []float64{1}}}
	if _, err := vector_search.Search(documents, []float64{1, 2}, 1, vector_search.EuclideanDistance); !errors.Is(err, vector_search.ErrDimension) {
		t.Fatal("dimension")
	}
	if _, err := vector_search.Search(documents, []float64{math.NaN()}, 1, vector_search.EuclideanDistance); !errors.Is(err, vector_search.ErrInvalid) {
		t.Fatal("NaN")
	}
	if _, err := vector_search.Search(documents, []float64{1}, 1, nil); !errors.Is(err, vector_search.ErrNilDistance) {
		t.Fatal("nil distance")
	}
	if _, err := vector_search.Search([]vector_search.Document[int]{{ID: 1, Vector: []float64{0}}}, []float64{1}, 1, vector_search.CosineDistance); !errors.Is(err, vector_search.ErrZeroVector) {
		t.Fatal("zero cosine")
	}
	if hits, err := vector_search.Search(documents, nil, 0, nil); err != nil || hits != nil {
		t.Fatal("zero k")
	}
}

func TestDistanceValues(t *testing.T) {
	if got, err := vector_search.EuclideanDistance([]float64{0, 0}, []float64{3, 4}); err != nil || got != 5 {
		t.Fatal(got, err)
	}
	if got, err := vector_search.CosineDistance([]float64{1, 0}, []float64{0, 1}); err != nil || got != 1 {
		t.Fatal(got, err)
	}
	if got, err := vector_search.CosineDistance([]float64{1, 0}, []float64{-1, 0}); err != nil || got != 2 {
		t.Fatal(got, err)
	}
	if got, err := vector_search.EuclideanDistance([]float64{math.MaxFloat64, 0}, []float64{0, 0}); err != nil || got != math.MaxFloat64 {
		t.Fatal("overflow-resistant distance", got, err)
	}
	if got, err := vector_search.EuclideanDistance([]float64{1e-300, 0}, []float64{0, 0}); err != nil || got != 1e-300 {
		t.Fatal("underflow-resistant distance", got, err)
	}
	if _, err := vector_search.EuclideanDistance([]float64{math.MaxFloat64, 0}, []float64{0, math.MaxFloat64}); !errors.Is(err, vector_search.ErrInvalid) {
		t.Fatal("unrepresentable distance should fail", err)
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hnsw

import (
	"errors"
	"slices"
	"testing"

	"github.com/pschlump/pluto/vector_search"
)

func TestCompactStorageModes(t *testing.T) {
	vectors := [][]float64{{0, 0}, {1, 1}, {2, 2}, {10, 10}}
	quantizer, err := vector_search.TrainProductQuantizer(vectors, 1, 4, 5, 42)
	if err != nil {
		t.Fatal(err)
	}
	for _, storage := range []Storage{Float32Storage, Int8Storage, Uint8Storage, ProductQuantizedStorage} {
		index, err := New[int](Config{Dim: 2, Storage: storage, Quantizer: quantizer, Seed: 42})
		if err != nil {
			t.Fatal(err)
		}
		for id, vector := range vectors {
			if err := index.Add(id, vector); err != nil {
				t.Fatalf("storage %d Add: %v", storage, err)
			}
		}
		hits, err := index.Search([]float64{1, 1}, 1, 100)
		if err != nil || len(hits) != 1 || hits[0].ID != 1 {
			t.Errorf("storage %d hits = %v, %v", storage, hits, err)
		}
		if index.MemoryBytes() == 0 {
			t.Errorf("storage %d has zero memory estimate", storage)
		}
	}
}

func TestMemoryLimitAndGraphRepairDelete(t *testing.T) {
	index, err := New[int](Config{Dim: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := index.Add(0, []float64{0, 0}); err != nil {
		t.Fatal(err)
	}
	index.config.MaxMemoryBytes = index.memoryBytes + 100
	if err := index.Add(1, []float64{1, 1}); !errors.Is(err, ErrMemoryLimit) {
		t.Fatalf("memory error = %v", err)
	}
	if index.Len() != 1 {
		t.Fatalf("memory rejection mutated index")
	}

	index, err = New[int](Config{Dim: 2, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	for id := range 5 {
		if err := index.Add(id, []float64{float64(id), 0}); err != nil {
			t.Fatal(err)
		}
	}
	if err := index.Delete(0); err != nil {
		t.Fatal(err)
	}
	if err := index.Delete(2); err != nil {
		t.Fatal(err)
	}
	if index.Len() != 3 {
		t.Fatalf("Len = %d", index.Len())
	}
	if _, err := index.Vector(0); !errors.Is(err, ErrUnknownID) {
		t.Fatalf("deleted Vector error = %v", err)
	}
	if err := index.Delete(0); !errors.Is(err, ErrUnknownID) {
		t.Fatalf("second Delete error = %v", err)
	}
	ids := make([]int, 0)
	for id := range index.All() {
		ids = append(ids, id)
	}
	if !slices.Equal(ids, []int{1, 3, 4}) {
		t.Fatalf("All = %v", ids)
	}
	hits, err := index.Search([]float64{4, 0}, 3, 100)
	if err != nil || len(hits) != 3 {
		t.Fatalf("search after delete = %v, %v", hits, err)
	}
	for _, hit := range hits {
		if hit.ID == 0 || hit.ID == 2 {
			t.Fatalf("deleted hit = %v", hits)
		}
	}
}

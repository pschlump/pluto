/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hnsw

import (
	"slices"
	"testing"
)

func TestSnapshotRestore(t *testing.T) {
	config := Config{Dim: 2, M: 4, EfConstruction: 20, Seed: 42}
	index, err := New[int](config)
	if err != nil {
		t.Fatal(err)
	}
	for id := range 20 {
		if err := index.Add(id, []float64{float64(id), float64(id % 3)}); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := index.Snapshot()
	restored, err := Restore(config, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range [][]float64{{0, 0}, {9, 1}, {19, 2}} {
		want, err := index.Search(query, 5, 20)
		if err != nil {
			t.Fatal(err)
		}
		got, err := restored.Search(query, 5, 20)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("restored Search(%v) = %v, %v; want %v", query, got, err, want)
		}
	}
	snapshot.Nodes[0].Vector[0] = 999
	if vector, _ := index.Vector(snapshot.Nodes[0].ID); vector[0] == 999 {
		t.Fatal("snapshot aliases graph vector storage")
	}
}

func TestRestoreRejectsInvalidSnapshot(t *testing.T) {
	index, err := New[int](Config{Dim: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := index.Add(1, []float64{1, 2}); err != nil {
		t.Fatal(err)
	}
	snapshot := index.Snapshot()
	snapshot.Nodes[0].Links[0] = []int{2}
	if _, err := Restore(Config{Dim: 2}, snapshot); err == nil {
		t.Fatal("invalid graph link was accepted")
	}
}

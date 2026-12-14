package hnsw

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func phase50Snapshot[ID comparable](index *Index[ID]) []*node[ID] {
	result := make([]*node[ID], len(index.nodes))
	for position, current := range index.nodes {
		links := make([][]int, len(current.links))
		for level := range current.links {
			links[level] = slices.Clone(current.links[level])
		}
		result[position] = &node[ID]{id: current.id, vector: slices.Clone(current.vector), level: current.level, links: links}
	}
	return result
}

func phase50Validate(t *testing.T, index *Index[int]) {
	t.Helper()
	if len(index.nodes) != len(index.ids) {
		t.Fatal("node/ID bijection")
	}
	for position, current := range index.nodes {
		if index.ids[current.id] != position || len(current.links) != current.level+1 || current.level < 0 || current.level > 64 {
			t.Fatalf("invalid node %d", position)
		}
		for level, links := range current.links {
			maximum := index.config.M
			if level == 0 {
				maximum *= 2
			}
			if len(links) > maximum {
				t.Fatalf("node %d level %d degree %d > %d", position, level, len(links), maximum)
			}
			seen := map[int]bool{}
			for _, neighbor := range links {
				if neighbor < 0 || neighbor >= len(index.nodes) || neighbor == position || seen[neighbor] {
					t.Fatalf("invalid link %d -> %d", position, neighbor)
				}
				seen[neighbor] = true
			}
		}
	}
}

func TestPhase50GraphInvariantsAndSeededLevels(t *testing.T) {
	left, _ := New[int](Config{Dim: 2, M: 4, EfConstruction: 30, Seed: 17})
	right, _ := New[int](Config{Dim: 2, M: 4, EfConstruction: 30, Seed: 17})
	for id := 0; id < 160; id++ {
		vector := []float64{float64(id), float64(id % 11)}
		if err := left.Add(id, vector); err != nil {
			t.Fatal(err)
		}
		if err := right.Add(id, vector); err != nil {
			t.Fatal(err)
		}
		phase50Validate(t, left)
	}
	if !reflect.DeepEqual(phase50Snapshot(left), phase50Snapshot(right)) {
		t.Fatal("seeded graph construction differed")
	}
	nonzero := false
	for _, current := range left.nodes {
		nonzero = nonzero || current.level > 0
	}
	if !nonzero {
		t.Fatal("seeded levels never exceeded zero")
	}
}

func TestPhase50BoundedVisitedSearchAndDiversification(t *testing.T) {
	index, _ := New[int](Config{Dim: 1, M: 4, EfConstruction: 20, Seed: 9})
	for id := 0; id < 40; id++ {
		if err := index.Add(id, []float64{float64(id)}); err != nil {
			t.Fatal(err)
		}
	}
	before := phase50Snapshot(index)
	entry, maxLevel := index.entry, index.maxLevel
	candidates, err := index.searchLayer([]float64{20}, []int{index.entry}, 7, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) == 0 || len(candidates) > 7 {
		t.Fatalf("candidate count %d", len(candidates))
	}
	seen := map[int]bool{}
	for position, candidate := range candidates {
		if seen[candidate.node] || position > 0 && candidates[position-1].distance > candidate.distance {
			t.Fatal("duplicate or unstable candidates")
		}
		seen[candidate.node] = true
	}
	if _, err := index.Search([]float64{20}, 10, 30); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, phase50Snapshot(index)) || entry != index.entry || maxLevel != index.maxLevel {
		t.Fatal("query mutated graph")
	}

	origin, _ := New[int](Config{Dim: 1, M: 4, EfConstruction: 20})
	for id := 0; id < 4; id++ {
		if err := origin.Add(id, []float64{float64(id)}); err != nil {
			t.Fatal(err)
		}
	}
	candidates = []candidate{{node: 0, distance: 0}, {node: 1, distance: 1}, {node: 2, distance: 2}, {node: 3, distance: 3}}
	selected, err := origin.selectNeighbors([]float64{0}, candidates, 4)
	if err != nil {
		t.Fatal(err)
	}
	for a := 0; a < len(selected); a++ {
		for b := a + 1; b < len(selected); b++ {
			distance, _ := origin.distance(origin.nodes[selected[a].node].vector, origin.nodes[selected[b].node].vector)
			if distance < selected[b].distance {
				t.Fatal("selected neighbors are not diversified")
			}
		}
	}
}

func TestPhase50RejectsInvalidDistance(t *testing.T) {
	index, _ := New[int](Config{Dim: 1, Distance: func(a, b []float64) (float64, error) { return -1, nil }})
	if err := index.Add(0, []float64{0}); err != nil {
		t.Fatal(err)
	}
	if _, err := index.Search([]float64{0}, 1, 1); !errors.Is(err, ErrInvalidVector) {
		t.Fatalf("negative distance: %v", err)
	}
}

package hnsw

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/vector_search"
)

func phase50Snapshot[ID comparable](index *Index[ID]) []*node[ID] {
	result := make([]*node[ID], len(index.nodes))
	for position, current := range index.nodes {
		links := make([][]int, len(current.links))
		for level := range current.links {
			links[level] = slices.Clone(current.links[level])
		}
		result[position] = &node[ID]{
			id: current.id, vector: slices.Clone(current.vector), float32s: slices.Clone(current.float32s),
			signed: slices.Clone(current.signed), unsigned: slices.Clone(current.unsigned), pqCode: slices.Clone(current.pqCode),
			scale: current.scale, level: current.level, links: links, deleted: current.deleted,
		}
	}
	return result
}

func phase50Validate(t *testing.T, index *Index[int]) {
	t.Helper()
	if len(index.ids) != index.live {
		t.Fatal("live node/ID bijection")
	}
	live, maxLevel := 0, -1
	for position, current := range index.nodes {
		if current.deleted {
			if len(current.links) != 0 {
				t.Fatalf("deleted node %d retained links", position)
			}
			continue
		}
		live++
		maxLevel = max(maxLevel, current.level)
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
				if neighbor < 0 || neighbor >= len(index.nodes) || neighbor == position || seen[neighbor] || index.nodes[neighbor].deleted || index.nodes[neighbor].level < level {
					t.Fatalf("invalid link %d -> %d", position, neighbor)
				}
				seen[neighbor] = true
			}
		}
	}
	if live != index.live {
		t.Fatalf("live count %d != %d", live, index.live)
	}
	if live == 0 {
		if index.entry != -1 || index.maxLevel != -1 {
			t.Fatal("empty live graph retained entry")
		}
	} else if index.entry < 0 || index.entry >= len(index.nodes) || index.nodes[index.entry].deleted || index.maxLevel != maxLevel {
		t.Fatal("invalid live graph entry or maximum level")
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

func TestPhase50DeletionRestartAndSnapshotValidation(t *testing.T) {
	config := Config{Dim: 2, M: 4, EfConstruction: 32, Seed: 9}
	index, err := New[int](config)
	if err != nil {
		t.Fatal(err)
	}
	for id := 0; id < 36; id++ {
		if err := index.Add(id, []float64{float64(id) / 7, float64(id % 5)}); err != nil {
			t.Fatal(err)
		}
	}
	query := []float64{2.25, 1.5}
	expected, err := index.ExactSearch(query, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	approximate, err := index.Search(query, 10, 40)
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	errorsFound := make(chan error, 16)
	for worker := 0; worker < 16; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				hits, searchErr := index.Search(query, 10, 40)
				if searchErr != nil {
					errorsFound <- searchErr
					return
				}
				exact, exactErr := index.ExactSearch(query, 10, nil)
				if exactErr != nil || !reflect.DeepEqual(hits, approximate) || !reflect.DeepEqual(exact, expected) {
					errorsFound <- errors.New("concurrent reader changed results")
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Fatal(err)
	}

	if err := index.Delete(index.nodes[index.entry].id); err != nil {
		t.Fatal(err)
	}
	for id := 0; id < 36; id += 4 {
		if _, err := index.Vector(id); err == nil {
			if err := index.Delete(id); err != nil {
				t.Fatal(err)
			}
		}
		phase50Validate(t, index)
	}
	if err := index.Delete(5); err != nil {
		t.Fatal(err)
	}
	if err := index.Add(5, []float64{50, 50}); err != nil {
		t.Fatal(err)
	}
	phase50Validate(t, index)
	phase50CheckExact(t, index, query, nil)
	phase50CheckExact(t, index, query, func(id int) bool { return id%2 == 1 })
	filtered, err := index.SearchFiltered(query, 10, 40, func(id int) bool { return id%2 == 1 })
	if err != nil {
		t.Fatal(err)
	}
	for _, hit := range filtered {
		if hit.ID%2 != 1 {
			t.Fatalf("filtered result %d", hit.ID)
		}
	}

	snapshot := index.Snapshot()
	restored, err := Restore(config, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	phase50Validate(t, restored)
	if !reflect.DeepEqual(snapshot, restored.Snapshot()) {
		t.Fatal("snapshot round trip changed tombstones or topology")
	}
	phase50CheckExact(t, restored, query, nil)
	if restored.Add(1000, []float64{100, 100}) != nil {
		t.Fatal("restore add")
	}
	if value, _ := index.Vector(1000); value != nil {
		t.Fatal("restore shared vector state")
	}

	for len(index.ids) != 0 {
		for id := range index.ids {
			if err := index.Delete(id); err != nil {
				t.Fatal(err)
			}
			break
		}
		phase50Validate(t, index)
	}
	emptyLiveSnapshot := index.Snapshot()
	emptyLive, err := Restore(config, emptyLiveSnapshot)
	if err != nil {
		t.Fatalf("restore all-tombstone graph: %v", err)
	}
	phase50Validate(t, emptyLive)
	if err := emptyLive.Add(2000, []float64{2, 2}); err != nil {
		t.Fatal(err)
	}
	phase50Validate(t, emptyLive)
	if err := index.Add(2000, []float64{2, 2}); err != nil {
		t.Fatalf("restart after all deletions: %v", err)
	}
	phase50Validate(t, index)
}

func phase50CheckExact(t *testing.T, index *Index[int], query []float64, accept func(int) bool) {
	t.Helper()
	documents := make([]vector_search.Document[int], 0, index.Len())
	for id := range index.All() {
		vector, err := index.Vector(id)
		if err != nil {
			t.Fatal(err)
		}
		if accept == nil || accept(id) {
			documents = append(documents, vector_search.Document[int]{ID: id, Vector: vector})
		}
	}
	expected, err := vector_search.Search(documents, query, min(10, len(documents)), vector_search.EuclideanDistance)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := index.ExactSearch(query, 10, accept)
	if err != nil {
		t.Fatal(err)
	}
	if len(actual) != len(expected) {
		t.Fatalf("exact result count %d != %d", len(actual), len(expected))
	}
	for position := range actual {
		if actual[position].ID != expected[position].ID || actual[position].Distance != expected[position].Distance {
			t.Fatalf("exact result %d: %#v != %#v", position, actual[position], expected[position])
		}
	}
}

func TestPhase50HostileSnapshotsAndMemoryAtomicity(t *testing.T) {
	config := Config{Dim: 2, M: 2, EfConstruction: 16, Seed: 4}
	index, err := New[int](config)
	if err != nil {
		t.Fatal(err)
	}
	for id := 0; id < 8; id++ {
		if err := index.Add(id, []float64{float64(id), float64(id % 3)}); err != nil {
			t.Fatal(err)
		}
	}
	before := index.Snapshot()
	index.config.MaxMemoryBytes = index.MemoryBytes()
	if err := index.Add(100, []float64{100, 100}); !errors.Is(err, ErrMemoryLimit) {
		t.Fatalf("memory limit: %v", err)
	}
	if !reflect.DeepEqual(before, index.Snapshot()) {
		t.Fatal("memory rejection mutated graph")
	}

	quantizer, err := vector_search.TrainProductQuantizer([][]float64{{0, 0}, {8, 8}}, 2, 2, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	compactConfig := Config{Dim: 2, Storage: ProductQuantizedStorage, Quantizer: quantizer}
	compact, err := New[int](compactConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := compact.Add(1, []float64{0, 0}); err != nil {
		t.Fatal(err)
	}
	bad := compact.Snapshot()
	bad.Nodes[0].PQCode[0] = 99
	if _, err := Restore(compactConfig, bad); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("invalid product code: %v", err)
	}
	floatConfig := Config{Dim: 1, Storage: Float32Storage}
	floatIndex, err := New[int](floatConfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := floatIndex.Add(1, []float64{math.MaxFloat64}); !errors.Is(err, ErrInvalidVector) {
		t.Fatalf("non-finite float32 conversion: %v", err)
	}
	if err := floatIndex.Add(1, []float64{1}); err != nil {
		t.Fatal(err)
	}
	badFloat := floatIndex.Snapshot()
	badFloat.Nodes[0].Float32s[0] = float32(math.Inf(1))
	if _, err := Restore(floatConfig, badFloat); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("infinite snapshot vector: %v", err)
	}

	valid := index.Snapshot()
	cases := []func(*Snapshot[int]){
		func(snapshot *Snapshot[int]) { snapshot.Nodes[1].ID = snapshot.Nodes[0].ID },
		func(snapshot *Snapshot[int]) { snapshot.Nodes[0].Links[0] = []int{0} },
		func(snapshot *Snapshot[int]) { snapshot.Nodes[0].Links[0] = []int{1, 1} },
		func(snapshot *Snapshot[int]) { snapshot.Nodes[0].Links[0] = []int{1, 2, 3, 4, 5} },
	}
	for number, corrupt := range cases {
		snapshot := index.Snapshot()
		corrupt(&snapshot)
		if _, err := Restore(config, snapshot); err == nil {
			t.Fatalf("hostile snapshot %d accepted", number)
		}
	}
	if _, err := Restore(config, valid); err != nil {
		t.Fatal(err)
	}
	deletedLinks := Snapshot[int]{
		Nodes: []SnapshotNode[int]{{ID: 1, Vector: []float64{1, 1}, Level: 0, Links: [][]int{{}}, Deleted: true}},
		Entry: -1, MaxLevel: -1, Live: 0,
	}
	if _, err := Restore(config, deletedLinks); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("deleted node retained links: %v", err)
	}
	lowerLevel := Snapshot[int]{
		Nodes: []SnapshotNode[int]{
			{ID: 1, Vector: []float64{1, 1}, Level: 1, Links: [][]int{{}, {1}}},
			{ID: 2, Vector: []float64{2, 2}, Level: 0, Links: [][]int{{}}},
		},
		Entry: 0, MaxLevel: 1, Live: 2,
	}
	if _, err := Restore(config, lowerLevel); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("link to lower-level node: %v", err)
	}
}

func TestPhase50VisitedGenerationWrap(t *testing.T) {
	index, err := New[int](Config{Dim: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := index.Add(1, []float64{1}); err != nil {
		t.Fatal(err)
	}
	buffer := &visitedBuffer{marks: []uint32{7}, generation: ^uint32(0)}
	index.visitedPool.Put(buffer)
	acquired, stamp := index.acquireVisited()
	if stamp != 1 || acquired.generation != 1 || acquired.marks[0] != 0 {
		t.Fatalf("generation %d stamp %d marks %v", acquired.generation, stamp, acquired.marks)
	}
	index.releaseVisited(acquired)
}

func TestPhase50InternalSearchAndDegreeBounds(t *testing.T) {
	index, err := New[int](Config{Dim: 1, M: 2, EfConstruction: 8, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	for id, value := range []float64{0, 2, 4} {
		if err := index.Add(id, []float64{value}); err != nil {
			t.Fatal(err)
		}
	}
	layer, err := index.searchLayer([]float64{0}, []int{0}, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(layer) != 2 {
		t.Fatalf("bounded layer returned %d candidates", len(layer))
	}
	selected, err := index.selectNeighbors([]float64{0}, []candidate{{node: 0, distance: 0, order: 0}, {node: 1, distance: 2, order: 1}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 {
		t.Fatalf("equal diversification boundary rejected candidate: %d", len(selected))
	}

	dense, err := New[int](Config{Dim: 2, M: 2, EfConstruction: 16, Seed: 3})
	if err != nil {
		t.Fatal(err)
	}
	for id := 0; id < 64; id++ {
		angle := float64(id) * 0.37
		if err := dense.Add(id, []float64{math.Cos(angle), math.Sin(angle)}); err != nil {
			t.Fatal(err)
		}
	}
	maximum := 0
	for _, node := range dense.nodes {
		maximum = max(maximum, len(node.links[0]))
	}
	if maximum <= dense.config.M {
		t.Fatalf("base layer never exceeded ordinary degree cap: %d", maximum)
	}
}

func TestPhase52RestoreUsesNormalizedDegreeCap(t *testing.T) {
	index, err := New[int](Config{Dim: 2, Seed: 42})
	if err != nil {
		t.Fatal(err)
	}
	for number := range 40 {
		if err := index.Add(number, []float64{float64(number), float64(number % 7)}); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := Restore(Config{Dim: 2, Seed: 42}, index.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if restored.Len() != index.Len() || restored.config.M != index.config.M || restored.MemoryBytes() == 0 {
		t.Fatalf("restored Len/M/Memory = %d/%d/%d, want %d/%d/nonzero", restored.Len(), restored.config.M, restored.MemoryBytes(), index.Len(), index.config.M)
	}
}

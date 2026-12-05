/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hnsw implements Hierarchical Navigable Small World approximate
// nearest-neighbor search over generic IDs and caller-provided float64 vectors.
// Incremental insertion builds layered proximity graphs with bounded candidate
// exploration and diversified neighbor selection. Results are approximate;
// evaluate recall against vector_search.Search for the target workload.
//
// An Index is mutable and not safe for concurrent use. Deletion, persistence,
// filtering, embedding generation, and distributed operation are deliberately
// outside this focused algorithm package. Vectors are copied on Add and Vector.
package hnsw

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"

	"github.com/pschlump/pluto/vector_search"
)

var (
	ErrDimension     = errors.New("hnsw: vector dimension mismatch")
	ErrInvalidVector = errors.New("hnsw: vectors must contain finite numbers")
	ErrDuplicateID   = errors.New("hnsw: duplicate ID")
	ErrUnknownID     = errors.New("hnsw: unknown ID")
	ErrInvalidConfig = errors.New("hnsw: invalid configuration")
	ErrNilIndex      = errors.New("hnsw: nil or zero-value index")
)

// Config controls graph construction and search. Dim is required. Zero M and
// EfConstruction default to 16 and 200. Nil Distance selects EuclideanDistance.
// Seed makes level assignment deterministic for a fixed insertion order.
type Config struct {
	Dim            int
	M              int
	EfConstruction int
	Distance       vector_search.Distance
	Seed           uint64
}

// Hit is one approximate nearest neighbor.
type Hit[ID comparable] struct {
	ID       ID
	Distance float64
}

type node[ID comparable] struct {
	id     ID
	vector []float64
	level  int
	links  [][]int
}

// Index is an incremental HNSW graph. Its zero value reads as empty but needs
// New before Add or Search.
type Index[ID comparable] struct {
	config     Config
	distanceFn vector_search.Distance
	rng        *rand.Rand
	nodes      []*node[ID]
	ids        map[ID]int
	entry      int
	maxLevel   int
	levelMul   float64
}

// New validates config and creates an empty index.
func New[ID comparable](config Config) (*Index[ID], error) {
	if config.Dim <= 0 {
		return nil, ErrInvalidConfig
	}
	if config.M == 0 {
		config.M = 16
	}
	if config.EfConstruction == 0 {
		config.EfConstruction = 200
	}
	if config.M < 2 || config.EfConstruction < config.M {
		return nil, ErrInvalidConfig
	}
	if config.Distance == nil {
		config.Distance = EuclideanDistance
	}
	return &Index[ID]{
		config: config, distanceFn: config.Distance,
		rng: rand.New(rand.NewPCG(config.Seed, config.Seed^0x9e3779b97f4a7c15)),
		ids: make(map[ID]int), entry: -1, maxLevel: -1,
		levelMul: 1 / math.Log(float64(config.M)),
	}, nil
}

// Len returns the number of indexed vectors.
func (i *Index[ID]) Len() int {
	if i == nil {
		return 0
	}
	return len(i.nodes)
}

// Dim returns the required vector dimension.
func (i *Index[ID]) Dim() int {
	if i == nil {
		return 0
	}
	return i.config.Dim
}

// Config returns the effective configuration, including defaults.
func (i *Index[ID]) Config() Config {
	if i == nil {
		return Config{}
	}
	return i.config
}

// Vector returns a caller-owned copy of an indexed vector.
func (i *Index[ID]) Vector(id ID) ([]float64, error) {
	if i == nil {
		return nil, ErrNilIndex
	}
	position, found := i.ids[id]
	if !found {
		return nil, ErrUnknownID
	}
	return slices.Clone(i.nodes[position].vector), nil
}

// Add inserts a copied vector. Duplicate IDs, invalid dimensions, NaN, and
// infinity return errors. Custom Distance functions should be deterministic and
// total for all valid vectors; a custom distance error aborts the operation and
// may require rebuilding an index if the function violates that expectation.
func (i *Index[ID]) Add(id ID, vector []float64) error {
	if i == nil || i.ids == nil {
		return ErrNilIndex
	}
	if _, exists := i.ids[id]; exists {
		return ErrDuplicateID
	}
	if len(vector) != i.config.Dim {
		return fmt.Errorf("%w: got %d, want %d", ErrDimension, len(vector), i.config.Dim)
	}
	for _, value := range vector {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return ErrInvalidVector
		}
	}
	newNode := &node[ID]{id: id, vector: slices.Clone(vector), level: i.randomLevel()}
	newNode.links = make([][]int, newNode.level+1)
	position := len(i.nodes)
	i.nodes = append(i.nodes, newNode)
	i.ids[id] = position
	if position == 0 {
		i.entry, i.maxLevel = 0, newNode.level
		return nil
	}

	entrypoint := i.entry
	for level := i.maxLevel; level > newNode.level; level-- {
		closest, err := i.greedy(vector, entrypoint, level)
		if err != nil {
			return err
		}
		entrypoint = closest
	}
	for level := min(i.maxLevel, newNode.level); level >= 0; level-- {
		candidates, err := i.searchLayer(vector, []int{entrypoint}, i.config.EfConstruction, level)
		if err != nil {
			return err
		}
		selected, err := i.selectNeighbors(vector, candidates, i.config.M)
		if err != nil {
			return err
		}
		for _, selectedCandidate := range selected {
			newNode.links[level] = append(newNode.links[level], selectedCandidate.node)
		}
		for _, selectedCandidate := range selected {
			neighbor := i.nodes[selectedCandidate.node]
			neighbor.links[level] = append(neighbor.links[level], position)
			maxLinks := i.config.M
			if level == 0 {
				maxLinks *= 2
			}
			if len(neighbor.links[level]) > maxLinks {
				connected := make([]candidate, 0, len(neighbor.links[level]))
				for _, linked := range neighbor.links[level] {
					distance, err := i.distance(neighbor.vector, i.nodes[linked].vector)
					if err != nil {
						return err
					}
					connected = append(connected, candidate{node: linked, distance: distance, order: linked})
				}
				sortCandidates(connected)
				kept, err := i.selectNeighbors(neighbor.vector, connected, maxLinks)
				if err != nil {
					return err
				}
				neighbor.links[level] = neighbor.links[level][:0]
				for _, candidate := range kept {
					neighbor.links[level] = append(neighbor.links[level], candidate.node)
				}
			}
		}
		if len(candidates) != 0 {
			entrypoint = candidates[0].node
		}
	}
	if newNode.level > i.maxLevel {
		i.entry, i.maxLevel = position, newNode.level
	}
	return nil
}

// Search returns approximate top-k hits in increasing distance order. efSearch
// controls layer-zero candidate breadth and is raised to at least k. Zero uses
// max(k,EfConstruction). Equal distances use insertion order. Search does not
// mutate the index.
func (i *Index[ID]) Search(query []float64, k, efSearch int) ([]Hit[ID], error) {
	if i == nil || i.ids == nil {
		return nil, ErrNilIndex
	}
	if len(query) != i.config.Dim {
		return nil, ErrDimension
	}
	for _, value := range query {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, ErrInvalidVector
		}
	}
	if k <= 0 || len(i.nodes) == 0 {
		return nil, nil
	}
	if efSearch == 0 {
		efSearch = max(k, i.config.EfConstruction)
	}
	efSearch = max(efSearch, k)
	entrypoint := i.entry
	for level := i.maxLevel; level > 0; level-- {
		closest, err := i.greedy(query, entrypoint, level)
		if err != nil {
			return nil, err
		}
		entrypoint = closest
	}
	candidates, err := i.searchLayer(query, []int{entrypoint}, efSearch, 0)
	if err != nil {
		return nil, err
	}
	count := min(k, len(candidates))
	hits := make([]Hit[ID], count)
	for index := 0; index < count; index++ {
		candidate := candidates[index]
		hits[index] = Hit[ID]{ID: i.nodes[candidate.node].id, Distance: candidate.distance}
	}
	return hits, nil
}

func (i *Index[ID]) randomLevel() int {
	value := 1 - i.rng.Float64()
	level := int(math.Floor(-math.Log(value) * i.levelMul))
	return min(level, 64)
}

func (i *Index[ID]) greedy(query []float64, entrypoint, level int) (int, error) {
	current := entrypoint
	best, err := i.distance(query, i.nodes[current].vector)
	if err != nil {
		return 0, err
	}
	for {
		changed := false
		for _, neighbor := range i.nodes[current].links[level] {
			distance, err := i.distance(query, i.nodes[neighbor].vector)
			if err != nil {
				return 0, err
			}
			if distance < best || distance == best && neighbor < current {
				current, best, changed = neighbor, distance, true
			}
		}
		if !changed {
			return current, nil
		}
	}
}

func (i *Index[ID]) distance(a, b []float64) (float64, error) {
	distance, err := i.distanceFn(a, b)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(distance) || math.IsInf(distance, 0) || distance < 0 {
		return 0, ErrInvalidVector
	}
	return distance, nil
}

// EuclideanDistance is vector_search.EuclideanDistance.
func EuclideanDistance(a, b []float64) (float64, error) {
	return vector_search.EuclideanDistance(a, b)
}

// CosineDistance is vector_search.CosineDistance.
func CosineDistance(a, b []float64) (float64, error) {
	return vector_search.CosineDistance(a, b)
}

type candidate struct {
	node     int
	distance float64
	order    int
}

type minCandidates []candidate

func (q minCandidates) Len() int { return len(q) }
func (q minCandidates) Less(a, b int) bool {
	return q[a].distance < q[b].distance || q[a].distance == q[b].distance && q[a].order < q[b].order
}
func (q minCandidates) Swap(a, b int)   { q[a], q[b] = q[b], q[a] }
func (q *minCandidates) Push(value any) { *q = append(*q, value.(candidate)) }
func (q *minCandidates) Pop() any {
	old := *q
	value := old[len(old)-1]
	*q = old[:len(old)-1]
	return value
}

type maxCandidates []candidate

func (q maxCandidates) Len() int { return len(q) }
func (q maxCandidates) Less(a, b int) bool {
	return q[a].distance > q[b].distance || q[a].distance == q[b].distance && q[a].order > q[b].order
}
func (q maxCandidates) Swap(a, b int)   { q[a], q[b] = q[b], q[a] }
func (q *maxCandidates) Push(value any) { *q = append(*q, value.(candidate)) }
func (q *maxCandidates) Pop() any {
	old := *q
	value := old[len(old)-1]
	*q = old[:len(old)-1]
	return value
}

func (i *Index[ID]) searchLayer(query []float64, entrypoints []int, ef, level int) ([]candidate, error) {
	visited := make(map[int]struct{}, ef*2)
	candidates := minCandidates{}
	nearest := maxCandidates{}
	for _, entrypoint := range entrypoints {
		if _, exists := visited[entrypoint]; exists {
			continue
		}
		visited[entrypoint] = struct{}{}
		distance, err := i.distance(query, i.nodes[entrypoint].vector)
		if err != nil {
			return nil, err
		}
		value := candidate{node: entrypoint, distance: distance, order: entrypoint}
		heap.Push(&candidates, value)
		heap.Push(&nearest, value)
	}
	for candidates.Len() != 0 {
		closest := heap.Pop(&candidates).(candidate)
		furthest := nearest[0]
		if nearest.Len() >= ef && closest.distance > furthest.distance {
			break
		}
		for _, neighbor := range i.nodes[closest.node].links[level] {
			if _, exists := visited[neighbor]; exists {
				continue
			}
			visited[neighbor] = struct{}{}
			distance, err := i.distance(query, i.nodes[neighbor].vector)
			if err != nil {
				return nil, err
			}
			value := candidate{node: neighbor, distance: distance, order: neighbor}
			furthest = nearest[0]
			if nearest.Len() < ef || value.distance < furthest.distance || value.distance == furthest.distance && value.order < furthest.order {
				heap.Push(&candidates, value)
				heap.Push(&nearest, value)
				if nearest.Len() > ef {
					heap.Pop(&nearest)
				}
			}
		}
	}
	result := []candidate(nearest)
	sortCandidates(result)
	return result, nil
}

func (i *Index[ID]) selectNeighbors(query []float64, candidates []candidate, maximum int) ([]candidate, error) {
	selected := make([]candidate, 0, min(maximum, len(candidates)))
	for _, candidate := range candidates {
		accept := true
		for _, existing := range selected {
			distance, err := i.distance(i.nodes[candidate.node].vector, i.nodes[existing.node].vector)
			if err != nil {
				return nil, err
			}
			if distance < candidate.distance {
				accept = false
				break
			}
		}
		if accept {
			selected = append(selected, candidate)
			if len(selected) == maximum {
				break
			}
		}
	}
	return selected, nil
}

func sortCandidates(candidates []candidate) {
	sort.SliceStable(candidates, func(a, b int) bool {
		if candidates[a].distance != candidates[b].distance {
			return candidates[a].distance < candidates[b].distance
		}
		return candidates[a].order < candidates[b].order
	})
}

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
// An Index is mutable and not safe for concurrent use. Delete removes live entries,
// removes links, and reconnects/prunes former neighbors. Snapshot and Restore
// persist encoded vectors and graph topology. Embedding generation and distributed
// operation remain outside this focused algorithm package. Vectors are encoded on Add and reconstructed by Vector.
package hnsw

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"math/rand/v2"
	"slices"
	"sync"

	"github.com/pschlump/pluto/vector_search"
)

var (
	ErrDimension     = errors.New("hnsw: vector dimension mismatch")
	ErrInvalidVector = errors.New("hnsw: vectors must contain finite numbers")
	ErrDuplicateID   = errors.New("hnsw: duplicate ID")
	ErrUnknownID     = errors.New("hnsw: unknown ID")
	ErrInvalidConfig = errors.New("hnsw: invalid configuration")
	ErrNilIndex      = errors.New("hnsw: nil or zero-value index")
	ErrMemoryLimit   = errors.New("hnsw: memory limit exceeded")
)

// Storage controls vector representation. Float64Storage is the default. Float32
// rounds to float32; Int8Storage applies per-vector signed scalar quantization;
// Uint8Storage stores rounded byte values; ProductQuantizedStorage uses Quantizer.
type Storage uint8

const (
	Float64Storage Storage = iota
	Float32Storage
	Int8Storage
	Uint8Storage
	ProductQuantizedStorage
)

// Config controls graph construction and search. Dim is required. Zero M and
// EfConstruction default to 16 and 200. Nil Distance selects EuclideanDistance.
// Seed makes level assignment deterministic. MaxMemoryBytes zero is unlimited;
// the limit uses a documented in-memory estimate and rejects additions before
// graph mutation. Quantizer is required for ProductQuantizedStorage.
type Config struct {
	Dim            int
	M              int
	EfConstruction int
	Distance       vector_search.Distance
	Seed           uint64
	Storage        Storage
	Quantizer      *vector_search.ProductQuantizer
	MaxMemoryBytes uint64
}

// Hit is one approximate nearest neighbor.
type Hit[ID comparable] struct {
	ID       ID
	Distance float64
}

type node[ID comparable] struct {
	id       ID
	vector   []float64
	float32s []float32
	signed   []int8
	unsigned []byte
	pqCode   []byte
	scale    float64
	level    int
	links    [][]int
	deleted  bool
}

// Index is an incremental HNSW graph. Its zero value reads as empty but needs
// New before Add or Search.
type Index[ID comparable] struct {
	config           Config
	distanceFn       vector_search.Distance
	defaultEuclidean bool
	rng              *rand.Rand
	nodes            []*node[ID]
	ids              map[ID]int
	entry            int
	maxLevel         int
	levelMul         float64
	memoryBytes      uint64
	live             int
	visitedPool      sync.Pool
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
	if config.Storage > ProductQuantizedStorage {
		return nil, ErrInvalidConfig
	}
	if config.Storage == ProductQuantizedStorage && (config.Quantizer == nil || config.Quantizer.Dim() != config.Dim) {
		return nil, fmt.Errorf("%w: product quantizer dimension mismatch", ErrInvalidConfig)
	}
	defaultEuclidean := config.Distance == nil
	if config.Distance == nil {
		config.Distance = EuclideanDistance
	}
	return &Index[ID]{
		config: config, distanceFn: config.Distance, defaultEuclidean: defaultEuclidean,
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
	return i.live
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
	if !found || i.nodes[position].deleted {
		return nil, ErrUnknownID
	}
	return i.nodeVector(i.nodes[position]), nil
}

// DistanceTo computes the configured distance from query to one live indexed
// vector without copying Float64 storage. Compact storage is reconstructed for
// the calculation. The query must have the configured dimension and finite values.
func (i *Index[ID]) DistanceTo(id ID, query []float64) (float64, error) {
	if err := i.validateQuery(query); err != nil {
		return 0, err
	}
	position, found := i.ids[id]
	if !found || i.nodes[position].deleted {
		return 0, ErrUnknownID
	}
	return i.distanceToNode(query, i.nodes[position])
}

func (i *Index[ID]) validateQuery(query []float64) error {
	if i == nil || i.ids == nil {
		return ErrNilIndex
	}
	if len(query) != i.config.Dim {
		return ErrDimension
	}
	for _, value := range query {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return ErrInvalidVector
		}
	}
	return nil
}

func (i *Index[ID]) distanceToNode(query []float64, node *node[ID]) (float64, error) {
	vector := node.vector
	if vector == nil {
		vector = i.nodeVector(node)
	}
	if i.defaultEuclidean {
		return euclideanFinite(query, vector)
	}
	return i.distance(query, vector)
}

func (i *Index[ID]) distanceBetweenNodes(a, b *node[ID]) (float64, error) {
	left := a.vector
	if left == nil {
		left = i.nodeVector(a)
	}
	return i.distanceToNode(left, b)
}

func euclideanFinite(a, b []float64) (float64, error) {
	var sums [4]float64
	nonzero := false
	position := 0
	for ; position+4 <= len(a); position += 4 {
		d0 := a[position] - b[position]
		d1 := a[position+1] - b[position+1]
		d2 := a[position+2] - b[position+2]
		d3 := a[position+3] - b[position+3]
		sums[0] += d0 * d0
		sums[1] += d1 * d1
		sums[2] += d2 * d2
		sums[3] += d3 * d3
		nonzero = nonzero || d0 != 0 || d1 != 0 || d2 != 0 || d3 != 0
	}
	for ; position < len(a); position++ {
		difference := a[position] - b[position]
		sums[0] += difference * difference
		nonzero = nonzero || difference != 0
	}
	squares := (sums[0] + sums[1]) + (sums[2] + sums[3])
	if math.IsInf(squares, 0) || squares == 0 && nonzero {
		return vector_search.EuclideanDistance(a, b)
	}
	return math.Sqrt(squares), nil
}

func (i *Index[ID]) encodeNode(newNode *node[ID], vector []float64) error {
	switch i.config.Storage {
	case Float64Storage:
		newNode.vector = slices.Clone(vector)
	case Float32Storage:
		newNode.float32s = make([]float32, len(vector))
		for index, value := range vector {
			newNode.float32s[index] = float32(value)
			if math.IsInf(float64(newNode.float32s[index]), 0) || math.IsNaN(float64(newNode.float32s[index])) {
				return fmt.Errorf("%w: float32 vector value %g", ErrInvalidVector, value)
			}
		}
	case Int8Storage:
		newNode.signed = make([]int8, len(vector))
		maximum := 0.0
		for _, value := range vector {
			maximum = max(maximum, math.Abs(value))
		}
		newNode.scale = maximum / 127
		if newNode.scale == 0 {
			newNode.scale = 1
		}
		for index, value := range vector {
			newNode.signed[index] = int8(math.Round(value / newNode.scale))
		}
	case Uint8Storage:
		newNode.unsigned = make([]byte, len(vector))
		for index, value := range vector {
			if value < 0 || value > 255 {
				return fmt.Errorf("%w: unsigned byte vector value %g", ErrInvalidVector, value)
			}
			newNode.unsigned[index] = byte(math.Round(value))
		}
	case ProductQuantizedStorage:
		code, err := i.config.Quantizer.Encode(vector)
		if err != nil {
			return err
		}
		newNode.pqCode = code
	}
	return nil
}

func (i *Index[ID]) nodeVector(node *node[ID]) []float64 {
	if node.vector != nil {
		return slices.Clone(node.vector)
	}
	switch i.config.Storage {
	case Float32Storage:
		vector := make([]float64, len(node.float32s))
		for index, value := range node.float32s {
			vector[index] = float64(value)
		}
		return vector
	case Int8Storage:
		vector := make([]float64, len(node.signed))
		for index, value := range node.signed {
			vector[index] = float64(value) * node.scale
		}
		return vector
	case Uint8Storage:
		vector := make([]float64, len(node.unsigned))
		for index, value := range node.unsigned {
			vector[index] = float64(value)
		}
		return vector
	default:
		vector, _ := i.config.Quantizer.Decode(node.pqCode)
		return vector
	}
}

// MemoryBytes returns the current estimated vector/graph storage in bytes.
func (i *Index[ID]) MemoryBytes() uint64 {
	if i == nil {
		return 0
	}
	return i.memoryBytes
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
	newNode := &node[ID]{id: id, level: i.randomLevel()}
	newNode.links = make([][]int, newNode.level+1)
	if err := i.encodeNode(newNode, vector); err != nil {
		return err
	}
	vectorBytes := uint64(len(newNode.vector)*8 + len(newNode.float32s)*4 + len(newNode.signed) + len(newNode.unsigned) + len(newNode.pqCode))
	estimate := uint64(256) + vectorBytes + uint64((newNode.level+1)*i.config.M*16)
	if i.config.MaxMemoryBytes != 0 && i.memoryBytes+estimate > i.config.MaxMemoryBytes {
		return ErrMemoryLimit
	}
	i.memoryBytes += estimate
	position := len(i.nodes)
	i.nodes = append(i.nodes, newNode)
	i.ids[id] = position
	i.live++
	if i.live == 1 {
		i.entry, i.maxLevel = position, newNode.level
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
					distance, err := i.distanceBetweenNodes(neighbor, i.nodes[linked])
					if err != nil {
						return err
					}
					connected = append(connected, candidate{node: linked, distance: distance, order: linked})
				}
				sortCandidates(connected)
				kept, err := i.selectNeighbors(i.nodeVector(neighbor), connected, maxLinks)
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
// mutate vectors or graph links; it may reuse internal scratch buffers.
func (i *Index[ID]) Search(query []float64, k, efSearch int) ([]Hit[ID], error) {
	return i.search(query, k, efSearch, nil)
}

// SearchFiltered returns approximate top-k hits whose IDs are accepted by
// accept. Rejected vertices remain traversable, preserving graph connectivity;
// only accepted vertices count toward efSearch and the returned result set. A nil
// accept function accepts every ID. Filtering does not make approximate results
// exact, and a sparse filter may return fewer than k hits.
func (i *Index[ID]) SearchFiltered(query []float64, k, efSearch int, accept func(ID) bool) ([]Hit[ID], error) {
	return i.search(query, k, efSearch, accept)
}

func (i *Index[ID]) search(query []float64, k, efSearch int, accept func(ID) bool) ([]Hit[ID], error) {
	if err := i.validateQuery(query); err != nil {
		return nil, err
	}
	if k <= 0 || i.live == 0 {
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
	candidates, err := i.searchLayerFiltered(query, []int{entrypoint}, efSearch, 0, accept, k)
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

// ExactSearch scans every live vector and returns the exact top-k hits. A nil
// accept function includes every ID; rejected IDs are omitted without affecting
// any graph traversal because no graph traversal is used. Equal distances use
// insertion order. The outer scan checks the query once and does not copy Float64
// vectors; the configured Distance function still runs for every accepted document.
func (i *Index[ID]) ExactSearch(query []float64, k int, accept func(ID) bool) ([]Hit[ID], error) {
	if err := i.validateQuery(query); err != nil {
		return nil, err
	}
	if k <= 0 || i.live == 0 {
		return nil, nil
	}
	nearest := make(maxCandidates, 0, k)
	for position, node := range i.nodes {
		if node.deleted || accept != nil && !accept(node.id) {
			continue
		}
		distance, err := i.distanceToNode(query, node)
		if err != nil {
			return nil, err
		}
		value := candidate{node: position, distance: distance, order: position}
		if nearest.Len() == k && (nearest[0].distance < value.distance || nearest[0].distance == value.distance && nearest[0].order < value.order) {
			continue
		}
		nearest.push(value)
		if nearest.Len() > k {
			nearest.pop()
		}
	}
	count := min(k, nearest.Len())
	candidates := nearest[:count]
	sortCandidates(candidates)
	hits := make([]Hit[ID], count)
	for position, candidate := range candidates {
		hits[position] = Hit[ID]{ID: i.nodes[candidate.node].id, Distance: candidate.distance}
	}
	return hits, nil
}

// Delete removes an ID, removes its links, and reconnects/prunes former neighbors.
// The node remains as a tombstone until a future rebuild. Unknown IDs return
// ErrUnknownID. Search and All never return deleted IDs.
func (i *Index[ID]) Delete(id ID) error {
	if i == nil || i.ids == nil {
		return ErrNilIndex
	}
	position, found := i.ids[id]
	if !found || i.nodes[position].deleted {
		return ErrUnknownID
	}
	node := i.nodes[position]
	neighbors := make([][]int, len(node.links))
	for level := range node.links {
		neighbors[level] = slices.Clone(node.links[level])
	}
	for _, current := range i.nodes {
		for level := range current.links {
			current.links[level] = slices.DeleteFunc(current.links[level], func(link int) bool { return link == position })
		}
	}
	for level, linked := range neighbors {
		maximum := i.config.M
		if level == 0 {
			maximum *= 2
		}
		for _, source := range linked {
			for _, target := range linked {
				if source == target || slices.Contains(i.nodes[source].links[level], target) {
					continue
				}
				i.nodes[source].links[level] = append(i.nodes[source].links[level], target)
			}
			if len(i.nodes[source].links[level]) > maximum {
				if err := i.pruneLinks(source, level, maximum); err != nil {
					return err
				}
			}
		}
	}
	node.deleted = true
	node.links = nil
	delete(i.ids, id)
	i.live--
	if i.entry == position {
		i.entry = -1
		i.maxLevel = -1
		for candidate, current := range i.nodes {
			if !current.deleted && current.level >= i.maxLevel {
				i.entry, i.maxLevel = candidate, current.level
			}
		}
	}
	return nil
}

func (i *Index[ID]) pruneLinks(position, level, maximum int) error {
	current := i.nodes[position]
	connected := make([]candidate, 0, len(current.links[level]))
	for _, linked := range current.links[level] {
		distance, err := i.distanceBetweenNodes(current, i.nodes[linked])
		if err != nil {
			return err
		}
		connected = append(connected, candidate{node: linked, distance: distance, order: linked})
	}
	sortCandidates(connected)
	kept, err := i.selectNeighbors(i.nodeVector(current), connected, maximum)
	if err != nil {
		return err
	}
	current.links[level] = current.links[level][:0]
	for _, candidate := range kept {
		current.links[level] = append(current.links[level], candidate.node)
	}
	return nil
}

// All returns live IDs in insertion order.
func (i *Index[ID]) All() iter.Seq[ID] {
	return func(yield func(ID) bool) {
		if i == nil {
			return
		}
		for _, node := range i.nodes {
			if !node.deleted && !yield(node.id) {
				return
			}
		}
	}
}

func (i *Index[ID]) randomLevel() int {
	value := 1 - i.rng.Float64()
	level := int(math.Floor(-math.Log(value) * i.levelMul))
	return min(level, 64)
}

func (i *Index[ID]) greedy(query []float64, entrypoint, level int) (int, error) {
	current := entrypoint
	best, err := i.distanceToNode(query, i.nodes[current])
	if err != nil {
		return 0, err
	}
	for {
		changed := false
		for _, neighbor := range i.nodes[current].links[level] {
			if i.nodes[neighbor].deleted {
				continue
			}
			distance, err := i.distanceToNode(query, i.nodes[neighbor])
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
func (q minCandidates) Swap(a, b int) { q[a], q[b] = q[b], q[a] }
func (q *minCandidates) push(value candidate) {
	*q = append(*q, value)
	position := len(*q) - 1
	for position > 0 {
		parent := (position - 1) / 2
		if !q.Less(position, parent) {
			break
		}
		q.Swap(position, parent)
		position = parent
	}
}

func (q *minCandidates) pop() candidate {
	values := *q
	result := values[0]
	last := len(values) - 1
	values[0] = values[last]
	*q = values[:last]
	position := 0
	for {
		left := position*2 + 1
		if left >= last {
			break
		}
		best := left
		if right := left + 1; right < last && q.Less(right, left) {
			best = right
		}
		if !q.Less(best, position) {
			break
		}
		q.Swap(position, best)
		position = best
	}
	return result
}

type maxCandidates []candidate

func (q maxCandidates) Len() int { return len(q) }
func (q maxCandidates) Less(a, b int) bool {
	return q[a].distance > q[b].distance || q[a].distance == q[b].distance && q[a].order > q[b].order
}
func (q maxCandidates) Swap(a, b int) { q[a], q[b] = q[b], q[a] }
func (q *maxCandidates) push(value candidate) {
	*q = append(*q, value)
	position := len(*q) - 1
	for position > 0 {
		parent := (position - 1) / 2
		if !q.Less(position, parent) {
			break
		}
		q.Swap(position, parent)
		position = parent
	}
}

func (q *maxCandidates) pop() candidate {
	values := *q
	result := values[0]
	last := len(values) - 1
	values[0] = values[last]
	*q = values[:last]
	position := 0
	for {
		left := position*2 + 1
		if left >= last {
			break
		}
		best := left
		if right := left + 1; right < last && q.Less(right, left) {
			best = right
		}
		if !q.Less(best, position) {
			break
		}
		q.Swap(position, best)
		position = best
	}
	return result
}

func (i *Index[ID]) searchLayer(query []float64, entrypoints []int, ef, level int) ([]candidate, error) {
	return i.searchLayerFiltered(query, entrypoints, ef, level, nil, 0)
}

type visitedBuffer struct {
	marks      []uint32
	generation uint32
}

func (i *Index[ID]) acquireVisited() (*visitedBuffer, uint32) {
	buffer, _ := i.visitedPool.Get().(*visitedBuffer)
	if buffer == nil {
		buffer = &visitedBuffer{}
	}
	if cap(buffer.marks) < len(i.nodes) {
		buffer.marks = make([]uint32, len(i.nodes))
	} else {
		buffer.marks = buffer.marks[:len(i.nodes)]
	}
	if buffer.generation == ^uint32(0) {
		clear(buffer.marks)
		buffer.generation = 0
	}
	buffer.generation++
	return buffer, buffer.generation
}

func (i *Index[ID]) releaseVisited(buffer *visitedBuffer) {
	i.visitedPool.Put(buffer)
}

func (i *Index[ID]) searchLayerFiltered(query []float64, entrypoints []int, ef, level int, accept func(ID) bool, resultLimit int) ([]candidate, error) {
	visited, stamp := i.acquireVisited()
	defer i.releaseVisited(visited)
	candidates := make(minCandidates, 0, ef)
	nearest := make(maxCandidates, 0, ef)
	for _, entrypoint := range entrypoints {
		if visited.marks[entrypoint] == stamp {
			continue
		}
		visited.marks[entrypoint] = stamp
		distance, err := i.distanceToNode(query, i.nodes[entrypoint])
		if err != nil {
			return nil, err
		}
		value := candidate{node: entrypoint, distance: distance, order: entrypoint}
		candidates.push(value)
		if accept == nil || accept(i.nodes[entrypoint].id) {
			nearest.push(value)
		}
	}
	for candidates.Len() != 0 {
		closest := candidates.pop()
		if nearest.Len() >= ef && closest.distance > nearest[0].distance {
			break
		}
		for _, neighbor := range i.nodes[closest.node].links[level] {
			if i.nodes[neighbor].deleted {
				continue
			}
			if visited.marks[neighbor] == stamp {
				continue
			}
			visited.marks[neighbor] = stamp
			distance, err := i.distanceToNode(query, i.nodes[neighbor])
			if err != nil {
				return nil, err
			}
			value := candidate{node: neighbor, distance: distance, order: neighbor}
			if nearest.Len() < ef || value.distance < nearest[0].distance || value.distance == nearest[0].distance && value.order < nearest[0].order {
				candidates.push(value)
				if accept == nil || accept(i.nodes[neighbor].id) {
					nearest.push(value)
					if nearest.Len() > ef {
						nearest.pop()
					}
				}
			}
		}
	}
	result := []candidate(nearest)
	if resultLimit > 0 && len(result) > resultLimit {
		selected := make(maxCandidates, 0, resultLimit)
		for _, value := range result {
			if selected.Len() == resultLimit && (selected[0].distance < value.distance || selected[0].distance == value.distance && selected[0].order < value.order) {
				continue
			}
			selected.push(value)
			if selected.Len() > resultLimit {
				selected.pop()
			}
		}
		result = selected
	}
	sortCandidates(result)
	return result, nil
}

func (i *Index[ID]) selectNeighbors(query []float64, candidates []candidate, maximum int) ([]candidate, error) {
	selected := make([]candidate, 0, min(maximum, len(candidates)))
	for _, candidate := range candidates {
		accept := true
		for _, existing := range selected {
			distance, err := i.distanceBetweenNodes(i.nodes[candidate.node], i.nodes[existing.node])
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
	slices.SortStableFunc(candidates, func(a, b candidate) int {
		if a.distance < b.distance {
			return -1
		}
		if a.distance > b.distance {
			return 1
		}
		return a.order - b.order
	})
}

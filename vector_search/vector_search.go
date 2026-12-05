/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package vector_search provides exact brute-force k-nearest-neighbor search
// and reusable distance functions. It is appropriate for small collections and
// as an exact oracle for approximate indexes such as hnsw.
package vector_search

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

var (
	ErrDimension   = errors.New("vector_search: vector dimension mismatch")
	ErrInvalid     = errors.New("vector_search: vectors and distances must contain finite numbers")
	ErrZeroVector  = errors.New("vector_search: cosine distance is undefined for a zero vector")
	ErrNilDistance = errors.New("vector_search: nil distance function")
)

// Distance computes a nonnegative finite distance between equal-dimensional
// vectors. Implementations must not retain or modify either vector.
type Distance func(a, b []float64) (float64, error)

// Document associates an ID with a vector. Search reads but does not retain it.
type Document[ID comparable] struct {
	ID     ID
	Vector []float64
}

// Hit is one exact nearest neighbor.
type Hit[ID comparable] struct {
	ID       ID
	Distance float64
}

// Search returns at most k hits ordered by increasing distance. Equal distances
// retain input document order. Every document must match query's dimension.
// k<=0 returns nil without inspecting vectors.
func Search[ID comparable](documents []Document[ID], query []float64, k int, distance Distance) ([]Hit[ID], error) {
	if k <= 0 {
		return nil, nil
	}
	if distance == nil {
		return nil, ErrNilDistance
	}
	if err := validateVector(query); err != nil {
		return nil, err
	}
	hits := make([]Hit[ID], 0, len(documents))
	for index, document := range documents {
		if len(document.Vector) != len(query) {
			return nil, fmt.Errorf("%w: document %d has %d dimensions, query has %d", ErrDimension, index, len(document.Vector), len(query))
		}
		if err := validateVector(document.Vector); err != nil {
			return nil, fmt.Errorf("document %d: %w", index, err)
		}
		value, err := distance(query, document.Vector)
		if err != nil {
			return nil, fmt.Errorf("document %d: %w", index, err)
		}
		if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return nil, fmt.Errorf("document %d distance %g: %w", index, value, ErrInvalid)
		}
		hits = append(hits, Hit[ID]{ID: document.ID, Distance: value})
	}
	sort.SliceStable(hits, func(a, b int) bool { return hits[a].Distance < hits[b].Distance })
	return hits[:min(k, len(hits))], nil
}

// EuclideanDistance computes L2 distance with hypot accumulation to avoid
// unnecessary intermediate squaring overflow.
func EuclideanDistance(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, ErrDimension
	}
	distance := 0.0
	for index := range a {
		if math.IsNaN(a[index]) || math.IsNaN(b[index]) || math.IsInf(a[index], 0) || math.IsInf(b[index], 0) {
			return 0, ErrInvalid
		}
		distance = math.Hypot(distance, a[index]-b[index])
	}
	if math.IsInf(distance, 0) || math.IsNaN(distance) {
		return 0, ErrInvalid
	}
	return distance, nil
}

// DotProductDistance computes a nonnegative, monotonically decreasing distance
// from dot product: 1/(1+dot) for nonnegative dot and 1-dot for negative dot.
// Zero vectors are valid and have distance 1 from every zero or nonzero vector.
func DotProductDistance(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, ErrDimension
	}
	dot := 0.0
	for index := range a {
		if math.IsNaN(a[index]) || math.IsNaN(b[index]) || math.IsInf(a[index], 0) || math.IsInf(b[index], 0) {
			return 0, ErrInvalid
		}
		dot += a[index] * b[index]
	}
	if math.IsNaN(dot) || math.IsInf(dot, 0) {
		return 0, ErrInvalid
	}
	if dot < 0 {
		distance := 1 - dot
		if math.IsInf(distance, 0) {
			return 0, ErrInvalid
		}
		return distance, nil
	}
	return 1 / (1 + dot), nil
}

// CosineDistance computes 1-cosine similarity. Identical nonzero directions
// have distance zero; orthogonal vectors have distance one. Zero vectors return
// ErrZeroVector.
func CosineDistance(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, ErrDimension
	}
	dot, normA, normB := 0.0, 0.0, 0.0
	for index := range a {
		if math.IsNaN(a[index]) || math.IsNaN(b[index]) || math.IsInf(a[index], 0) || math.IsInf(b[index], 0) {
			return 0, ErrInvalid
		}
		dot += a[index] * b[index]
		normA = math.Hypot(normA, a[index])
		normB = math.Hypot(normB, b[index])
	}
	if normA == 0 || normB == 0 {
		return 0, ErrZeroVector
	}
	if math.IsNaN(dot) || math.IsInf(dot, 0) || math.IsInf(normA, 0) || math.IsInf(normB, 0) {
		return 0, ErrInvalid
	}
	distance := 1 - dot/(normA*normB)
	if math.IsNaN(distance) || math.IsInf(distance, 0) {
		return 0, ErrInvalid
	}
	return max(0, min(2, distance)), nil
}

func validateVector(vector []float64) error {
	for _, value := range vector {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return ErrInvalid
		}
	}
	return nil
}

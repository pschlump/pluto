/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package count_min implements a general Count-Min sketch for unsigned event
// counts. It uses stable Murmur3-128 double hashing, supports atomic additions
// and merges, never underestimates a count in the absence of hash-function
// misuse, and uses O(width*depth) memory. Unlike tiny_lfu.FrequencySketch, it
// has neither a four-bit cap nor cache-admission aging.
//
// With width=ceil(e/epsilon) and depth=ceil(log(1/delta)), the standard
// probabilistic guarantee is that an estimate exceeds its true count by at most
// epsilon*total with probability at least 1-delta under the hash assumptions.
// No internal synchronization is provided.
package count_min

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"

	"github.com/pschlump/pluto/hashing"
)

var (
	ErrInvalidShape = errors.New("count_min: invalid epsilon/delta or zero-value sketch")
	ErrIncompatible = errors.New("count_min: incompatible sketches")
	ErrOverflow     = errors.New("count_min: counter overflow")
)

// Sketch is a mutable Count-Min sketch. Its zero value is readable but writes
// and merges return ErrInvalidShape. Funnels used by merged sketches must have
// identical semantics; Go cannot compare function behavior.
type Sketch[T any] struct {
	funnel hashing.Funnel[T]
	cells  []uint64
	width  int
	depth  int
	total  uint64
}

// New creates a sketch for the requested error bounds. epsilon and delta must
// be finite and strictly between zero and one. Oversized shapes return an error.
func New[T any](epsilon, delta float64, funnel hashing.Funnel[T]) (*Sketch[T], error) {
	if !(epsilon > 0 && epsilon < 1) || math.IsNaN(epsilon) || math.IsInf(epsilon, 0) ||
		!(delta > 0 && delta < 1) || math.IsNaN(delta) || math.IsInf(delta, 0) || funnel == nil {
		return nil, ErrInvalidShape
	}
	widthFloat := math.Ceil(math.E / epsilon)
	depthFloat := math.Ceil(math.Log(1 / delta))
	maxInt := int(^uint(0) >> 1)
	if widthFloat < 1 || depthFloat < 1 || widthFloat > float64(maxInt) || depthFloat > float64(maxInt) {
		return nil, ErrInvalidShape
	}
	width, depth := int(widthFloat), int(depthFloat)
	if width > maxInt/depth {
		return nil, ErrInvalidShape
	}
	return &Sketch[T]{funnel: funnel, width: width, depth: depth, cells: make([]uint64, width*depth)}, nil
}

// Width returns the number of columns.
func (s *Sketch[T]) Width() int {
	if s == nil {
		return 0
	}
	return s.width
}

// Depth returns the number of hash rows.
func (s *Sketch[T]) Depth() int {
	if s == nil {
		return 0
	}
	return s.depth
}

// Count returns the exact sum of all added counts, not a distinct-key estimate.
func (s *Sketch[T]) Count() uint64 {
	if s == nil {
		return 0
	}
	return s.total
}

// Add records count occurrences. Overflow returns ErrOverflow without changing
// any counter or the total. A zero count is a no-op after shape validation.
func (s *Sketch[T]) Add(value T, count uint64) error {
	if s == nil || len(s.cells) == 0 {
		return ErrInvalidShape
	}
	if count == 0 {
		return nil
	}
	if count > math.MaxUint64-s.total {
		return ErrOverflow
	}
	increments := make(map[int]uint64, s.depth)
	for _, position := range s.positions(value) {
		increments[position] += count
		if increments[position] < count || increments[position] > math.MaxUint64-s.cells[position] {
			return ErrOverflow
		}
	}
	for position, increment := range increments {
		s.cells[position] += increment
	}
	s.total += count
	return nil
}

// Increment records one occurrence.
func (s *Sketch[T]) Increment(value T) error { return s.Add(value, 1) }

// Estimate returns the minimum row counter, an upper-biased frequency estimate.
// A zero-value sketch returns zero.
func (s *Sketch[T]) Estimate(value T) uint64 {
	if s == nil || len(s.cells) == 0 {
		return 0
	}
	positions := s.positions(value)
	estimate := s.cells[positions[0]]
	for _, position := range positions[1:] {
		estimate = min(estimate, s.cells[position])
	}
	return estimate
}

// Compatible reports identical dimensions and stable hash strategy. Funnel
// semantic compatibility remains the caller's responsibility.
func (s *Sketch[T]) Compatible(other *Sketch[T]) bool {
	return s.Width() == other.Width() && s.Depth() == other.Depth() && s.Width() != 0
}

// Merge adds all counters from other. Incompatible shapes and overflow return
// an error before mutation.
func (s *Sketch[T]) Merge(other *Sketch[T]) error {
	if s == nil || other == nil || len(s.cells) == 0 || len(other.cells) == 0 {
		return ErrInvalidShape
	}
	if !s.Compatible(other) {
		return ErrIncompatible
	}
	if other.total > math.MaxUint64-s.total {
		return ErrOverflow
	}
	for index, count := range other.cells {
		if count > math.MaxUint64-s.cells[index] {
			return ErrOverflow
		}
	}
	for index, count := range other.cells {
		s.cells[index] += count
	}
	s.total += other.total
	return nil
}

// Clear resets all counters while retaining the allocated shape.
func (s *Sketch[T]) Clear() {
	if s != nil {
		clear(s.cells)
		s.total = 0
	}
}

func (s *Sketch[T]) positions(value T) []int {
	code := hashing.HashObject(value, s.funnel, hashing.Murmur3_128())
	bytes := code.Bytes()
	first := binary.LittleEndian.Uint64(bytes)
	second := binary.LittleEndian.Uint64(bytes[8:]) | 1
	positions := make([]int, s.depth)
	for row := range positions {
		positions[row] = row*s.width + int((first+uint64(row)*second)%uint64(s.width))
	}
	return positions
}

// String reports shape and total without exposing internal counters.
func (s *Sketch[T]) String() string {
	return fmt.Sprintf("Count-Min(width=%d depth=%d total=%d)", s.Width(), s.Depth(), s.Count())
}

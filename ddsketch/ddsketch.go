/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package ddsketch implements sparse, mergeable DDSketch relative-error
// quantiles. Positive and negative values use logarithmically sized buckets;
// exact zero has a separate counter. Quantile uses nearest-rank semantics over
// bucket representatives. Buckets provide at most the configured relative
// accuracy for nonzero represented values; accuracy immediately around zero is
// governed by whether a nonzero bucket or the exact zero bucket holds the rank.
//
// A Sketch is mutable and has no internal synchronization or _ts twin.
package ddsketch

import (
	"errors"
	"math"
	"slices"
)

var (
	ErrInvalidAccuracy = errors.New("ddsketch: relative accuracy must be finite and between zero and one")
	ErrInvalidValue    = errors.New("ddsketch: values must be finite, non-NaN numbers")
	ErrInvalidQuantile = errors.New("ddsketch: quantile must be in [0,1]")
	ErrEmpty           = errors.New("ddsketch: empty sketch")
	ErrIncompatible    = errors.New("ddsketch: incompatible mappings")
	ErrOverflow        = errors.New("ddsketch: bucket or total counter overflow")
)

// Sketch is a sparse DDSketch. Its zero value is readable but cannot be written.
type Sketch struct {
	alpha    float64
	gamma    float64
	logGamma float64
	positive map[int]uint64
	negative map[int]uint64
	zero     uint64
	total    uint64
}

// New returns a sketch with relative accuracy alpha, where 0<alpha<1.
func New(alpha float64) (*Sketch, error) {
	if !(alpha > 0 && alpha < 1) || math.IsNaN(alpha) || math.IsInf(alpha, 0) {
		return nil, ErrInvalidAccuracy
	}
	gamma := (1 + alpha) / (1 - alpha)
	logGamma := math.Log1p(2 * alpha / (1 - alpha))
	if !(logGamma > 0) || math.IsInf(logGamma, 0) || math.IsInf(gamma, 0) {
		return nil, ErrInvalidAccuracy
	}
	return &Sketch{alpha: alpha, gamma: gamma, logGamma: logGamma, positive: make(map[int]uint64), negative: make(map[int]uint64)}, nil
}

// Add inserts one finite value. NaN and infinities return ErrInvalidValue.
func (s *Sketch) Add(value float64) error {
	if s == nil || s.positive == nil {
		return ErrInvalidAccuracy
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return ErrInvalidValue
	}
	if s.total == math.MaxUint64 {
		return ErrOverflow
	}
	if value == 0 {
		s.zero++
		s.total++
		return nil
	}
	store := s.positive
	if value < 0 {
		store = s.negative
		value = -value
	}
	indexFloat := math.Ceil(math.Log(value) / s.logGamma)
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if math.IsInf(indexFloat, 0) || math.IsNaN(indexFloat) || indexFloat > float64(maxInt) || indexFloat < float64(minInt) {
		return ErrOverflow
	}
	index := int(indexFloat)
	if store[index] == math.MaxUint64 {
		return ErrOverflow
	}
	store[index]++
	s.total++
	return nil
}

// Count returns the exact number of inserted values.
func (s *Sketch) Count() uint64 {
	if s == nil {
		return 0
	}
	return s.total
}

// BucketCount returns the number of nonempty positive and negative buckets.
// The zero counter is not a logarithmic bucket and is not included.
func (s *Sketch) BucketCount() int {
	if s == nil {
		return 0
	}
	return len(s.positive) + len(s.negative)
}

// RelativeAccuracy returns the configured alpha, or zero for a nil sketch.
func (s *Sketch) RelativeAccuracy() float64 {
	if s == nil {
		return 0
	}
	return s.alpha
}

// Merge adds another sketch with the identical mapping. Validation and overflow
// checks complete before mutation.
func (s *Sketch) Merge(other *Sketch) error {
	if s == nil || other == nil || s.positive == nil || other.positive == nil {
		return ErrInvalidAccuracy
	}
	if math.Float64bits(s.alpha) != math.Float64bits(other.alpha) {
		return ErrIncompatible
	}
	if other.total > math.MaxUint64-s.total || other.zero > math.MaxUint64-s.zero {
		return ErrOverflow
	}
	for _, stores := range [][2]map[int]uint64{{s.positive, other.positive}, {s.negative, other.negative}} {
		for index, count := range stores[1] {
			if count > math.MaxUint64-stores[0][index] {
				return ErrOverflow
			}
		}
	}
	for index, count := range other.positive {
		s.positive[index] += count
	}
	for index, count := range other.negative {
		s.negative[index] += count
	}
	s.zero += other.zero
	s.total += other.total
	return nil
}

// Quantile returns the nearest-rank bucket representative at q in [0,1].
func (s *Sketch) Quantile(q float64) (float64, error) {
	if math.IsNaN(q) || math.IsInf(q, 0) || q < 0 || q > 1 {
		return 0, ErrInvalidQuantile
	}
	if s == nil || s.total == 0 {
		return 0, ErrEmpty
	}
	rank := uint64(math.Floor(q * float64(s.total-1)))
	cumulative := uint64(0)
	negative := make([]int, 0, len(s.negative))
	for index := range s.negative {
		negative = append(negative, index)
	}
	slices.Sort(negative)
	for left, right := 0, len(negative)-1; left < right; left, right = left+1, right-1 {
		negative[left], negative[right] = negative[right], negative[left]
	}
	for _, index := range negative {
		cumulative += s.negative[index]
		if rank < cumulative {
			return -s.representative(index), nil
		}
	}
	if rank < cumulative+s.zero {
		return 0, nil
	}
	cumulative += s.zero
	positive := make([]int, 0, len(s.positive))
	for index := range s.positive {
		positive = append(positive, index)
	}
	slices.Sort(positive)
	for _, index := range positive {
		cumulative += s.positive[index]
		if rank < cumulative {
			return s.representative(index), nil
		}
	}
	return 0, ErrEmpty
}

// Min returns the smallest represented value.
func (s *Sketch) Min() (float64, error) { return s.Quantile(0) }

// Max returns the largest represented value.
func (s *Sketch) Max() (float64, error) { return s.Quantile(1) }

func (s *Sketch) representative(index int) float64 {
	value := math.Exp(float64(index)*s.logGamma) * (2 / (s.gamma + 1))
	if math.IsInf(value, 1) {
		return math.MaxFloat64
	}
	return value
}

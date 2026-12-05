/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package minhash implements deterministic MinHash signatures and banded
// locality-sensitive hashing (LSH) candidate generation. A Builder ingests set
// elements or caller-defined shingles; Freeze returns an immutable Signature.
// Signature.Jaccard estimates set similarity from equal signature positions.
//
// Empty signatures are defined explicitly: two compatible empty signatures have
// similarity one; empty versus nonempty has similarity zero. LSH candidates can
// include dissimilar sets and omit similar sets, so callers must verify exact
// Jaccard or other application criteria. No semantic similarity is implied.
package minhash

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"

	"github.com/pschlump/pluto/hashing"
)

var (
	ErrInvalidSize  = errors.New("minhash: signature size must be positive")
	ErrIncompatible = errors.New("minhash: incompatible signatures")
)

// Builder accumulates a fixed-size MinHash signature. Its zero value is not
// valid; use New.
type Builder struct {
	values []uint64
	seed   uint64
	empty  bool
}

// New creates a signature builder with deterministic coefficients from seed.
func New(size int, seed uint64) (*Builder, error) {
	if size <= 0 {
		return nil, ErrInvalidSize
	}
	values := make([]uint64, size)
	for index := range values {
		values[index] = math.MaxUint64
	}
	return &Builder{values: values, seed: seed, empty: true}, nil
}

// AddString hashes one set element or shingle.
func (b *Builder) AddString(value string) {
	if b == nil || len(b.values) == 0 {
		panic("minhash: AddString on zero-value Builder; use New")
	}
	b.addHash(hashing.Murmur3_128(uint32(b.seed)).HashString(value))
}

// Add hashes an arbitrary byte element or shingle without retaining it.
func (b *Builder) Add(value []byte) {
	if b == nil || len(b.values) == 0 {
		panic("minhash: Add on zero-value Builder; use New")
	}
	b.addHash(hashing.Murmur3_128(uint32(b.seed)).HashBytes(value))
}

func (b *Builder) addHash(code hashing.HashCode) {
	bytes := code.Bytes()
	first := binary.LittleEndian.Uint64(bytes)
	second := binary.LittleEndian.Uint64(bytes[8:])
	state := b.seed ^ 0x9e3779b97f4a7c15
	for index := range b.values {
		a := splitmix64(&state) | 1
		coefficient := splitmix64(&state)
		candidate := first + a*second + coefficient
		if candidate < b.values[index] {
			b.values[index] = candidate
		}
	}
	b.empty = false
}

// Freeze returns an independent immutable signature. A nil/zero builder returns
// nil.
func (b *Builder) Freeze() *Signature {
	if b == nil || len(b.values) == 0 {
		return nil
	}
	return &Signature{values: slices.Clone(b.values), seed: b.seed, empty: b.empty}
}

// Signature is an immutable MinHash sketch. Its zero value and nil pointer are
// incompatible with real signatures.
type Signature struct {
	values []uint64
	seed   uint64
	empty  bool
}

// Len returns the number of minima.
func (s *Signature) Len() int {
	if s == nil {
		return 0
	}
	return len(s.values)
}

// Seed returns the deterministic signature seed.
func (s *Signature) Seed() uint64 {
	if s == nil {
		return 0
	}
	return s.seed
}

// IsEmpty reports whether no elements were ingested.
func (s *Signature) IsEmpty() bool { return s == nil || s.empty }

// Values returns a caller-owned copy of the minima.
func (s *Signature) Values() []uint64 {
	if s == nil {
		return nil
	}
	return slices.Clone(s.values)
}

// Compatible reports identical size and seed.
func (s *Signature) Compatible(other *Signature) bool {
	return s.Len() != 0 && s.Len() == other.Len() && s.Seed() == other.Seed()
}

// Jaccard estimates |A intersect B|/|A union B| by equal-position fraction.
// The result is an estimate with sampling error, not exact set similarity.
func (s *Signature) Jaccard(other *Signature) (float64, error) {
	if !s.Compatible(other) {
		return 0, ErrIncompatible
	}
	if s.empty || other.empty {
		if s.empty && other.empty {
			return 1, nil
		}
		return 0, nil
	}
	equal := 0
	for index := range s.values {
		if s.values[index] == other.values[index] {
			equal++
		}
	}
	return float64(equal) / float64(len(s.values)), nil
}

func splitmix64(state *uint64) uint64 {
	*state += 0x9e3779b97f4a7c15
	value := *state
	value = (value ^ (value >> 30)) * 0xbf58476d1ce4e5b9
	value = (value ^ (value >> 27)) * 0x94d049bb133111eb
	return value ^ (value >> 31)
}

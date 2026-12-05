/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package cuckoo_filter implements a generic partial-key cuckoo filter with
// approximate membership and deletion. Four-fingerprint buckets, power-of-two
// bucket counts, and bounded relocation provide compact storage without
// retaining original keys.
//
// Insert false means fullness or the duplicate limit, not that the key was
// absent. Relocations roll back on failure, so an unsuccessful insert does not
// evict an existing fingerprint. Delete true means one matching fingerprint was
// removed, not proof that the original key was present. Callers must delete only
// keys they successfully inserted; deleting an absent colliding key can create
// a false negative. At most 2*BucketCapacity duplicates of one key are accepted.
//
// Filters have no iteration, merge, persistence, or internal synchronization.
// cuckoo_filter_ts supplies the mutex-guarded twin.
package cuckoo_filter

import (
	"encoding/binary"
	"errors"
	"math"

	"github.com/pschlump/pluto/hashing"
)

const (
	bucketCapacity = 4
	maxKicks       = 500
)

var ErrInvalidShape = errors.New("cuckoo_filter: invalid expected insertions, FPP, funnel, or zero value")

type bucket [bucketCapacity]uint32

// Filter is a mutable approximate set. Its zero value reads as empty and
// rejects writes by returning false.
type Filter[T any] struct {
	funnel  hashing.Funnel[T]
	buckets []bucket
	bits    uint8
	mask    uint32
	count   uint64
}

// New creates a filter sized for expectedInsertions at approximately fpp under
// normal hash distribution. Both numeric arguments must be positive, fpp<1,
// and funnel non-nil. Impossible or address-space-overflowing shapes error.
func New[T any](expectedInsertions int, fpp float64, funnel hashing.Funnel[T]) (*Filter[T], error) {
	if expectedInsertions <= 0 || !(fpp > 0 && fpp < 1) || math.IsNaN(fpp) || math.IsInf(fpp, 0) || funnel == nil {
		return nil, ErrInvalidShape
	}
	bitsFloat := math.Ceil(math.Log2(2 * bucketCapacity / fpp))
	if bitsFloat < 1 || bitsFloat > 32 || math.IsNaN(bitsFloat) {
		return nil, ErrInvalidShape
	}
	needed := float64(expectedInsertions) / (bucketCapacity * .95)
	buckets := uint64(2)
	for float64(buckets) < needed {
		if buckets > uint64(^uint(0)>>1)/2 {
			return nil, ErrInvalidShape
		}
		buckets *= 2
	}
	if buckets > uint64(^uint(0)>>1)/bucketCapacity {
		return nil, ErrInvalidShape
	}
	return &Filter[T]{funnel: funnel, buckets: make([]bucket, int(buckets)), bits: uint8(bitsFloat), mask: uint32(buckets - 1)}, nil
}

// Insert adds one fingerprint and reports success. False exposes fullness or
// the per-key duplicate bound. No existing fingerprint is lost on false.
func (f *Filter[T]) Insert(value T) bool {
	if f == nil || len(f.buckets) == 0 {
		return false
	}
	first, second, fingerprint := f.locations(value)
	duplicates := 0
	for _, index := range []uint32{first, second} {
		for _, existing := range f.buckets[index] {
			if existing == fingerprint {
				duplicates++
			}
		}
	}
	if duplicates >= 2*bucketCapacity {
		return false
	}
	if f.insertEmpty(first, fingerprint) || f.insertEmpty(second, fingerprint) {
		f.count++
		return true
	}

	type swap struct {
		bucket uint32
		slot   int
	}
	history := make([]swap, 0, maxKicks)
	currentBucket := first
	if second&1 != 0 {
		currentBucket = second
	}
	currentFingerprint := fingerprint
	for kick := 0; kick < maxKicks; kick++ {
		slot := (kick + int(second)) & (bucketCapacity - 1)
		f.buckets[currentBucket][slot], currentFingerprint = currentFingerprint, f.buckets[currentBucket][slot]
		history = append(history, swap{bucket: currentBucket, slot: slot})
		currentBucket = f.alternate(currentBucket, currentFingerprint)
		if f.insertEmpty(currentBucket, currentFingerprint) {
			f.count++
			return true
		}
	}
	for index := len(history) - 1; index >= 0; index-- {
		entry := history[index]
		f.buckets[entry.bucket][entry.slot], currentFingerprint = currentFingerprint, f.buckets[entry.bucket][entry.slot]
	}
	return false
}

// Contains reports possible membership. Successfully inserted keys have no
// false negatives under legal deletion; absent keys can produce false positives.
func (f *Filter[T]) Contains(value T) bool {
	if f == nil || len(f.buckets) == 0 {
		return false
	}
	first, second, fingerprint := f.locations(value)
	return f.containsAt(first, fingerprint) || f.containsAt(second, fingerprint)
}

// Delete removes one matching fingerprint and reports whether one was removed.
// It does not prove original-key membership; see the legal-use package contract.
func (f *Filter[T]) Delete(value T) bool {
	if f == nil || len(f.buckets) == 0 {
		return false
	}
	first, second, fingerprint := f.locations(value)
	for _, index := range []uint32{first, second} {
		for slot, existing := range f.buckets[index] {
			if existing == fingerprint {
				f.buckets[index][slot] = 0
				f.count--
				return true
			}
		}
	}
	return false
}

// Count returns the current number of stored fingerprints, including duplicates.
func (f *Filter[T]) Count() uint64 {
	if f == nil {
		return 0
	}
	return f.count
}

// BucketCount returns the number of power-of-two buckets.
func (f *Filter[T]) BucketCount() int {
	if f == nil {
		return 0
	}
	return len(f.buckets)
}

// BucketCapacity returns the number of fingerprint slots per bucket (four).
func (f *Filter[T]) BucketCapacity() int { return bucketCapacity }

// FingerprintBits returns the configured fingerprint width.
func (f *Filter[T]) FingerprintBits() int {
	if f == nil {
		return 0
	}
	return int(f.bits)
}

// Capacity returns the total slot count, not a guaranteed maximum insertion
// count under adversarial hashes.
func (f *Filter[T]) Capacity() int { return f.BucketCount() * bucketCapacity }

// Clear removes all fingerprints while retaining shape.
func (f *Filter[T]) Clear() {
	if f != nil {
		clear(f.buckets)
		f.count = 0
	}
}

func (f *Filter[T]) locations(value T) (uint32, uint32, uint32) {
	code := hashing.HashObject(value, f.funnel, hashing.Murmur3_128())
	bytes := code.Bytes()
	firstHash := binary.LittleEndian.Uint64(bytes)
	fingerprint := uint32(firstHash)
	if f.bits < 32 {
		fingerprint &= uint32(1)<<f.bits - 1
	}
	if fingerprint == 0 {
		fingerprint = 1
	}
	first := uint32(firstHash>>32) & f.mask
	second := f.alternate(first, fingerprint)
	return first, second, fingerprint
}

func (f *Filter[T]) alternate(index uint32, fingerprint uint32) uint32 {
	mixed := fingerprint * 0x9e3779b1
	mixed ^= mixed >> 16
	return (index ^ mixed) & f.mask
}

func (f *Filter[T]) insertEmpty(index uint32, fingerprint uint32) bool {
	for slot, existing := range f.buckets[index] {
		if existing == 0 {
			f.buckets[index][slot] = fingerprint
			return true
		}
	}
	return false
}

func (f *Filter[T]) containsAt(index uint32, fingerprint uint32) bool {
	for _, existing := range f.buckets[index] {
		if existing == fingerprint {
			return true
		}
	}
	return false
}

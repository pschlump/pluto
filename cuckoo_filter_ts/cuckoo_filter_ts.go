/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package cuckoo_filter_ts is the RWMutex-guarded twin of cuckoo_filter. Its
// legal-use, approximate-membership, duplicate, deletion, and failure semantics
// are identical to the plain filter.
package cuckoo_filter_ts

import (
	"sync"

	"github.com/pschlump/pluto/cuckoo_filter"
	"github.com/pschlump/pluto/hashing"
)

// Filter is a thread-safe mutable cuckoo filter. Its zero value reads empty and
// rejects writes with false.
type Filter[T any] struct {
	lock  sync.RWMutex
	plain *cuckoo_filter.Filter[T]
}

// New constructs a thread-safe filter.
func New[T any](expectedInsertions int, fpp float64, funnel hashing.Funnel[T]) (*Filter[T], error) {
	plain, err := cuckoo_filter.New(expectedInsertions, fpp, funnel)
	if err != nil {
		return nil, err
	}
	return &Filter[T]{plain: plain}, nil
}

// Insert adds one fingerprint under a write lock.
func (f *Filter[T]) Insert(value T) bool {
	if f == nil || f.plain == nil {
		return false
	}
	f.lock.Lock()
	defer f.lock.Unlock()
	return f.plain.Insert(value)
}

// Contains reports possible membership under a read lock.
func (f *Filter[T]) Contains(value T) bool {
	if f == nil || f.plain == nil {
		return false
	}
	f.lock.RLock()
	defer f.lock.RUnlock()
	return f.plain.Contains(value)
}

// Delete removes one matching fingerprint under a write lock.
func (f *Filter[T]) Delete(value T) bool {
	if f == nil || f.plain == nil {
		return false
	}
	f.lock.Lock()
	defer f.lock.Unlock()
	return f.plain.Delete(value)
}

// Count returns the fingerprint count.
func (f *Filter[T]) Count() uint64 {
	if f == nil || f.plain == nil {
		return 0
	}
	f.lock.RLock()
	defer f.lock.RUnlock()
	return f.plain.Count()
}

// BucketCount returns the number of buckets.
func (f *Filter[T]) BucketCount() int {
	if f == nil || f.plain == nil {
		return 0
	}
	f.lock.RLock()
	defer f.lock.RUnlock()
	return f.plain.BucketCount()
}

// BucketCapacity returns four slots per bucket.
func (f *Filter[T]) BucketCapacity() int { return 4 }

// FingerprintBits returns the configured width.
func (f *Filter[T]) FingerprintBits() int {
	if f == nil || f.plain == nil {
		return 0
	}
	f.lock.RLock()
	defer f.lock.RUnlock()
	return f.plain.FingerprintBits()
}

// Capacity returns total fingerprint slots.
func (f *Filter[T]) Capacity() int { return f.BucketCount() * f.BucketCapacity() }

// Clear removes all fingerprints.
func (f *Filter[T]) Clear() {
	if f == nil || f.plain == nil {
		return
	}
	f.lock.Lock()
	defer f.lock.Unlock()
	f.plain.Clear()
}

// Lock excludes other access for Nl compound operations. Ordinary methods must
// not be called until Unlock.
func (f *Filter[T]) Lock() { f.lock.Lock() }

// Unlock releases Lock.
func (f *Filter[T]) Unlock() { f.lock.Unlock() }

// NlInsert is Insert without locking; the caller must hold Lock.
func (f *Filter[T]) NlInsert(value T) bool { return f.plain.Insert(value) }

// NlDelete is Delete without locking; the caller must hold Lock.
func (f *Filter[T]) NlDelete(value T) bool { return f.plain.Delete(value) }

// NlContains is Contains without locking; the caller must exclude mutation.
func (f *Filter[T]) NlContains(value T) bool { return f.plain.Contains(value) }

// NlCount is Count without locking.
func (f *Filter[T]) NlCount() uint64 { return f.plain.Count() }

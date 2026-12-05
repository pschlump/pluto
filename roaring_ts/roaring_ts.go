/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package roaring_ts is the mutex-guarded twin of roaring. Its zero value is
// ready for use. Reads and writes are synchronized, iterators and slices are
// snapshots, and set algebra snapshots each operand separately. Self-operations
// and opposite-way operations between bitmaps therefore do not deadlock.
package roaring_ts

import (
	"iter"
	"slices"
	"sync"

	"github.com/pschlump/pluto/roaring"
)

// Bitmap is a thread-safe mutable compressed uint32 set.
type Bitmap struct {
	lock  sync.RWMutex
	plain roaring.Bitmap
}

// New returns a thread-safe bitmap containing values.
func New(values ...uint32) *Bitmap {
	return &Bitmap{plain: *roaring.New(values...)}
}

func wrap(plain *roaring.Bitmap) *Bitmap {
	if plain == nil {
		return nil
	}
	return &Bitmap{plain: *plain}
}

// Add inserts value and reports whether the set changed. It panics on nil.
func (b *Bitmap) Add(value uint32) bool {
	if b == nil {
		panic("roaring_ts: Add called on nil Bitmap; use a zero value or New")
	}
	b.lock.Lock()
	defer b.lock.Unlock()
	return b.plain.Add(value)
}

// Remove deletes value and reports whether it was present. It panics on nil.
func (b *Bitmap) Remove(value uint32) bool {
	if b == nil {
		panic("roaring_ts: Remove called on nil Bitmap")
	}
	b.lock.Lock()
	defer b.lock.Unlock()
	return b.plain.Remove(value)
}

// Contains reports whether value is present.
func (b *Bitmap) Contains(value uint32) bool {
	if b == nil {
		return false
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Contains(value)
}

// Cardinality returns the number of members.
func (b *Bitmap) Cardinality() uint64 {
	if b == nil {
		return 0
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Cardinality()
}

// Len returns Cardinality as an int.
func (b *Bitmap) Len() int { return int(b.Cardinality()) }

// IsEmpty reports whether the set is empty.
func (b *Bitmap) IsEmpty() bool { return b.Cardinality() == 0 }

// Clear removes all members. A nil receiver is ignored.
func (b *Bitmap) Clear() {
	if b == nil {
		return
	}
	b.lock.Lock()
	defer b.lock.Unlock()
	b.plain.Clear()
}

// Minimum returns the least member.
func (b *Bitmap) Minimum() (uint32, bool) {
	if b == nil {
		return 0, false
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Minimum()
}

// Maximum returns the greatest member.
func (b *Bitmap) Maximum() (uint32, bool) {
	if b == nil {
		return 0, false
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Maximum()
}

// Rank returns the number of members less than or equal to value.
func (b *Bitmap) Rank(value uint32) uint64 {
	if b == nil {
		return 0
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Rank(value)
}

// Select returns the zero-based index-th member.
func (b *Bitmap) Select(index uint64) (uint32, bool) {
	if b == nil {
		return 0, false
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Select(index)
}

// ToSlice returns an ascending caller-owned snapshot.
func (b *Bitmap) ToSlice() []uint32 {
	if b == nil {
		return nil
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.ToSlice()
}

// All returns a lazy iterator over an ascending snapshot taken before return.
func (b *Bitmap) All() iter.Seq[uint32] { return slices.Values(b.ToSlice()) }

// Clone returns an independent thread-safe copy.
func (b *Bitmap) Clone() *Bitmap { return wrap(b.plainSnapshot()) }

// Freeze returns an independent immutable snapshot.
func (b *Bitmap) Freeze() *roaring.Frozen {
	if b == nil {
		return nil
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Freeze()
}

// Intersection returns values present in both operand snapshots.
func (b *Bitmap) Intersection(other *Bitmap) *Bitmap {
	return wrap(b.plainSnapshot().Intersection(other.plainSnapshot()))
}

// Union returns values present in either operand snapshot.
func (b *Bitmap) Union(other *Bitmap) *Bitmap {
	return wrap(b.plainSnapshot().Union(other.plainSnapshot()))
}

// Difference returns values present in b but not other, using separate snapshots.
func (b *Bitmap) Difference(other *Bitmap) *Bitmap {
	return wrap(b.plainSnapshot().Difference(other.plainSnapshot()))
}

// Xor returns values present in exactly one operand snapshot.
func (b *Bitmap) Xor(other *Bitmap) *Bitmap {
	return wrap(b.plainSnapshot().Xor(other.plainSnapshot()))
}

// Equal compares snapshots of both sets without holding two locks.
func (b *Bitmap) Equal(other *Bitmap) bool {
	return b.plainSnapshot().Equal(other.plainSnapshot())
}

func (b *Bitmap) plainSnapshot() *roaring.Bitmap {
	if b == nil {
		return nil
	}
	b.lock.RLock()
	defer b.lock.RUnlock()
	return b.plain.Clone()
}

// Lock excludes all other access for a caller-managed compound operation.
// Call Unlock after the corresponding Nl methods. Do not call ordinary methods
// while holding the write lock; they will deadlock.
func (b *Bitmap) Lock() { b.lock.Lock() }

// Unlock releases the write lock acquired by Lock.
func (b *Bitmap) Unlock() { b.lock.Unlock() }

// NlAdd is Add with no locking. The caller must hold Lock.
func (b *Bitmap) NlAdd(value uint32) bool { return b.plain.Add(value) }

// NlRemove is Remove with no locking. The caller must hold Lock.
func (b *Bitmap) NlRemove(value uint32) bool { return b.plain.Remove(value) }

// NlContains is Contains with no locking. The caller must hold Lock or
// otherwise exclude concurrent mutation.
func (b *Bitmap) NlContains(value uint32) bool { return b.plain.Contains(value) }

// NlCardinality is Cardinality with no locking.
func (b *Bitmap) NlCardinality() uint64 { return b.plain.Cardinality() }

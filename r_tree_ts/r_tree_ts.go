/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package r_tree_ts is the RWMutex-guarded twin of r_tree. Iterators are
// insertion-ordered snapshots taken under a read lock. Lock and Nl methods
// support caller-managed compounds without nested locking.
package r_tree_ts

import (
	"iter"
	"sync"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/r_tree"
)

// Tree is a thread-safe dynamic R-tree. Zero/nil trees read as empty but need a
// constructor before mutation.
type Tree[T any] struct {
	lock  sync.RWMutex
	plain *r_tree.Tree[T]
}

// New creates a tree using == for values.
func New[T comparable]() *Tree[T] { return &Tree[T]{plain: r_tree.New[T]()} }

// NewFunc creates a tree with custom value equality.
func NewFunc[T any](equal func(T, T) bool) *Tree[T] {
	return &Tree[T]{plain: r_tree.NewFunc(equal)}
}

// Insert adds one entry under a write lock.
func (t *Tree[T]) Insert(bounds g_lib.RectHV, value T) error {
	if t == nil || t.plain == nil {
		return r_tree.ErrUninitialized
	}
	t.lock.Lock()
	defer t.lock.Unlock()
	return t.plain.Insert(bounds, value)
}

// Delete removes one exact entry under a write lock.
func (t *Tree[T]) Delete(bounds g_lib.RectHV, value T) bool {
	if t == nil || t.plain == nil {
		return false
	}
	t.lock.Lock()
	defer t.lock.Unlock()
	return t.plain.Delete(bounds, value)
}

// Len returns the number of entries.
func (t *Tree[T]) Len() int {
	if t == nil || t.plain == nil {
		return 0
	}
	t.lock.RLock()
	defer t.lock.RUnlock()
	return t.plain.Len()
}

// IsEmpty reports whether no entries exist.
func (t *Tree[T]) IsEmpty() bool { return t.Len() == 0 }

// Clear removes all entries.
func (t *Tree[T]) Clear() {
	if t == nil || t.plain == nil {
		return
	}
	t.lock.Lock()
	defer t.lock.Unlock()
	t.plain.Clear()
}

// Overlaps returns an insertion-ordered snapshot iterator.
func (t *Tree[T]) Overlaps(query g_lib.RectHV) iter.Seq2[g_lib.RectHV, T] {
	if t == nil || t.plain == nil {
		return func(func(g_lib.RectHV, T) bool) {}
	}
	t.lock.RLock()
	defer t.lock.RUnlock()
	return t.plain.Overlaps(query)
}

// All returns an insertion-ordered snapshot iterator.
func (t *Tree[T]) All() iter.Seq[r_tree.Entry[T]] {
	if t == nil || t.plain == nil {
		return func(func(r_tree.Entry[T]) bool) {}
	}
	t.lock.RLock()
	defer t.lock.RUnlock()
	return t.plain.All()
}

// Lock excludes other access for Nl compounds. Ordinary methods must not be
// called until Unlock.
func (t *Tree[T]) Lock() { t.lock.Lock() }

// Unlock releases Lock.
func (t *Tree[T]) Unlock() { t.lock.Unlock() }

// NlInsert is Insert without locking; the caller must hold Lock.
func (t *Tree[T]) NlInsert(bounds g_lib.RectHV, value T) error {
	return t.plain.Insert(bounds, value)
}

// NlDelete is Delete without locking; the caller must hold Lock.
func (t *Tree[T]) NlDelete(bounds g_lib.RectHV, value T) bool {
	return t.plain.Delete(bounds, value)
}

// NlLen is Len without locking.
func (t *Tree[T]) NlLen() int { return t.plain.Len() }

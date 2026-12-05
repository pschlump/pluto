/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package bk_tree implements a Burkhard-Keller metric tree for radius queries.
// A caller-supplied integer metric must be symmetric, nonnegative, satisfy the
// triangle inequality, and return zero exactly for equivalent values. Search
// pruning relies on those laws. Insertion is expected O(log n) for well-behaved
// metrics but can be O(n); search is data-dependent and can also be O(n).
//
// A Tree is mutable and not safe for concurrent use. All and Search return
// snapshots, so their iterators do not retain tree locks or node references.
package bk_tree

import (
	"iter"
	"slices"
	"sort"
)

// Metric returns a nonnegative integer distance satisfying metric laws.
type Metric[T any] func(a, b T) int

// Match is a value within the requested radius.
type Match[T any] struct {
	Value    T
	Distance int
}

type node[T any] struct {
	value    T
	children map[int]*node[T]
	order    uint64
}

// Tree is a BK-tree. Its zero value and nil pointer read as empty; Add requires
// a constructor because a metric is mandatory.
type Tree[T any] struct {
	root   *node[T]
	metric Metric[T]
	count  int
	next   uint64
}

// New creates an empty tree. A nil metric panics.
func New[T any](metric Metric[T]) *Tree[T] {
	if metric == nil {
		panic("bk_tree: New requires a non-nil metric")
	}
	return &Tree[T]{metric: metric}
}

// Len returns the number of distinct values under the metric.
func (t *Tree[T]) Len() int {
	if t == nil {
		return 0
	}
	return t.count
}

// IsEmpty reports whether the tree is empty.
func (t *Tree[T]) IsEmpty() bool { return t.Len() == 0 }

// Add inserts value and reports whether it is new. Distance zero identifies an
// existing equivalent value. It panics on a nil/zero tree or negative metric.
func (t *Tree[T]) Add(value T) bool {
	if t == nil || t.metric == nil {
		panic("bk_tree: Add on zero-value Tree; use New(metric)")
	}
	if t.root == nil {
		t.root = &node[T]{value: value, order: t.next}
		t.next++
		t.count++
		return true
	}
	current := t.root
	for {
		distance := t.metric(current.value, value)
		if distance < 0 {
			panic("bk_tree: metric returned a negative distance")
		}
		if distance == 0 {
			return false
		}
		next := current.children[distance]
		if next == nil {
			if current.children == nil {
				current.children = make(map[int]*node[T])
			}
			current.children[distance] = &node[T]{value: value, order: t.next}
			t.next++
			t.count++
			return true
		}
		current = next
	}
}

// Search returns all values with distance(query,value)<=radius. Negative radii
// return an empty iterator. Results are ordered by increasing distance, then
// insertion order. The result snapshot is computed before the sequence returns.
func (t *Tree[T]) Search(query T, radius int) iter.Seq[Match[T]] {
	var matches []Match[T]
	type orderedMatch struct {
		match Match[T]
		order uint64
	}
	var ordered []orderedMatch
	if t != nil && t.root != nil && radius >= 0 {
		stack := []*node[T]{t.root}
		for len(stack) != 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			distance := t.metric(query, current.value)
			if distance < 0 {
				panic("bk_tree: metric returned a negative distance")
			}
			if distance <= radius {
				ordered = append(ordered, orderedMatch{match: Match[T]{Value: current.value, Distance: distance}, order: current.order})
			}
			for edge, child := range current.children {
				difference := edge - distance
				if difference < 0 {
					difference = -difference
				}
				if difference <= radius {
					stack = append(stack, child)
				}
			}
		}
	}
	sort.SliceStable(ordered, func(a, b int) bool {
		if ordered[a].match.Distance != ordered[b].match.Distance {
			return ordered[a].match.Distance < ordered[b].match.Distance
		}
		return ordered[a].order < ordered[b].order
	})
	matches = make([]Match[T], len(ordered))
	for index := range ordered {
		matches[index] = ordered[index].match
	}
	return slices.Values(matches)
}

// All returns values in insertion order as a lazy iterator over a snapshot.
func (t *Tree[T]) All() iter.Seq[T] {
	if t == nil || t.root == nil {
		return slices.Values([]T(nil))
	}
	type orderedValue struct {
		value T
		order uint64
	}
	var values []orderedValue
	stack := []*node[T]{t.root}
	for len(stack) != 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		values = append(values, orderedValue{value: current.value, order: current.order})
		for _, child := range current.children {
			stack = append(stack, child)
		}
	}
	sort.SliceStable(values, func(a, b int) bool { return values[a].order < values[b].order })
	result := make([]T, len(values))
	for index := range values {
		result[index] = values[index].value
	}
	return slices.Values(result)
}

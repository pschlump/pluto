/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package r_tree implements a dynamic two-dimensional R-tree over
// g_lib.RectHV and generic values. It supports insertion, exact-entry deletion,
// and bounding-box overlap queries. Rectangles produce candidates for exact
// geometry checks; the tree does not interpret arbitrary shapes.
//
// Nodes use quadratic splitting with minimum occupancy 6 and maximum 16.
// Deletion condenses the root and rebuilds by reinsertion if any non-root node
// underflows. This makes deletion occasionally O(n log n) but preserves a
// balanced tree. Queries are data-dependent and can be O(n) under heavy overlap.
// All and Overlaps return insertion-ordered snapshots.
//
// Trees are mutable and not safe for concurrent use; r_tree_ts is the twin.
package r_tree

import (
	"errors"
	"iter"
	"math"
	"slices"
	"sort"

	"github.com/pschlump/pluto/g_lib"
)

const (
	maxEntries = 16
	minEntries = 6
)

var (
	ErrInvalidBounds = errors.New("r_tree: bounds must be finite, non-NaN, and ordered")
	ErrUninitialized = errors.New("r_tree: use New or NewFunc before mutation")
)

// Entry is one rectangle and value returned by All.
type Entry[T any] struct {
	Bounds g_lib.RectHV
	Value  T
}

type item[T any] struct {
	bounds g_lib.RectHV
	value  T
	child  *node[T]
	order  uint64
}

type node[T any] struct {
	leaf   bool
	items  []item[T]
	bounds g_lib.RectHV
}

// Tree is a dynamic R-tree. Its zero value reads as empty but needs New or
// NewFunc before mutation to establish value equality.
type Tree[T any] struct {
	root  *node[T]
	equal func(T, T) bool
	count int
	next  uint64
}

// New creates a tree using == for value equality.
func New[T comparable]() *Tree[T] {
	return NewFunc(func(a, b T) bool { return a == b })
}

// NewFunc creates a tree with caller-supplied value equality. Nil panics.
func NewFunc[T any](equal func(T, T) bool) *Tree[T] {
	if equal == nil {
		panic("r_tree: NewFunc requires non-nil equality")
	}
	return &Tree[T]{equal: equal}
}

// Len returns the number of entries, including duplicate bounds/value pairs.
func (t *Tree[T]) Len() int {
	if t == nil {
		return 0
	}
	return t.count
}

// IsEmpty reports whether the tree has no entries.
func (t *Tree[T]) IsEmpty() bool { return t.Len() == 0 }

// Clear removes all entries while retaining equality.
func (t *Tree[T]) Clear() {
	if t != nil {
		t.root = nil
		t.count = 0
	}
}

// Insert adds one entry. Duplicate entries are allowed. Invalid bounds and
// uninitialized/nil trees return errors without mutation.
func (t *Tree[T]) Insert(bounds g_lib.RectHV, value T) error {
	if t == nil || t.equal == nil {
		return ErrUninitialized
	}
	if !validBounds(bounds) {
		return ErrInvalidBounds
	}
	t.insertItem(item[T]{bounds: bounds, value: value, order: t.next})
	t.next++
	return nil
}

func (t *Tree[T]) insertItem(value item[T]) {
	if t.root == nil {
		t.root = &node[T]{leaf: true, items: []item[T]{value}, bounds: value.bounds}
		t.count = 1
		return
	}
	split := insertNode(t.root, value)
	if split != nil {
		t.root = &node[T]{items: []item[T]{
			{child: t.root, bounds: t.root.bounds},
			{child: split, bounds: split.bounds},
		}}
		t.root.recalculate()
	}
	t.count++
}

func insertNode[T any](current *node[T], value item[T]) *node[T] {
	if current.leaf {
		current.items = append(current.items, value)
	} else {
		selected := 0
		bestGrowth, bestArea := math.Inf(1), math.Inf(1)
		for index, child := range current.items {
			combined := combine(child.bounds, value.bounds)
			growth := enlargement(child.bounds, combined)
			area := rectangleArea(child.bounds)
			if growth < bestGrowth || growth == bestGrowth && area < bestArea {
				selected, bestGrowth, bestArea = index, growth, area
			}
		}
		child := current.items[selected].child
		split := insertNode(child, value)
		current.items[selected].bounds = child.bounds
		if split != nil {
			current.items = append(current.items, item[T]{child: split, bounds: split.bounds})
		}
	}
	current.recalculate()
	if len(current.items) <= maxEntries {
		return nil
	}
	return splitNode(current)
}

// Delete removes one entry with exactly equal bounds and equal value. It
// returns false if no entry matches or the tree is uninitialized.
func (t *Tree[T]) Delete(bounds g_lib.RectHV, value T) bool {
	if t == nil || t.root == nil || t.equal == nil || !validBounds(bounds) {
		return false
	}
	_, deleted := deleteNode(t.root, bounds, value, t.equal)
	if !deleted {
		return false
	}
	t.count--
	if t.root != nil && len(t.root.items) == 0 {
		t.root = nil
	} else if t.root != nil && !t.root.leaf && len(t.root.items) == 1 {
		t.root = t.root.items[0].child
	}
	if t.root != nil && hasUnderflow(t.root, true) {
		entries := t.leafItems()
		t.root = nil
		t.count = 0
		for _, entry := range entries {
			t.insertItem(entry)
		}
	}
	return true
}

func deleteNode[T any](current *node[T], bounds g_lib.RectHV, value T, equal func(T, T) bool) (item[T], bool) {
	if current.leaf {
		for index, candidate := range current.items {
			if candidate.bounds == bounds && equal(candidate.value, value) {
				current.items = slices.Delete(current.items, index, index+1)
				current.recalculate()
				return candidate, true
			}
		}
		return item[T]{}, false
	}
	for index, parent := range current.items {
		if !parent.bounds.Intersects(bounds) {
			continue
		}
		removed, deleted := deleteNode(parent.child, bounds, value, equal)
		if !deleted {
			continue
		}
		if len(parent.child.items) == 0 {
			current.items = slices.Delete(current.items, index, index+1)
		} else {
			current.items[index].bounds = parent.child.bounds
		}
		current.recalculate()
		return removed, true
	}
	return item[T]{}, false
}

// Overlaps lazily yields entries intersecting query, with touching boundaries
// included. Invalid queries yield nothing. Results are an insertion-ordered
// snapshot, so mutation after the call is not visible.
func (t *Tree[T]) Overlaps(query g_lib.RectHV) iter.Seq2[g_lib.RectHV, T] {
	entries := make([]Entry[T], 0)
	if t != nil && t.root != nil && validBounds(query) {
		var matches []item[T]
		stack := []*node[T]{t.root}
		for len(stack) != 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, value := range current.items {
				if !value.bounds.Intersects(query) {
					continue
				}
				if current.leaf {
					matches = append(matches, value)
				} else {
					stack = append(stack, value.child)
				}
			}
		}
		sort.SliceStable(matches, func(a, b int) bool { return matches[a].order < matches[b].order })
		entries = make([]Entry[T], len(matches))
		for index, match := range matches {
			entries[index] = Entry[T]{Bounds: match.bounds, Value: match.value}
		}
	}
	return func(yield func(g_lib.RectHV, T) bool) {
		for _, entry := range entries {
			if !yield(entry.Bounds, entry.Value) {
				return
			}
		}
	}
}

// All returns all entries in original insertion order as a snapshot iterator.
func (t *Tree[T]) All() iter.Seq[Entry[T]] {
	if t == nil || t.root == nil {
		return slices.Values([]Entry[T](nil))
	}
	items := t.leafItems()
	entries := make([]Entry[T], len(items))
	for index, item := range items {
		entries[index] = Entry[T]{Bounds: item.bounds, Value: item.value}
	}
	return slices.Values(entries)
}

func (t *Tree[T]) leafItems() []item[T] {
	if t.root == nil {
		return nil
	}
	var result []item[T]
	stack := []*node[T]{t.root}
	for len(stack) != 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current.leaf {
			result = append(result, current.items...)
		} else {
			for _, child := range current.items {
				stack = append(stack, child.child)
			}
		}
	}
	sort.SliceStable(result, func(a, b int) bool { return result[a].order < result[b].order })
	return result
}

func splitNode[T any](current *node[T]) *node[T] {
	items := current.items
	first, second := pickSeeds(items)
	leftItems := []item[T]{items[first]}
	rightItems := []item[T]{items[second]}
	remaining := make([]item[T], 0, len(items)-2)
	for index, value := range items {
		if index != first && index != second {
			remaining = append(remaining, value)
		}
	}
	leftBounds, rightBounds := leftItems[0].bounds, rightItems[0].bounds
	for len(remaining) != 0 {
		if len(leftItems)+len(remaining) == minEntries {
			for _, value := range remaining {
				leftItems = append(leftItems, value)
				leftBounds = combine(leftBounds, value.bounds)
			}
			break
		}
		if len(rightItems)+len(remaining) == minEntries {
			for _, value := range remaining {
				rightItems = append(rightItems, value)
				rightBounds = combine(rightBounds, value.bounds)
			}
			break
		}
		selected := 0
		preference := -1.0
		var leftGrowth, rightGrowth float64
		for index, value := range remaining {
			left := enlargement(leftBounds, combine(leftBounds, value.bounds))
			right := enlargement(rightBounds, combine(rightBounds, value.bounds))
			difference := math.Abs(left - right)
			if math.IsNaN(difference) {
				difference = math.Inf(1)
			}
			if difference > preference {
				selected, preference, leftGrowth, rightGrowth = index, difference, left, right
			}
		}
		value := remaining[selected]
		remaining = slices.Delete(remaining, selected, selected+1)
		assignLeft := leftGrowth < rightGrowth
		if leftGrowth == rightGrowth {
			leftArea, rightArea := rectangleArea(leftBounds), rectangleArea(rightBounds)
			assignLeft = leftArea < rightArea || leftArea == rightArea && len(leftItems) <= len(rightItems)
		}
		if assignLeft {
			leftItems = append(leftItems, value)
			leftBounds = combine(leftBounds, value.bounds)
		} else {
			rightItems = append(rightItems, value)
			rightBounds = combine(rightBounds, value.bounds)
		}
	}
	current.items = leftItems
	current.bounds = leftBounds
	return &node[T]{leaf: current.leaf, items: rightItems, bounds: rightBounds}
}

func pickSeeds[T any](items []item[T]) (int, int) {
	first, second := 0, 1
	worst := math.Inf(-1)
	for a := 0; a < len(items); a++ {
		for b := a + 1; b < len(items); b++ {
			waste := rectangleArea(combine(items[a].bounds, items[b].bounds)) - rectangleArea(items[a].bounds) - rectangleArea(items[b].bounds)
			if math.IsNaN(waste) {
				waste = math.Inf(1)
			}
			if waste > worst {
				first, second, worst = a, b, waste
			}
		}
	}
	return first, second
}

func (n *node[T]) recalculate() {
	if len(n.items) == 0 {
		n.bounds = g_lib.RectHV{}
		return
	}
	n.bounds = n.items[0].bounds
	for _, value := range n.items[1:] {
		n.bounds = combine(n.bounds, value.bounds)
	}
}

func validBounds(bounds g_lib.RectHV) bool {
	return bounds.Xmin <= bounds.Xmax && bounds.Ymin <= bounds.Ymax &&
		!math.IsNaN(bounds.Xmin) && !math.IsNaN(bounds.Xmax) && !math.IsNaN(bounds.Ymin) && !math.IsNaN(bounds.Ymax) &&
		!math.IsInf(bounds.Xmin, 0) && !math.IsInf(bounds.Xmax, 0) && !math.IsInf(bounds.Ymin, 0) && !math.IsInf(bounds.Ymax, 0)
}

func combine(a, b g_lib.RectHV) g_lib.RectHV {
	return g_lib.RectHV{Xmin: min(a.Xmin, b.Xmin), Ymin: min(a.Ymin, b.Ymin), Xmax: max(a.Xmax, b.Xmax), Ymax: max(a.Ymax, b.Ymax)}
}

func rectangleArea(bounds g_lib.RectHV) float64 {
	area := (bounds.Xmax - bounds.Xmin) * (bounds.Ymax - bounds.Ymin)
	if math.IsNaN(area) {
		return math.Inf(1)
	}
	return area
}

func enlargement(old, combined g_lib.RectHV) float64 {
	oldArea, newArea := rectangleArea(old), rectangleArea(combined)
	if math.IsInf(oldArea, 1) && math.IsInf(newArea, 1) {
		return 0
	}
	growth := newArea - oldArea
	if math.IsNaN(growth) {
		return math.Inf(1)
	}
	return growth
}

func hasUnderflow[T any](current *node[T], root bool) bool {
	if !root && len(current.items) < minEntries {
		return true
	}
	if current.leaf {
		return false
	}
	for _, child := range current.items {
		if hasUnderflow(child.child, false) {
			return true
		}
	}
	return false
}

func validate[T any](current *node[T], root bool, depth int, leafDepth *int) int {
	if current == nil {
		return 0
	}
	if len(current.items) > maxEntries || !root && len(current.items) < minEntries || root && !current.leaf && len(current.items) < 2 {
		return -1
	}
	if root && len(current.items) == 0 {
		return 0
	}
	bounds := current.items[0].bounds
	count := 0
	for _, value := range current.items {
		bounds = combine(bounds, value.bounds)
		if current.leaf {
			if value.child != nil {
				return -1
			}
			count++
			continue
		}
		if value.child == nil || value.bounds != value.child.bounds {
			return -1
		}
		children := validate(value.child, false, depth+1, leafDepth)
		if children < 0 {
			return -1
		}
		count += children
	}
	if bounds != current.bounds {
		return -1
	}
	if current.leaf {
		if *leafDepth == -1 {
			*leafDepth = depth
		} else if *leafDepth != depth {
			return -1
		}
	}
	return count
}

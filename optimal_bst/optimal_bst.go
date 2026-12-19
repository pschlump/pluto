/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package optimal_bst constructs minimum-expected-cost static binary search
// trees from successful and unsuccessful search weights.
package optimal_bst

import (
	"cmp"
	"errors"
	"fmt"
	"math"

	"github.com/pschlump/pluto/binary_tree"
)

var (
	ErrNilCompare    = errors.New("optimal_bst: nil comparison function")
	ErrNilResult     = errors.New("optimal_bst: nil result")
	ErrWeightLength  = errors.New("optimal_bst: invalid weight slice length")
	ErrInvalidWeight = errors.New("optimal_bst: weights must be finite and nonnegative")
	ErrUnorderedKeys = errors.New("optimal_bst: keys must be strictly increasing")
)

// Node is an immutable reconstructed tree node. Index is the node's position in
// the original ordered key slice.
type Node[T any] struct {
	key         T
	index       int
	left, right *Node[T]
}

// Key returns the node's key.
func (n *Node[T]) Key() T {
	if n == nil {
		var zero T
		return zero
	}
	return n.key
}

// Index returns the node's original key index, or -1 for nil.
func (n *Node[T]) Index() int {
	if n == nil {
		return -1
	}
	return n.index
}

// Left returns the left child.
func (n *Node[T]) Left() *Node[T] {
	if n == nil {
		return nil
	}
	return n.left
}

// Right returns the right child.
func (n *Node[T]) Right() *Node[T] {
	if n == nil {
		return nil
	}
	return n.right
}

// Result is an immutable optimal-tree solution.
type Result[T any] struct {
	keys   []T
	root   *Node[T]
	cost   float64
	roots  []int
	length int
}

// Build constructs an optimal static binary search tree. Keys must be strictly
// increasing according to compare. successful has one weight per key.
// unsuccessful may be empty, representing all zero weights, or contain n+1 gap
// weights: gap zero precedes all keys, gap n follows all keys, and gap i lies
// between keys i-1 and i. All weights must be finite and nonnegative.
//
// Build uses O(n^3) time and O(n^2) space. Equal-cost roots choose the lowest
// key index.
func Build[T any](keys []T, successful, unsuccessful []float64, compare func(T, T) int) (*Result[T], error) {
	if compare == nil {
		return nil, ErrNilCompare
	}
	n := len(keys)
	if len(successful) != n {
		return nil, fmt.Errorf("%w: got %d successful weights for %d keys", ErrWeightLength, len(successful), n)
	}
	if len(unsuccessful) != 0 && len(unsuccessful) != n+1 {
		return nil, fmt.Errorf("%w: got %d unsuccessful weights, want 0 or %d", ErrWeightLength, len(unsuccessful), n+1)
	}
	for i := 1; i < n; i++ {
		if compare(keys[i-1], keys[i]) >= 0 {
			return nil, fmt.Errorf("%w at indexes %d and %d", ErrUnorderedKeys, i-1, i)
		}
	}
	for i, weight := range successful {
		if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
			return nil, fmt.Errorf("%w: successful[%d]=%v", ErrInvalidWeight, i, weight)
		}
	}
	gaps := make([]float64, n+1)
	copy(gaps, unsuccessful)
	for i, weight := range gaps {
		if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 {
			return nil, fmt.Errorf("%w: unsuccessful[%d]=%v", ErrInvalidWeight, i, weight)
		}
	}

	stride := n + 1
	at := func(i, j int) int { return i*stride + j }
	costs := make([]float64, stride*stride)
	weights := make([]float64, stride*stride)
	roots := make([]int, stride*stride)
	for i := range roots {
		roots[i] = -1
	}
	for i := 0; i <= n; i++ {
		weights[at(i, i)] = gaps[i]
	}
	for length := 1; length <= n; length++ {
		for i := 0; i+length <= n; i++ {
			j := i + length
			weights[at(i, j)] = weights[at(i, j-1)] + successful[j-1] + gaps[j]
			best := math.Inf(1)
			bestRoot := i
			for root := i; root < j; root++ {
				candidate := costs[at(i, root)] + costs[at(root+1, j)]
				if candidate < best {
					best = candidate
					bestRoot = root
				}
			}
			costs[at(i, j)] = weights[at(i, j)] + best
			roots[at(i, j)] = bestRoot
		}
	}
	if n == 0 {
		costs[at(0, 0)] = gaps[0]
	}
	result := &Result[T]{
		keys:   append([]T(nil), keys...),
		cost:   costs[at(0, n)],
		roots:  roots,
		length: n,
	}
	var reconstruct func(int, int) *Node[T]
	reconstruct = func(i, j int) *Node[T] {
		if i == j {
			return nil
		}
		root := roots[at(i, j)]
		return &Node[T]{
			key:   result.keys[root],
			index: root,
			left:  reconstruct(i, root),
			right: reconstruct(root+1, j),
		}
	}
	result.root = reconstruct(0, n)
	return result, nil
}

// BuildOrdered is Build for naturally ordered keys.
func BuildOrdered[T cmp.Ordered](keys []T, successful, unsuccessful []float64) (*Result[T], error) {
	return Build(keys, successful, unsuccessful, cmp.Compare[T])
}

// Len returns the number of keys.
func (r *Result[T]) Len() int {
	if r == nil {
		return 0
	}
	return r.length
}

// ExpectedCost returns the minimum weighted search cost. A successful key at
// depth d contributes weight*(d+1); an unsuccessful null gap at depth d
// contributes weight*d. The root has depth zero.
func (r *Result[T]) ExpectedCost() float64 {
	if r == nil {
		return 0
	}
	return r.cost
}

// Root returns the reconstructed root, or nil for an empty tree.
func (r *Result[T]) Root() *Node[T] {
	if r == nil {
		return nil
	}
	return r.root
}

// RootIndex returns the chosen root for the half-open key interval [i,j).
// Empty and invalid intervals return false.
func (r *Result[T]) RootIndex(i, j int) (int, bool) {
	if r == nil || i < 0 || j > r.length || i >= j {
		return -1, false
	}
	return r.roots[i*(r.length+1)+j], true
}

// BinaryTree materializes the same shape using the repository's binary_tree
// package. Preorder insertion preserves every parent-child relationship for a
// binary search tree. The returned tree is independently mutable.
func (r *Result[T]) BinaryTree(compare func(T, T) int) (*binary_tree.BinaryTree[T], error) {
	if r == nil {
		return nil, ErrNilResult
	}
	if compare == nil {
		return nil, ErrNilCompare
	}
	tree := binary_tree.NewBinaryTreeFunc(compare)
	var insertPreorder func(*Node[T])
	insertPreorder = func(node *Node[T]) {
		if node == nil {
			return
		}
		tree.Insert(node.key)
		insertPreorder(node.left)
		insertPreorder(node.right)
	}
	insertPreorder(r.root)
	return tree, nil
}

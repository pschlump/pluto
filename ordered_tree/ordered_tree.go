/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package ordered_tree implements a generic rooted tree with ordered children.
// Nodes are stable pointers, and detaching a node preserves its entire subtree.
package ordered_tree

import (
	"errors"
	"iter"
)

var (
	ErrNilNode      = errors.New("ordered_tree: nil node")
	ErrNotAttached  = errors.New("ordered_tree: node is not attached to this tree")
	ErrAttached     = errors.New("ordered_tree: subtree root is already attached")
	ErrHasParent    = errors.New("ordered_tree: subtree root still has a parent")
	ErrRootExists   = errors.New("ordered_tree: tree already has a root")
	ErrInvalidIndex = errors.New("ordered_tree: child index out of range")
	ErrCycle        = errors.New("ordered_tree: attachment would create a cycle")
)

// Tree is a rooted ordered tree. Its zero value is empty. A Tree must not be
// copied after nodes are attached, and it is not safe for concurrent mutation.
type Tree[T any] struct {
	root *Node[T]
	size int
}

// Node is a stable handle to a value and its ordered children. Its fields are
// private so parent and sibling links cannot be corrupted by callers.
type Node[T any] struct {
	value T
	owner *Tree[T]

	parent                   *Node[T]
	firstChild, lastChild    *Node[T]
	prevSibling, nextSibling *Node[T]
	childCount               int
}

// New returns an empty tree.
func New[T any]() *Tree[T] { return &Tree[T]{} }

// NewWithRoot returns a tree containing one root node with value.
func NewWithRoot[T any](value T) *Tree[T] {
	tree := &Tree[T]{}
	root := NewNode(value)
	root.owner = tree
	tree.root = root
	tree.size = 1
	return tree
}

// NewNode returns a detached node with no children. It can be inserted with
// Attach, including into a different tree.
func NewNode[T any](value T) *Node[T] { return &Node[T]{value: value} }

// Root returns the root, or nil when the tree is empty.
func (t *Tree[T]) Root() *Node[T] {
	if t == nil {
		return nil
	}
	return t.root
}

// Len returns the number of attached nodes.
func (t *Tree[T]) Len() int {
	if t == nil {
		return 0
	}
	return t.size
}

// IsEmpty reports whether the tree has no root.
func (t *Tree[T]) IsEmpty() bool { return t == nil || t.root == nil }

// Clear detaches the root and makes the tree empty. The former root and its
// descendants remain linked as a detached subtree.
func (t *Tree[T]) Clear() {
	if t == nil {
		return
	}
	t.root = nil
	t.size = 0
}

// Value returns the node's value.
func (n *Node[T]) Value() T { return n.value }

// SetValue replaces the node's value without changing its position.
func (n *Node[T]) SetValue(value T) { n.value = value }

// Parent returns the parent, or nil for a root or detached subtree root.
func (n *Node[T]) Parent() *Node[T] {
	if n == nil {
		return nil
	}
	return n.parent
}

// LeftmostChild returns the first child, or nil for a leaf.
func (n *Node[T]) LeftmostChild() *Node[T] {
	if n == nil {
		return nil
	}
	return n.firstChild
}

// RightmostChild returns the last child, or nil for a leaf.
func (n *Node[T]) RightmostChild() *Node[T] {
	if n == nil {
		return nil
	}
	return n.lastChild
}

// LeftSibling returns the preceding sibling, or nil when none exists.
func (n *Node[T]) LeftSibling() *Node[T] {
	if n == nil {
		return nil
	}
	return n.prevSibling
}

// RightSibling returns the following sibling, or nil when none exists.
func (n *Node[T]) RightSibling() *Node[T] {
	if n == nil {
		return nil
	}
	return n.nextSibling
}

// ChildCount returns the number of direct children.
func (n *Node[T]) ChildCount() int {
	if n == nil {
		return 0
	}
	return n.childCount
}

// IsAttached reports whether n currently belongs to its owner's attached tree.
func (n *Node[T]) IsAttached() bool {
	return n != nil && n.owner != nil && rootOf(n) == n.owner.root
}

// Children iterates over the direct children from left to right. The node must
// not be structurally modified during iteration.
func (n *Node[T]) Children() iter.Seq[*Node[T]] {
	return func(yield func(*Node[T]) bool) {
		if n == nil {
			return
		}
		for child := n.firstChild; child != nil; child = child.nextSibling {
			if !yield(child) {
				return
			}
		}
	}
}

// SetRoot attaches a new root with value. The tree must be empty.
func (t *Tree[T]) SetRoot(value T) (*Node[T], error) {
	root := NewNode(value)
	if err := t.Attach(nil, 0, root); err != nil {
		return nil, err
	}
	return root, nil
}

// AppendChild creates a value node as parent's last child.
func (t *Tree[T]) AppendChild(parent *Node[T], value T) (*Node[T], error) {
	if err := t.requireAttached(parent); err != nil {
		return nil, err
	}
	child := NewNode(value)
	if err := t.Attach(parent, parent.childCount, child); err != nil {
		return nil, err
	}
	return child, nil
}

// InsertChild creates a value node at index among parent's children. Index may
// equal ChildCount to append.
func (t *Tree[T]) InsertChild(parent *Node[T], index int, value T) (*Node[T], error) {
	if err := t.requireAttached(parent); err != nil {
		return nil, err
	}
	child := NewNode(value)
	if err := t.Attach(parent, index, child); err != nil {
		return nil, err
	}
	return child, nil
}

// Attach inserts a detached subtree at index under parent. If parent is nil,
// the tree must be empty, index must be zero, and subtree becomes the root.
// Every node in a cross-tree move is rebound to the destination tree.
func (t *Tree[T]) Attach(parent *Node[T], index int, subtree *Node[T]) error {
	if subtree == nil {
		return ErrNilNode
	}
	if parent == nil {
		if t.root != nil {
			return ErrRootExists
		}
		if index != 0 {
			return ErrInvalidIndex
		}
	} else {
		if err := t.requireAttached(parent); err != nil {
			return err
		}
		if index < 0 || index > parent.childCount {
			return ErrInvalidIndex
		}
	}
	for ancestor := parent; ancestor != nil; ancestor = ancestor.parent {
		if ancestor == subtree {
			return ErrCycle
		}
	}
	if subtree.IsAttached() {
		return ErrAttached
	}
	if subtree.parent != nil {
		return ErrHasParent
	}

	size := rebind(subtree, t)
	if parent == nil {
		t.root = subtree
	} else {
		linkChild(parent, index, subtree)
	}
	t.size += size
	return nil
}

// Detach removes node and its complete subtree from the tree and returns the
// same node as the detached subtree root. Parent, child, and sibling links
// inside the subtree remain intact. The returned node can be attached again.
func (t *Tree[T]) Detach(node *Node[T]) (*Node[T], error) {
	if err := t.requireAttached(node); err != nil {
		return nil, err
	}
	size := subtreeSize(node)
	if node.parent == nil {
		t.root = nil
	} else {
		unlinkChild(node)
	}
	t.size -= size
	return node, nil
}

func (t *Tree[T]) requireAttached(node *Node[T]) error {
	if node == nil {
		return ErrNilNode
	}
	if node.owner != t || !node.IsAttached() {
		return ErrNotAttached
	}
	return nil
}

func rootOf[T any](node *Node[T]) *Node[T] {
	for node.parent != nil {
		node = node.parent
	}
	return node
}

func subtreeSize[T any](root *Node[T]) int {
	count := 0
	stack := []*Node[T]{root}
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		stack = stack[:last]
		count++
		for child := node.lastChild; child != nil; child = child.prevSibling {
			stack = append(stack, child)
		}
	}
	return count
}

func rebind[T any](root *Node[T], owner *Tree[T]) int {
	count := 0
	stack := []*Node[T]{root}
	for len(stack) > 0 {
		last := len(stack) - 1
		node := stack[last]
		stack = stack[:last]
		node.owner = owner
		count++
		for child := node.lastChild; child != nil; child = child.prevSibling {
			stack = append(stack, child)
		}
	}
	return count
}

func linkChild[T any](parent *Node[T], index int, child *Node[T]) {
	if parent.childCount == 0 {
		parent.firstChild = child
		parent.lastChild = child
	} else if index == 0 {
		child.nextSibling = parent.firstChild
		parent.firstChild.prevSibling = child
		parent.firstChild = child
	} else if index == parent.childCount {
		child.prevSibling = parent.lastChild
		parent.lastChild.nextSibling = child
		parent.lastChild = child
	} else {
		next := parent.firstChild
		for i := 0; i < index; i++ {
			next = next.nextSibling
		}
		prev := next.prevSibling
		child.prevSibling = prev
		child.nextSibling = next
		prev.nextSibling = child
		next.prevSibling = child
	}
	child.parent = parent
	parent.childCount++
}

func unlinkChild[T any](node *Node[T]) {
	parent := node.parent
	if node.prevSibling != nil {
		node.prevSibling.nextSibling = node.nextSibling
	} else {
		parent.firstChild = node.nextSibling
	}
	if node.nextSibling != nil {
		node.nextSibling.prevSibling = node.prevSibling
	} else {
		parent.lastChild = node.prevSibling
	}
	node.parent = nil
	node.prevSibling = nil
	node.nextSibling = nil
	parent.childCount--
}

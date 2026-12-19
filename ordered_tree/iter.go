/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package ordered_tree

import "iter"

// Preorder iterates over values, visiting each node before its children from
// left to right. The tree must not be structurally modified during iteration.
func (t *Tree[T]) Preorder() iter.Seq[T] {
	return func(yield func(T) bool) {
		if t == nil || t.root == nil {
			return
		}
		stack := []*Node[T]{t.root}
		for len(stack) > 0 {
			last := len(stack) - 1
			node := stack[last]
			stack = stack[:last]
			if !yield(node.value) {
				return
			}
			for child := node.lastChild; child != nil; child = child.prevSibling {
				stack = append(stack, child)
			}
		}
	}
}

// Postorder iterates over values, visiting children from left to right before
// their parent. The tree must not be structurally modified during iteration.
func (t *Tree[T]) Postorder() iter.Seq[T] {
	return func(yield func(T) bool) {
		if t == nil || t.root == nil {
			return
		}
		var visited *Node[T]
		current := t.root
		stack := make([]*Node[T], 0)
		for current != nil || len(stack) > 0 {
			if current != nil {
				stack = append(stack, current)
				current = current.firstChild
				continue
			}
			node := stack[len(stack)-1]
			var next *Node[T]
			if visited != nil && visited.parent == node {
				next = visited.nextSibling
			} else {
				next = node.firstChild
			}
			if next != nil {
				current = next
				continue
			}
			if !yield(node.value) {
				return
			}
			visited = node
			stack = stack[:len(stack)-1]
		}
	}
}

// LevelOrder iterates over values one level at a time, from left to right
// within each level. The tree must not be structurally modified during iteration.
func (t *Tree[T]) LevelOrder() iter.Seq[T] {
	return func(yield func(T) bool) {
		if t == nil || t.root == nil {
			return
		}
		queue := []*Node[T]{t.root}
		for head := 0; head < len(queue); head++ {
			node := queue[head]
			if !yield(node.value) {
				return
			}
			for child := node.firstChild; child != nil; child = child.nextSibling {
				queue = append(queue, child)
			}
		}
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package b_tree

import (
	"errors"
	"fmt"
)

var (
	ErrUninitialized   = errors.New("b_tree: split/join requires trees created by a constructor")
	ErrOrderMismatch   = errors.New("b_tree: join requires equal B-tree orders")
	ErrOverlappingKeys = errors.New("b_tree: join requires every left key to precede every right key")
	ErrSameTree        = errors.New("b_tree: join requires distinct input trees")
)

// Split consumes tt and partitions it at pivot. The left result contains every
// element less than pivot; the right result contains every element greater than
// or equal to pivot. Thus an element equal to pivot is retained in the right
// result. Both results have tt's order and comparison function, and tt is empty
// after a successful split. A missing pivot partitions between its neighboring
// keys. The receiver is unchanged when it is nil or uninitialized.
//
// Only the search spine and the nodes joined along it are changed. Structural
// work is O(log n) for a fixed B-tree order, not O(n) remove/reinsert work.
func (tt *BTree[T]) Split(pivot T) (left, right *BTree[T], err error) {
	if err := checkSplitJoinTree(tt); err != nil {
		return nil, nil, err
	}
	leftRoot, rightRoot, _, _ := tt.splitNode(tt.root, pivot, nodeHeight(tt.root))
	left = &BTree[T]{root: leftRoot, order: tt.order, cmp: tt.cmp, length: subtreeSize(leftRoot)}
	right = &BTree[T]{root: rightRoot, order: tt.order, cmp: tt.cmp, length: subtreeSize(rightRoot)}
	tt.root = nil
	tt.length = 0
	return left, right, nil
}

// Join consumes left and right and returns their concatenation. The trees must
// be distinct, initialized, have the same order, use consistent comparison
// functions, and satisfy left.Max < right.Min when both are nonempty. Function
// values cannot be compared, so comparison consistency is a caller precondition.
// Errors leave both inputs unchanged. Success empties both inputs; the returned
// tree uses left's comparison function.
//
// Join rebalances along one or both search spines in O(log n) structural work
// for a fixed B-tree order. It does not reinsert the elements.
func Join[T any](left, right *BTree[T]) (*BTree[T], error) {
	if err := checkSplitJoinTree(left); err != nil {
		return nil, fmt.Errorf("left: %w", err)
	}
	if err := checkSplitJoinTree(right); err != nil {
		return nil, fmt.Errorf("right: %w", err)
	}
	if left == right {
		return nil, ErrSameTree
	}
	if left.order != right.order {
		return nil, fmt.Errorf("%w: left order %d, right order %d", ErrOrderMismatch, left.order, right.order)
	}
	if left.root != nil && right.root != nil {
		leftMax, _ := left.FindMax()
		rightMin, _ := right.FindMin()
		if left.compare(leftMax, rightMin) >= 0 {
			return nil, fmt.Errorf("%w: left maximum %v, right minimum %v", ErrOverlappingKeys, leftMax, rightMin)
		}
	}

	total := left.length + right.length
	var root *BTreeNode[T]
	switch {
	case left.root == nil:
		root = right.root
	case right.root == nil:
		root = left.root
	default:
		median := left.deleteMaxRec(left.root)
		left.shrinkRoot()
		root, _ = left.join3(left.root, nodeHeight(left.root), median, right.root, nodeHeight(right.root))
	}
	result := &BTree[T]{root: root, order: left.order, cmp: left.cmp, length: total}
	left.root = nil
	left.length = 0
	right.root = nil
	right.length = 0
	return result, nil
}

func checkSplitJoinTree[T any](tt *BTree[T]) error {
	if tt == nil || tt.cmp == nil || tt.order < 3 {
		return ErrUninitialized
	}
	return nil
}

func nodeHeight[T any](n *BTreeNode[T]) int {
	height := 0
	for n != nil {
		height++
		if n.children == nil {
			break
		}
		n = n.children[0]
	}
	return height
}

func subtreeSize[T any](n *BTreeNode[T]) int {
	if n == nil {
		return 0
	}
	return n.size
}

func (tt *BTree[T]) splitNode(n *BTreeNode[T], pivot T, height int) (left, right *BTreeNode[T], leftHeight, rightHeight int) {
	if n == nil {
		return nil, nil, 0, 0
	}
	i := tt.findKey(n, pivot)
	if n.children == nil {
		if i > 0 {
			left = &BTreeNode[T]{keys: append([]T(nil), n.keys[:i]...), size: i}
			leftHeight = 1
		}
		if i < len(n.keys) {
			right = &BTreeNode[T]{keys: append([]T(nil), n.keys[i:]...), size: len(n.keys) - i}
			rightHeight = 1
		}
		return left, right, leftHeight, rightHeight
	}

	childHeight := height - 1
	left, right, leftHeight, rightHeight = tt.splitNode(n.children[i], pivot, childHeight)
	for j := i - 1; j >= 0; j-- {
		left, leftHeight = tt.join3(n.children[j], childHeight, n.keys[j], left, leftHeight)
	}
	for j := i + 1; j < len(n.children); j++ {
		right, rightHeight = tt.join3(right, rightHeight, n.keys[j-1], n.children[j], childHeight)
	}
	return left, right, leftHeight, rightHeight
}

// join3 concatenates left, median, and right. Empty inputs have height zero;
// every other height is the number of nodes on a root-to-leaf path.
func (tt *BTree[T]) join3(left *BTreeNode[T], leftHeight int, median T, right *BTreeNode[T], rightHeight int) (*BTreeNode[T], int) {
	if left == nil && right == nil {
		return &BTreeNode[T]{keys: []T{median}, size: 1}, 1
	}
	if leftHeight == rightHeight {
		merged, rightPart, medianUp, split := tt.combineNodes(left, median, right)
		if !split {
			return merged, leftHeight
		}
		root := &BTreeNode[T]{keys: []T{medianUp}, children: []*BTreeNode[T]{merged, rightPart}}
		recountSize(root)
		return root, leftHeight + 1
	}
	if leftHeight > rightHeight {
		return tt.joinTaller(left, leftHeight, right, rightHeight, median, true)
	}
	return tt.joinTaller(right, rightHeight, left, leftHeight, median, false)
}

func (tt *BTree[T]) joinTaller(taller *BTreeNode[T], tallerHeight int, shorter *BTreeNode[T], shorterHeight int, median T, tallerIsLeft bool) (*BTreeNode[T], int) {
	path := make([]*BTreeNode[T], 0, tallerHeight-shorterHeight)
	current := taller
	currentHeight := tallerHeight
	for currentHeight > shorterHeight+1 {
		path = append(path, current)
		current = current.children[tt.spineIndex(current, tallerIsLeft)]
		currentHeight--
	}

	var seam *BTreeNode[T]
	if shorterHeight == 0 {
		seam = current
	} else {
		path = append(path, current)
		seam = current.children[tt.spineIndex(current, tallerIsLeft)]
	}

	var merged, rightPart *BTreeNode[T]
	var medianUp T
	var split bool
	if tallerIsLeft {
		merged, rightPart, medianUp, split = tt.combineNodes(seam, median, shorter)
	} else {
		merged, rightPart, medianUp, split = tt.combineNodes(shorter, median, seam)
	}
	if len(path) == 0 {
		if !split {
			return merged, tallerHeight
		}
		root := &BTreeNode[T]{keys: []T{medianUp}, children: []*BTreeNode[T]{merged, rightPart}}
		recountSize(root)
		return root, tallerHeight + 1
	}

	parent := path[len(path)-1]
	attachJoinResult(parent, tt.spineIndex(parent, tallerIsLeft), merged, rightPart, medianUp, split)
	for i := len(path) - 1; i >= 0; i-- {
		current = path[i]
		if len(current.keys) >= tt.order {
			rightPart, medianUp = splitJoinOverflow(current, tt.order)
			if i == 0 {
				root := &BTreeNode[T]{keys: []T{medianUp}, children: []*BTreeNode[T]{current, rightPart}}
				recountSize(root)
				return root, tallerHeight + 1
			}
			parent = path[i-1]
			attachJoinResult(parent, tt.spineIndex(parent, tallerIsLeft), current, rightPart, medianUp, true)
			continue
		}
		recountSize(current)
	}
	return path[0], tallerHeight
}

func (tt *BTree[T]) spineIndex(n *BTreeNode[T], rightSpine bool) int {
	if rightSpine {
		return len(n.children) - 1
	}
	return 0
}

func attachJoinResult[T any](parent *BTreeNode[T], index int, left, right *BTreeNode[T], median T, split bool) {
	if !split {
		parent.children[index] = left
		return
	}
	var zero T
	parent.keys = append(parent.keys, zero)
	copy(parent.keys[index+1:], parent.keys[index:])
	parent.keys[index] = median
	parent.children = append(parent.children, nil)
	copy(parent.children[index+2:], parent.children[index+1:])
	parent.children[index] = left
	parent.children[index+1] = right
}

func (tt *BTree[T]) combineNodes(left *BTreeNode[T], median T, right *BTreeNode[T]) (merged, rightPart *BTreeNode[T], medianUp T, split bool) {
	keyCount := 1
	if left != nil {
		keyCount += len(left.keys)
	}
	if right != nil {
		keyCount += len(right.keys)
	}
	keys := make([]T, 0, keyCount)
	if left != nil {
		keys = append(keys, left.keys...)
	}
	keys = append(keys, median)
	if right != nil {
		keys = append(keys, right.keys...)
	}
	var children []*BTreeNode[T]
	if (left != nil && left.children != nil) || (right != nil && right.children != nil) {
		if left != nil {
			children = append(children, left.children...)
		}
		if right != nil {
			children = append(children, right.children...)
		}
	}
	if len(keys) < tt.order {
		merged = &BTreeNode[T]{keys: keys, children: children}
		recountSize(merged)
		return merged, nil, medianUp, false
	}

	mid := len(keys) / 2
	medianUp = keys[mid]
	merged = &BTreeNode[T]{keys: append([]T(nil), keys[:mid]...)}
	rightPart = &BTreeNode[T]{keys: append([]T(nil), keys[mid+1:]...)}
	if children != nil {
		merged.children = append([]*BTreeNode[T](nil), children[:mid+1]...)
		rightPart.children = append([]*BTreeNode[T](nil), children[mid+1:]...)
	}
	recountSize(merged)
	recountSize(rightPart)
	return merged, rightPart, medianUp, true
}

func splitJoinOverflow[T any](n *BTreeNode[T], order int) (right *BTreeNode[T], median T) {
	mid := order / 2
	median = n.keys[mid]
	right = &BTreeNode[T]{keys: append([]T(nil), n.keys[mid+1:]...)}
	if n.children != nil {
		right.children = append([]*BTreeNode[T](nil), n.children[mid+1:]...)
		n.children = n.children[:mid+1]
	}
	n.keys = n.keys[:mid]
	recountSize(n)
	recountSize(right)
	return right, median
}

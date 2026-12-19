/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package b_tree

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"testing"
)

type splitJoinInt int

func compareSplitJoinInt(a, b splitJoinInt) int { return cmp.Compare(a, b) }

func makeSplitJoinTree(order int, values []splitJoinInt) *BTree[splitJoinInt] {
	tree := NewBTree[splitJoinInt](order)
	for _, value := range values {
		tree.Insert(value)
	}
	return tree
}

func sequentialSplitJoinValues(n int) []splitJoinInt {
	values := make([]splitJoinInt, n)
	for i := range values {
		values[i] = splitJoinInt(i)
	}
	return values
}

func requireSplitJoinTree(t *testing.T, tree *BTree[splitJoinInt], want []splitJoinInt) {
	t.Helper()
	checkBTreeInvariants(t, tree)
	if got := tree.Len(); got != len(want) {
		t.Fatalf("Len() = %d, want %d", got, len(want))
	}
	gotValues := make([]splitJoinInt, 0, len(want))
	for _, value := range tree.All() {
		gotValues = append(gotValues, value)
	}
	for i, expected := range want {
		if gotValues[i] != expected {
			t.Fatalf("value %d = %v, want %v", i, gotValues[i], expected)
		}
	}
}

func requireEmptySplitJoinTree(t *testing.T, tree *BTree[splitJoinInt]) {
	t.Helper()
	if tree.root != nil || tree.Len() != 0 || !tree.IsEmpty() {
		t.Fatalf("consumed tree is not empty: root=%p len=%d", tree.root, tree.Len())
	}
}

func TestSplitJoinExhaustiveSmall(t *testing.T) {
	for order := 3; order <= 7; order++ {
		for n := 0; n <= 31; n++ {
			values := sequentialSplitJoinValues(n)
			shuffled := append([]splitJoinInt(nil), values...)
			rand.New(rand.NewSource(int64(order*100+n))).Shuffle(len(shuffled), func(i, j int) {
				shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
			})
			for pivot := -1; pivot <= n; pivot++ {
				splitCount := min(max(pivot, 0), n)
				tree := makeSplitJoinTree(order, shuffled)
				left, right, err := tree.Split(splitJoinInt(pivot))
				if err != nil {
					t.Fatalf("order=%d n=%d pivot=%d Split: %v", order, n, pivot, err)
				}
				requireEmptySplitJoinTree(t, tree)
				if left.Len() != splitCount || right.Len() != n-splitCount {
					t.Fatalf("order=%d n=%d pivot=%d lengths = (%d, %d), want (%d, %d)", order, n, pivot, left.Len(), right.Len(), splitCount, n-splitCount)
				}
				requireSplitJoinTree(t, left, values[:splitCount])
				requireSplitJoinTree(t, right, values[splitCount:])

				joined, err := Join(left, right)
				if err != nil {
					t.Fatalf("order=%d n=%d pivot=%d Join: %v", order, n, pivot, err)
				}
				requireEmptySplitJoinTree(t, left)
				requireEmptySplitJoinTree(t, right)
				requireSplitJoinTree(t, joined, values)
			}
		}
	}
}

func TestSplitJoinRandomizedRoundTrips(t *testing.T) {
	rng := rand.New(rand.NewSource(20261218))
	for trial := 0; trial < 400; trial++ {
		order := 3 + rng.Intn(14)
		n := 1 + rng.Intn(800)
		values := sequentialSplitJoinValues(n)
		shuffled := append([]splitJoinInt(nil), values...)
		rng.Shuffle(n, func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		pivot := rng.Intn(n+2) - 1
		splitCount := min(max(pivot, 0), n)
		tree := makeSplitJoinTree(order, shuffled)
		left, right, err := tree.Split(splitJoinInt(pivot))
		if err != nil {
			t.Fatalf("trial %d Split: %v", trial, err)
		}
		if left.Len() != splitCount || right.Len() != n-splitCount {
			t.Fatalf("trial=%d order=%d n=%d pivot=%d lengths = (%d, %d), want (%d, %d)", trial, order, n, pivot, left.Len(), right.Len(), splitCount, n-splitCount)
		}
		requireSplitJoinTree(t, left, values[:splitCount])
		requireSplitJoinTree(t, right, values[splitCount:])
		joined, err := Join(left, right)
		if err != nil {
			t.Fatalf("trial %d Join: %v", trial, err)
		}
		requireSplitJoinTree(t, joined, values)
	}
}

func TestSplitJoinDeepAndUnequalHeights(t *testing.T) {
	for _, order := range []int{3, 4, 5, 16} {
		values := sequentialSplitJoinValues(4095)
		for _, pivot := range []int{-1, 0, 1, 17, 511, 2047, 3000, 4093, 4094, 4095} {
			tree := makeSplitJoinTree(order, values)
			left, right, err := tree.Split(splitJoinInt(pivot))
			if err != nil {
				t.Fatal(err)
			}
			if leftHeight, rightHeight := nodeHeight(left.root), nodeHeight(right.root); leftHeight > 1 && rightHeight > 1 && leftHeight == rightHeight && pivot != 2047 {
				t.Logf("order=%d pivot=%d produced equal heights %d", order, pivot, leftHeight)
			}
			joined, err := Join(left, right)
			if err != nil {
				t.Fatalf("order=%d pivot=%d: %v", order, pivot, err)
			}
			requireSplitJoinTree(t, joined, values)
		}
	}
}

func TestJoinValidationLeavesInputsUnchanged(t *testing.T) {
	valid := makeSplitJoinTree(4, []splitJoinInt{1, 2})
	var zero BTree[splitJoinInt]
	if _, _, err := zero.Split(1); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("zero Split error = %v, want ErrUninitialized", err)
	}
	var nilTree *BTree[splitJoinInt]
	if _, _, err := nilTree.Split(1); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("nil Split error = %v, want ErrUninitialized", err)
	}
	if _, err := Join[splitJoinInt](nil, valid); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("Join(nil, valid) error = %v, want ErrUninitialized", err)
	}
	if _, err := Join(&zero, valid); !errors.Is(err, ErrUninitialized) {
		t.Fatalf("Join(zero, valid) error = %v, want ErrUninitialized", err)
	}
	if _, err := Join(valid, valid); !errors.Is(err, ErrSameTree) {
		t.Fatalf("Join(valid, valid) error = %v, want ErrSameTree", err)
	}
	requireSplitJoinTree(t, valid, []splitJoinInt{1, 2})

	left := makeSplitJoinTree(3, []splitJoinInt{1, 2})
	right := makeSplitJoinTree(4, []splitJoinInt{3, 4})
	if _, err := Join(left, right); !errors.Is(err, ErrOrderMismatch) {
		t.Fatalf("Join order mismatch error = %v, want ErrOrderMismatch", err)
	}
	requireSplitJoinTree(t, left, []splitJoinInt{1, 2})
	requireSplitJoinTree(t, right, []splitJoinInt{3, 4})

	for _, test := range []struct {
		name        string
		left, right []splitJoinInt
	}{
		{name: "equal boundary", left: []splitJoinInt{1, 2}, right: []splitJoinInt{2, 3}},
		{name: "overlap", left: []splitJoinInt{1, 4}, right: []splitJoinInt{2, 5}},
		{name: "reversed", left: []splitJoinInt{7, 8}, right: []splitJoinInt{1, 2}},
	} {
		t.Run(test.name, func(t *testing.T) {
			left := makeSplitJoinTree(4, test.left)
			right := makeSplitJoinTree(4, test.right)
			if _, err := Join(left, right); !errors.Is(err, ErrOverlappingKeys) {
				t.Fatalf("Join error = %v, want ErrOverlappingKeys", err)
			}
			requireSplitJoinTree(t, left, test.left)
			requireSplitJoinTree(t, right, test.right)
		})
	}
}

func TestSplitJoinEmptyOperands(t *testing.T) {
	left := makeSplitJoinTree(5, nil)
	right := makeSplitJoinTree(5, []splitJoinInt{2, 4, 6})
	joined, err := Join(left, right)
	if err != nil {
		t.Fatal(err)
	}
	requireEmptySplitJoinTree(t, left)
	requireEmptySplitJoinTree(t, right)
	requireSplitJoinTree(t, joined, []splitJoinInt{2, 4, 6})

	left = joined
	right = makeSplitJoinTree(5, nil)
	joined, err = Join(left, right)
	if err != nil {
		t.Fatal(err)
	}
	requireSplitJoinTree(t, joined, []splitJoinInt{2, 4, 6})

	emptyLeft, emptyRight, err := makeSplitJoinTree(5, nil).Split(3)
	if err != nil {
		t.Fatal(err)
	}
	requireSplitJoinTree(t, emptyLeft, nil)
	requireSplitJoinTree(t, emptyRight, nil)
}

func TestSplitUsesComparisonOrder(t *testing.T) {
	reverse := func(a, b splitJoinInt) int { return cmp.Compare(b, a) }
	tree := NewBTreeFunc[splitJoinInt](5, reverse)
	for value := range splitJoinInt(10) {
		tree.Insert(value)
	}
	left, right, err := tree.Split(5)
	if err != nil {
		t.Fatal(err)
	}
	requireSplitJoinTree(t, left, []splitJoinInt{9, 8, 7, 6})
	requireSplitJoinTree(t, right, []splitJoinInt{5, 4, 3, 2, 1, 0})
	joined, err := Join(left, right)
	if err != nil {
		t.Fatal(err)
	}
	requireSplitJoinTree(t, joined, []splitJoinInt{9, 8, 7, 6, 5, 4, 3, 2, 1, 0})
}

func TestSplitJoinReuseUntouchedNodes(t *testing.T) {
	tree := makeSplitJoinTree(5, sequentialSplitJoinValues(1023))
	oldNodes := make(map[*BTreeNode[splitJoinInt]]bool)
	var collect func(*BTreeNode[splitJoinInt])
	collect = func(n *BTreeNode[splitJoinInt]) {
		if n == nil {
			return
		}
		oldNodes[n] = true
		for _, child := range n.children {
			collect(child)
		}
	}
	collect(tree.root)
	left, right, err := tree.Split(511)
	if err != nil {
		t.Fatal(err)
	}
	reused := 0
	for _, root := range []*BTreeNode[splitJoinInt]{left.root, right.root} {
		var count func(*BTreeNode[splitJoinInt])
		count = func(n *BTreeNode[splitJoinInt]) {
			if n == nil {
				return
			}
			if oldNodes[n] {
				reused++
			}
			for _, child := range n.children {
				count(child)
			}
		}
		count(root)
	}
	if reused == 0 {
		t.Fatal("Split rebuilt every node instead of reusing untouched subtrees")
	}
	joined, err := Join(left, right)
	if err != nil {
		t.Fatal(err)
	}
	if !oldNodes[joined.root] {
		t.Log("Join allocated a new root; descendant reuse is checked after Split")
	}
}

func TestSplitJoinSearchAndJSON(t *testing.T) {
	values := sequentialSplitJoinValues(32)
	tree := makeSplitJoinTree(5, values)
	left, right, err := tree.Split(15)
	if err != nil {
		t.Fatal(err)
	}
	for _, tree := range []*BTree[splitJoinInt]{left, right} {
		encoded, err := json.Marshal(tree)
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(tree.Slice())
		if err != nil {
			t.Fatal(err)
		}
		if string(encoded) != string(want) {
			t.Fatalf("JSON = %s, want %s", encoded, want)
		}
	}
	for _, value := range values {
		_, inLeft := left.Search(value)
		_, inRight := right.Search(value)
		if inLeft == inRight {
			t.Fatalf("value %d membership: left=%v right=%v", value, inLeft, inRight)
		}
	}
	joined, err := Join(left, right)
	if err != nil {
		t.Fatal(err)
	}
	requireSplitJoinTree(t, joined, values)
}

func TestSplitJoinConcurrentIndependentTrees(t *testing.T) {
	values := sequentialSplitJoinValues(511)
	const workers = 12
	results := make(chan *BTree[splitJoinInt], workers)
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tree := makeSplitJoinTree(6, values)
			left, right, err := tree.Split(255)
			if err != nil {
				errs <- err
				return
			}
			joined, err := Join(left, right)
			if err != nil {
				errs <- err
				return
			}
			results <- joined
		}()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	for tree := range results {
		requireSplitJoinTree(t, tree, values)
	}
}

func BenchmarkSplitJoinRoundTrip(b *testing.B) {
	for _, n := range []int{1024, 16384} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			tree := makeSplitJoinTree(32, sequentialSplitJoinValues(n))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				left, right, err := tree.Split(splitJoinInt(n / 2))
				if err != nil {
					b.Fatal(err)
				}
				tree, err = Join(left, right)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

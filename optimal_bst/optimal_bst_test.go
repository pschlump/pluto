package optimal_bst_test

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"sync"
	"testing"

	"github.com/pschlump/pluto/optimal_bst"
)

func TestOptimalBSTHandComputed(t *testing.T) {
	empty, err := optimal_bst.BuildOrdered([]int{}, []float64{}, []float64{7})
	if err != nil {
		t.Fatal(err)
	}
	if empty.Len() != 0 || empty.Root() != nil || empty.ExpectedCost() != 7 {
		t.Fatalf("unexpected empty result: %#v", empty)
	}
	if _, ok := empty.RootIndex(0, 0); ok {
		t.Fatal("empty interval has a root")
	}

	single, err := optimal_bst.BuildOrdered([]string{"a"}, []float64{3}, []float64{2, 4})
	if err != nil {
		t.Fatal(err)
	}
	if single.ExpectedCost() != 9 || single.Root().Index() != 0 {
		t.Fatalf("single cost=%v root=%v", single.ExpectedCost(), single.Root())
	}

	balanced, err := optimal_bst.BuildOrdered([]string{"a", "b", "c"}, []float64{1, 1, 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if balanced.ExpectedCost() != 5 || balanced.Root().Key() != "b" {
		t.Fatalf("balanced cost=%v root=%v", balanced.ExpectedCost(), balanced.Root())
	}

	skewed, err := optimal_bst.BuildOrdered([]int{10, 20, 30}, []float64{1, 1, 100}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if skewed.ExpectedCost() != 105 || skewed.Root().Key() != 30 || skewed.Root().Left() == nil {
		t.Fatalf("skewed cost=%v root=%v", skewed.ExpectedCost(), skewed.Root())
	}

	tie, err := optimal_bst.BuildOrdered([]int{1, 2}, []float64{1, 1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if tie.Root().Index() != 0 {
		t.Fatalf("equal-cost roots did not choose lowest index: %d", tie.Root().Index())
	}

	gapsOnly, err := optimal_bst.BuildOrdered([]int{1, 2, 3}, []float64{0, 0, 0}, []float64{0, 0, 0, 100})
	if err != nil {
		t.Fatal(err)
	}
	if gapsOnly.ExpectedCost() != 100 || gapsOnly.Root().Key() != 3 {
		t.Fatalf("unsuccessful-only cost=%v root=%v", gapsOnly.ExpectedCost(), gapsOnly.Root())
	}
}

func TestOptimalBSTValidation(t *testing.T) {
	tests := []struct {
		name    string
		keys    []int
		p, q    []float64
		compare func(int, int) int
		want    error
	}{
		{name: "nil compare", keys: []int{1}, p: []float64{1}, want: optimal_bst.ErrNilCompare},
		{name: "successful length", keys: []int{1}, p: nil, want: optimal_bst.ErrWeightLength},
		{name: "unsuccessful length", keys: []int{1}, p: []float64{1}, q: []float64{1}, want: optimal_bst.ErrWeightLength},
		{name: "negative successful", keys: []int{1}, p: []float64{-1}, want: optimal_bst.ErrInvalidWeight},
		{name: "NaN successful", keys: []int{1}, p: []float64{math.NaN()}, want: optimal_bst.ErrInvalidWeight},
		{name: "infinite gap", keys: []int{1}, p: []float64{1}, q: []float64{0, math.Inf(1)}, want: optimal_bst.ErrInvalidWeight},
		{name: "negative gap", keys: []int{1}, p: []float64{1}, q: []float64{-1, 0}, want: optimal_bst.ErrInvalidWeight},
		{name: "descending", keys: []int{2, 1}, p: []float64{1, 1}, compare: cmp.Compare[int], want: optimal_bst.ErrUnorderedKeys},
		{name: "duplicate", keys: []int{1, 1}, p: []float64{1, 1}, compare: cmp.Compare[int], want: optimal_bst.ErrUnorderedKeys},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			compare := test.compare
			if compare == nil && test.want != optimal_bst.ErrNilCompare {
				compare = cmp.Compare[int]
			}
			_, err := optimal_bst.Build(test.keys, test.p, test.q, compare)
			if !errors.Is(err, test.want) {
				t.Fatalf("error=%v, want %v", err, test.want)
			}
		})
	}
	var nilResult *optimal_bst.Result[int]
	if _, err := nilResult.BinaryTree(cmp.Compare[int]); !errors.Is(err, optimal_bst.ErrNilResult) {
		t.Fatalf("nil result error: %v", err)
	}
	if _, err := tieResult(t).BinaryTree(nil); !errors.Is(err, optimal_bst.ErrNilCompare) {
		t.Fatalf("nil adapter comparator error: %v", err)
	}
}

func tieResult(t *testing.T) *optimal_bst.Result[int] {
	t.Helper()
	result, err := optimal_bst.BuildOrdered([]int{1}, []float64{1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

type bruteNode struct {
	index       int
	left, right *bruteNode
}

func enumerateTrees(i, j int) []*bruteNode {
	if i == j {
		return []*bruteNode{nil}
	}
	var result []*bruteNode
	for root := i; root < j; root++ {
		for _, left := range enumerateTrees(i, root) {
			for _, right := range enumerateTrees(root+1, j) {
				result = append(result, &bruteNode{index: root, left: left, right: right})
			}
		}
	}
	return result
}

func bruteCost(tree *bruteNode, depth int, successful, gaps []float64) float64 {
	if tree == nil {
		return 0
	}
	return successful[tree.index]*float64(depth+1) +
		bruteCost(tree.left, depth+1, successful, gaps) +
		bruteCost(tree.right, depth+1, successful, gaps)
}

func bruteGapCost(tree *bruteNode, depth int, gaps []float64, gap *int) float64 {
	if tree == nil {
		cost := gaps[*gap] * float64(depth)
		*gap++
		return cost
	}
	return bruteGapCost(tree.left, depth+1, gaps, gap) + bruteGapCost(tree.right, depth+1, gaps, gap)
}

func reconstructedCost(node *optimal_bst.Node[int], i, j, depth int, successful, gaps []float64) (float64, error) {
	if node == nil {
		if i != j {
			return 0, fmt.Errorf("nonempty interval [%d,%d) has null root", i, j)
		}
		return gaps[i] * float64(depth), nil
	}
	root := node.Index()
	if root < i || root >= j {
		return 0, fmt.Errorf("root %d outside interval [%d,%d)", root, i, j)
	}
	left, err := reconstructedCost(node.Left(), i, root, depth+1, successful, gaps)
	if err != nil {
		return 0, err
	}
	right, err := reconstructedCost(node.Right(), root+1, j, depth+1, successful, gaps)
	if err != nil {
		return 0, err
	}
	return successful[root]*float64(depth+1) + left + right, nil
}

func TestOptimalBSTRandomizedAgainstAllTrees(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 180; trial++ {
		n := 1 + rng.Intn(6)
		keys := make([]int, n)
		successful := make([]float64, n)
		gaps := make([]float64, n+1)
		for i := range keys {
			keys[i] = i * 2
			successful[i] = float64(rng.Intn(10))
		}
		for i := range gaps {
			if trial%3 != 0 {
				gaps[i] = float64(rng.Intn(10))
			}
		}
		result, err := optimal_bst.BuildOrdered(keys, successful, gaps)
		if err != nil {
			t.Fatal(err)
		}
		best := math.Inf(1)
		for _, tree := range enumerateTrees(0, n) {
			gap := 0
			cost := bruteCost(tree, 0, successful, gaps) + bruteGapCost(tree, 0, gaps, &gap)
			if gap != n+1 {
				t.Fatalf("visited %d gaps, want %d", gap, n+1)
			}
			if cost < best {
				best = cost
			}
		}
		if math.Abs(result.ExpectedCost()-best) > 1e-9*(1+best) {
			t.Fatalf("trial %d n=%d cost=%v, exhaustive=%v", trial, n, result.ExpectedCost(), best)
		}
		actual, err := reconstructedCost(result.Root(), 0, n, 0, successful, gaps)
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if math.Abs(actual-best) > 1e-9*(1+best) {
			t.Fatalf("trial %d reconstructed cost=%v, want %v", trial, actual, best)
		}
		for i := 0; i < n; i++ {
			for j := i + 1; j <= n; j++ {
				root, ok := result.RootIndex(i, j)
				if !ok || root < i || root >= j {
					t.Fatalf("invalid root choice [%d,%d): %d, %v", i, j, root, ok)
				}
			}
		}
	}
}

func TestOptimalBSTCopiesKeysAndBuildsDeterministically(t *testing.T) {
	keys := []string{"a", "b", "c"}
	first, err := optimal_bst.BuildOrdered(keys, []float64{1, 1, 1}, []float64{1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	keys[1] = "changed"
	if first.Root().Key() != "b" {
		t.Fatalf("keys were aliased: %q", first.Root().Key())
	}
	second, err := optimal_bst.BuildOrdered([]string{"a", "b", "c"}, []float64{1, 1, 1}, []float64{1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		for j := i + 1; j <= 3; j++ {
			a, _ := first.RootIndex(i, j)
			b, _ := second.RootIndex(i, j)
			if a != b {
				t.Fatalf("root mismatch [%d,%d): %d != %d", i, j, a, b)
			}
		}
	}
}

func TestOptimalBSTBinaryTreeAdapter(t *testing.T) {
	result, err := optimal_bst.BuildOrdered([]int{1, 2, 3, 4, 5, 6, 7}, []float64{4, 2, 8, 1, 9, 3, 5}, []float64{2, 1, 4, 3, 7, 2, 5, 1})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := result.BinaryTree(cmp.Compare[int])
	if err != nil {
		t.Fatal(err)
	}
	var want, got []int
	var preorder func(*optimal_bst.Node[int])
	preorder = func(node *optimal_bst.Node[int]) {
		if node != nil {
			want = append(want, node.Key())
			preorder(node.Left())
			preorder(node.Right())
		}
	}
	preorder(result.Root())
	tree.WalkPreOrder(func(_, _ int, key int) bool {
		got = append(got, key)
		return true
	})
	if !reflect.DeepEqual(got, want) || tree.Len() != result.Len() {
		t.Fatalf("adapter preorder=%v, want %v; len=%d", got, want, tree.Len())
	}
}

func TestOptimalBSTConcurrentIndependentBuilds(t *testing.T) {
	keys := []int{1, 2, 3, 4, 5}
	p := []float64{4, 2, 8, 1, 9}
	q := []float64{2, 1, 4, 3, 7, 2}
	want, err := optimal_bst.BuildOrdered(keys, p, q)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 12; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for iteration := 0; iteration < 20; iteration++ {
				got, err := optimal_bst.BuildOrdered(keys, p, q)
				if err != nil {
					t.Error(err)
					return
				}
				if got.ExpectedCost() != want.ExpectedCost() || got.Root().Index() != want.Root().Index() {
					t.Errorf("cost/root=%v/%d, want %v/%d", got.ExpectedCost(), got.Root().Index(), want.ExpectedCost(), want.Root().Index())
					return
				}
			}
		}()
	}
	wg.Wait()
}

func BenchmarkOptimalBST(b *testing.B) {
	for _, n := range []int{32, 128} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			keys := make([]int, n)
			p := make([]float64, n)
			q := make([]float64, n+1)
			rng := rand.New(rand.NewSource(int64(n)))
			for i := range keys {
				keys[i] = i
				p[i] = rng.Float64()
			}
			for i := range q {
				q[i] = rng.Float64()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := optimal_bst.BuildOrdered(keys, p, q); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

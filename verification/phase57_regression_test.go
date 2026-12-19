package verification_test

import (
	"cmp"
	"math/rand"
	"slices"
	"sort"
	"testing"

	"github.com/pschlump/pluto/b_tree"
)

func phase57Values(tree *b_tree.BTree[int]) []int {
	var values []int
	for _, value := range tree.All() {
		values = append(values, value)
	}
	return values
}

func phase57CheckTree(t *testing.T, tree *b_tree.BTree[int], want []int) {
	t.Helper()
	if got := phase57Values(tree); !slices.Equal(got, want) {
		t.Fatalf("values got %v want %v", got, want)
	}
	if tree.Len() != len(want) {
		t.Fatalf("length got %d want %d", tree.Len(), len(want))
	}
	for _, value := range want {
		got, ok := tree.Search(value)
		if !ok || got != value {
			t.Fatalf("Search(%d) = %d, %v", value, got, ok)
		}
	}
}

func TestPhase57SplitJoinDifferentialRoundTrips(t *testing.T) {
	rng := rand.New(rand.NewSource(57))
	for trial := 0; trial < 250; trial++ {
		order := 3 + rng.Intn(10)
		n := rng.Intn(251)
		values := make([]int, n)
		for i := range values {
			values[i] = 2 * i
		}
		rng.Shuffle(n, func(i, j int) { values[i], values[j] = values[j], values[i] })
		tree := b_tree.NewBTreeFunc[int](order, cmp.Compare[int])
		tree.InsertSlice(values)
		sorted := append([]int(nil), values...)
		sort.Ints(sorted)
		pivot := -3 + rng.Intn(2*n+7)
		cut := sort.SearchInts(sorted, pivot)
		left, right, err := tree.Split(pivot)
		if err != nil {
			t.Fatalf("trial=%d order=%d n=%d pivot=%d: %v", trial, order, n, pivot, err)
		}
		phase57CheckTree(t, left, sorted[:cut])
		phase57CheckTree(t, right, sorted[cut:])
		if tree.Len() != 0 || len(phase57Values(tree)) != 0 {
			t.Fatal("Split did not consume its input")
		}
		joined, err := b_tree.Join(left, right)
		if err != nil {
			t.Fatalf("join trial=%d: %v", trial, err)
		}
		phase57CheckTree(t, joined, sorted)
		if left.Len() != 0 || right.Len() != 0 {
			t.Fatal("Join did not consume both inputs")
		}
	}
}

func TestPhase57SplitJoinDescendingComparator(t *testing.T) {
	values := make([]int, 180)
	for i := range values {
		values[i] = i
	}
	reverse := func(a, b int) int { return cmp.Compare(b, a) }
	for _, pivot := range []int{-1, 0, 1, 47, 89, 178, 179, 200} {
		tree := b_tree.NewBTreeFunc[int](5, reverse)
		tree.InsertSlice(values)
		left, right, err := tree.Split(pivot)
		if err != nil {
			t.Fatal(err)
		}
		ordered := append([]int(nil), values...)
		slices.Reverse(ordered)
		cut := sort.Search(len(ordered), func(i int) bool { return ordered[i] <= pivot })
		wantLeft := append([]int(nil), ordered[:cut]...)
		wantRight := append([]int(nil), ordered[cut:]...)
		phase57CheckTree(t, left, wantLeft)
		phase57CheckTree(t, right, wantRight)
		joined, err := b_tree.Join(left, right)
		if err != nil {
			t.Fatal(err)
		}
		want := append([]int(nil), values...)
		slices.Reverse(want)
		phase57CheckTree(t, joined, want)
	}
}

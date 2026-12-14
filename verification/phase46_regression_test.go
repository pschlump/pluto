package verification

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/bk_tree"
	"github.com/pschlump/pluto/minhash"
)

func phase46Signature(t *testing.T, value string) *minhash.Signature {
	t.Helper()
	builder, err := minhash.New(32, 42)
	if err != nil {
		t.Fatal(err)
	}
	builder.AddString(value)
	return builder.Freeze()
}

func TestPhase46PruningOrderAndSnapshot(t *testing.T) {
	metric := func(a, b int) int {
		if a < b {
			return b - a
		}
		return a - b
	}
	tree := bk_tree.New[int](metric)
	for _, value := range []int{0, 2, 4, 1} {
		if !tree.Add(value) {
			t.Fatalf("insert %d", value)
		}
	}
	if tree.Add(0) || tree.Len() != 4 {
		t.Fatal("distance-zero duplicate changed the tree")
	}
	got := slices.Collect(tree.Search(1, 1))
	want := []bk_tree.Match[int]{{Value: 1, Distance: 0}, {Value: 0, Distance: 1}, {Value: 2, Distance: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("matches=%v want=%v", got, want)
	}
	snapshot := tree.All()
	tree.Add(-1)
	if got := slices.Collect(snapshot); !reflect.DeepEqual(got, []int{0, 2, 4, 1}) {
		t.Fatalf("snapshot changed: %v", got)
	}
}

func TestPhase46SignatureAndLSHState(t *testing.T) {
	builder, err := minhash.New(32, 42)
	if err != nil {
		t.Fatal(err)
	}
	builder.AddString("first")
	frozen := builder.Freeze()
	before := frozen.Values()
	builder.AddString("second")
	if !reflect.DeepEqual(before, frozen.Values()) {
		t.Fatal("Freeze aliases its builder")
	}
	index, err := minhash.NewLSH[string](4, 8, 42)
	if err != nil {
		t.Fatal(err)
	}
	old := phase46Signature(t, "old")
	shared := phase46Signature(t, "shared")
	if err := index.Add("second", old); err != nil {
		t.Fatal(err)
	}
	if err := index.Add("first", shared); err != nil {
		t.Fatal(err)
	}
	if err := index.Add("second", shared); err != nil {
		t.Fatal(err)
	}
	candidates, err := index.Candidates(shared)
	if err != nil || !reflect.DeepEqual(candidates, []string{"second", "first"}) {
		t.Fatalf("replacement/order candidates=%v err=%v", candidates, err)
	}
	candidates, err = index.Candidates(old)
	if err != nil || len(candidates) != 0 {
		t.Fatalf("stale replacement candidates=%v err=%v", candidates, err)
	}
	if !index.Remove("first") {
		t.Fatal("remove failed")
	}
	candidates, err = index.Candidates(shared)
	if err != nil || !reflect.DeepEqual(candidates, []string{"second"}) {
		t.Fatalf("remove candidates=%v err=%v", candidates, err)
	}
}

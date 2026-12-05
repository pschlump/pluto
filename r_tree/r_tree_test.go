package r_tree

import (
	"errors"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pschlump/pluto/g_lib"
)

func TestInsertOverlapDeleteAndInvariants(t *testing.T) {
	tree := New[string]()
	entries := []Entry[string]{
		{Bounds: g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 2, Ymax: 2}, Value: "a"},
		{Bounds: g_lib.RectHV{Xmin: 2, Ymin: 2, Xmax: 4, Ymax: 4}, Value: "b"},
		{Bounds: g_lib.RectHV{Xmin: 20, Ymin: 20, Xmax: 21, Ymax: 21}, Value: "c"},
	}
	for _, entry := range entries {
		if err := tree.Insert(entry.Bounds, entry.Value); err != nil {
			t.Fatal(err)
		}
	}
	query := g_lib.RectHV{Xmin: 2, Ymin: 2, Xmax: 3, Ymax: 3}
	var got []string
	for _, value := range tree.Overlaps(query) {
		got = append(got, value)
	}
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("overlap=%v", got)
	}
	if !tree.Delete(entries[0].Bounds, "a") || tree.Delete(entries[0].Bounds, "a") || tree.Len() != 2 {
		t.Fatal("delete")
	}
	leafDepth := -1
	if got := validate(tree.root, true, 0, &leafDepth); got != tree.Len() {
		t.Fatalf("validate=%d len=%d", got, tree.Len())
	}
}

func TestValidationDuplicatesAndCustomEquality(t *testing.T) {
	var zero Tree[string]
	if err := zero.Insert(g_lib.RectHV{}, "x"); !errors.Is(err, ErrUninitialized) {
		t.Fatal("zero write")
	}
	tree := New[string]()
	for _, bounds := range []g_lib.RectHV{
		{Xmin: 2, Xmax: 1, Ymax: 1},
		{Xmin: math.NaN(), Xmax: 1, Ymax: 1},
		{Xmin: math.Inf(-1), Xmax: 1, Ymax: 1},
	} {
		if err := tree.Insert(bounds, "x"); !errors.Is(err, ErrInvalidBounds) {
			t.Fatal("invalid bounds")
		}
	}
	bounds := g_lib.RectHV{Xmax: 1, Ymax: 1}
	tree.Insert(bounds, "same")
	tree.Insert(bounds, "same")
	if tree.Len() != 2 || !tree.Delete(bounds, "same") || tree.Len() != 1 {
		t.Fatal("duplicates")
	}
	custom := NewFunc[string](func(a, b string) bool { return strings.EqualFold(a, b) })
	custom.Insert(bounds, "Go")
	if !custom.Delete(bounds, "go") {
		t.Fatal("custom equality")
	}
}

func TestDifferentialModelWithDeletionRebuilds(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	tree := New[int]()
	var model []Entry[int]
	for index := 0; index < 600; index++ {
		x, y := rng.Float64()*100, rng.Float64()*100
		bounds := g_lib.RectHV{Xmin: x, Ymin: y, Xmax: x + rng.Float64()*3, Ymax: y + rng.Float64()*3}
		entry := Entry[int]{Bounds: bounds, Value: index}
		if err := tree.Insert(bounds, index); err != nil {
			t.Fatal(err)
		}
		model = append(model, entry)
		if index%25 == 0 {
			leafDepth := -1
			if got := validate(tree.root, true, 0, &leafDepth); got != tree.Len() {
				t.Fatalf("insert %d validate=%d len=%d", index, got, tree.Len())
			}
		}
	}
	for trial := 0; trial < 200; trial++ {
		x, y := rng.Float64()*100, rng.Float64()*100
		query := g_lib.RectHV{Xmin: x, Ymin: y, Xmax: x + rng.Float64()*20, Ymax: y + rng.Float64()*20}
		var got, want []int
		for _, value := range tree.Overlaps(query) {
			got = append(got, value)
		}
		for _, entry := range model {
			if entry.Bounds.Intersects(query) {
				want = append(want, entry.Value)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("query %d got %d matches want %d", trial, len(got), len(want))
		}
	}
	for len(model) > 350 {
		index := rng.IntN(len(model))
		entry := model[index]
		if !tree.Delete(entry.Bounds, entry.Value) {
			t.Fatalf("delete %d", entry.Value)
		}
		model = slices.Delete(model, index, index+1)
		if len(model)%25 == 0 {
			leafDepth := -1
			if got := validate(tree.root, true, 0, &leafDepth); got != tree.Len() {
				t.Fatalf("delete validate=%d len=%d", got, tree.Len())
			}
		}
	}
	if len(slices.Collect(tree.All())) != tree.Len() {
		t.Fatal("All count")
	}
	tree.Clear()
	if !tree.IsEmpty() || tree.root != nil {
		t.Fatal("clear")
	}
}

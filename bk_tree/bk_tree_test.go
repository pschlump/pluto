package bk_tree_test

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pschlump/pluto/bk_tree"
	"github.com/pschlump/pluto/edit_distance"
)

func TestKnownSearchAndDuplicates(t *testing.T) {
	tree := bk_tree.New[string](edit_distance.Runes)
	for _, word := range []string{"kitten", "sitting", "sitten", "mitten", "kitchen"} {
		if !tree.Add(word) || tree.Add(word) {
			t.Fatal("insertion or duplicate")
		}
	}
	got := slices.Collect(tree.Search("kitcen", 2))
	if len(got) == 0 || got[0].Distance != 1 {
		t.Fatalf("matches=%v", got)
	}
	if tree.Len() != 5 || tree.IsEmpty() {
		t.Fatal("count")
	}
	all := slices.Collect(tree.All())
	if !reflect.DeepEqual(all, []string{"kitten", "sitting", "sitten", "mitten", "kitchen"}) {
		t.Fatalf("all=%v", all)
	}
	if len(slices.Collect(tree.Search("anything", -1))) != 0 {
		t.Fatal("negative radius")
	}
	var zero bk_tree.Tree[string]
	if !zero.IsEmpty() || len(slices.Collect(zero.Search("x", 1))) != 0 {
		t.Fatal("zero reads")
	}
}

func TestDifferentialBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	alphabet := []rune("abcé")
	tree := bk_tree.New[string](edit_distance.Runes)
	var values []string
	for range 200 {
		var word strings.Builder
		for range rng.IntN(10) {
			word.WriteRune(alphabet[rng.IntN(len(alphabet))])
		}
		value := word.String()
		if tree.Add(value) {
			values = append(values, value)
		}
	}
	for trial := 0; trial < 100; trial++ {
		query := values[rng.IntN(len(values))]
		radius := rng.IntN(5)
		got := slices.Collect(tree.Search(query, radius))
		var want []bk_tree.Match[string]
		for _, value := range values {
			distance := edit_distance.Runes(query, value)
			if distance <= radius {
				want = append(want, bk_tree.Match[string]{Value: value, Distance: distance})
			}
		}
		slices.SortStableFunc(want, func(a, b bk_tree.Match[string]) int { return a.Distance - b.Distance })
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("query=%q radius=%d got=%v want=%v", query, radius, got, want)
		}
	}
}

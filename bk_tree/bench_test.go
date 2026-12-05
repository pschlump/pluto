package bk_tree_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/pschlump/pluto/bk_tree"
	"github.com/pschlump/pluto/edit_distance"
)

func BenchmarkSearch(b *testing.B) {
	tree := bk_tree.New[string](edit_distance.Runes)
	for index := range 2000 {
		tree.Add(fmt.Sprintf("word-%04d", index))
	}
	b.ResetTimer()
	for b.Loop() {
		if len(slices.Collect(tree.Search("word-1999", 1))) == 0 {
			b.Fatal("no match")
		}
	}
}

func BenchmarkLinearSearch(b *testing.B) {
	values := make([]string, 2000)
	for index := range values {
		values[index] = fmt.Sprintf("word-%04d", index)
	}
	b.ResetTimer()
	for b.Loop() {
		matches := 0
		for _, value := range values {
			if edit_distance.Runes("word-1999", value) <= 1 {
				matches++
			}
		}
		if matches == 0 {
			b.Fatal("no match")
		}
	}
}

package r_tree

import (
	"testing"

	"github.com/pschlump/pluto/g_lib"
)

func benchmarkTree(b *testing.B) *Tree[int] {
	b.Helper()
	tree := New[int]()
	for index := 0; index < 5000; index++ {
		x, y := float64(index%100), float64(index/100)
		if err := tree.Insert(g_lib.RectHV{Xmin: x, Ymin: y, Xmax: x + .2, Ymax: y + .2}, index); err != nil {
			b.Fatal(err)
		}
	}
	return tree
}

func BenchmarkOverlaps(b *testing.B) {
	tree := benchmarkTree(b)
	query := g_lib.RectHV{Xmin: 20, Ymin: 20, Xmax: 21, Ymax: 21}
	b.ResetTimer()
	for b.Loop() {
		for range tree.Overlaps(query) {
		}
	}
}

func BenchmarkLinearOverlaps(b *testing.B) {
	tree := benchmarkTree(b)
	entries := collectEntries(tree)
	query := g_lib.RectHV{Xmin: 20, Ymin: 20, Xmax: 21, Ymax: 21}
	b.ResetTimer()
	for b.Loop() {
		for _, entry := range entries {
			if entry.Bounds.Intersects(query) {
			}
		}
	}
}

func BenchmarkOverlappingWorstCase(b *testing.B) {
	tree := New[int]()
	bounds := g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 100, Ymax: 100}
	for index := range 1000 {
		tree.Insert(bounds, index)
	}
	b.ResetTimer()
	for b.Loop() {
		for range tree.Overlaps(bounds) {
		}
	}
}

func collectEntries(tree *Tree[int]) []Entry[int] {
	var entries []Entry[int]
	for entry := range tree.All() {
		entries = append(entries, entry)
	}
	return entries
}

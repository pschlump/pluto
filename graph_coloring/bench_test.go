/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package graph_coloring

import (
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/graph"
)

func newTestRandom(seed int64) *rand.Rand {
	return rand.New(rand.NewSource(seed))
}

func benchmarkGraph() *graph.Graph {
	rng := newTestRandom(7002)
	g := graph.NewGraph(512)
	for range 2048 {
		v, w := rng.Intn(512), rng.Intn(512)
		if v != w {
			g.AddEdge(v, w)
		}
	}
	return g
}

func BenchmarkGreedy(b *testing.B) {
	g := benchmarkGraph()
	b.ResetTimer()
	for b.Loop() {
		_, err := Greedy(g)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLargestDegreeFirst(b *testing.B) {
	g := benchmarkGraph()
	b.ResetTimer()
	for b.Loop() {
		_, err := LargestDegreeFirst(g)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDSATUR(b *testing.B) {
	g := benchmarkGraph()
	b.ResetTimer()
	for b.Loop() {
		_, err := DSATUR(g)
		if err != nil {
			b.Fatal(err)
		}
	}
}

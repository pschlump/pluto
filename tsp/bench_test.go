package tsp_test

import (
	"context"
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/tsp"
)

func BenchmarkImprove(b *testing.B) {
	for _, n := range []int{32, 128} {
		matrix := benchmarkPoints(n)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for b.Loop() {
				if _, err := matrix.Improve(0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkExact(b *testing.B) {
	matrix := benchmarkPoints(9)
	b.ResetTimer()
	for b.Loop() {
		if _, err := matrix.Exact(context.Background()); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkPoints(n int) *tsp.Matrix {
	rng := rand.New(rand.NewPCG(uint64(n), 18))
	points := make([]g_lib.Point2D, n)
	for i := range points {
		points[i] = g_lib.Point2D{X: rng.Float64() * 1000, Y: rng.Float64() * 1000}
	}
	matrix, err := tsp.FromPoints(points)
	if err != nil {
		panic(err)
	}
	return matrix
}

package lcs_subsequence_test

import (
	"fmt"
	"math/rand/v2"
	"testing"

	lcs "github.com/pschlump/pluto/lcs_subsequence"
)

func BenchmarkLength(b *testing.B) {
	for _, size := range []int{100, 1000, 4000} {
		a, values := benchmarkInputs(size)
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = lcs.Length(a, values)
			}
		})
	}
}

func BenchmarkSubsequence(b *testing.B) {
	for _, size := range []int{100, 1000, 4000} {
		a, values := benchmarkInputs(size)
		b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = lcs.Subsequence(a, values)
			}
		})
	}
}

func benchmarkInputs(size int) ([]int, []int) {
	rng := rand.New(rand.NewPCG(uint64(size), 5))
	return randomSlice(rng, size, 32), randomSlice(rng, size, 32)
}

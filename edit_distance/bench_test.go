package edit_distance_test

import (
	"testing"

	"github.com/pschlump/pluto/edit_distance"
)

func BenchmarkRunes(benchmark *testing.B) {
	a, b := "the quick brown fox jumps over the lazy dog", "the quick brown cat jumps over a lazy dog"
	for benchmark.Loop() {
		if edit_distance.Runes(a, b) == 0 {
			benchmark.Fatal("unexpected equality")
		}
	}
}

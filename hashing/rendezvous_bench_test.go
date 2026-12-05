package hashing_test

import (
	"testing"

	"github.com/pschlump/pluto/hashing"
)

func BenchmarkRendezvousString(b *testing.B) {
	nodes := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	for b.Loop() {
		if hashing.RendezvousString("user:42", nodes, hashing.Murmur3_128()) < 0 {
			b.Fatal("no node")
		}
	}
}

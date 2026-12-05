package hashing_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/pschlump/pluto/hashing"
)

func TestRendezvousVectorsAndFraming(t *testing.T) {
	nodes := []string{"cache-a.example", "cache-b.example", "cache-c.example"}
	for _, key := range []string{"user:42", "", "a\x00b", "世界"} {
		first := hashing.RendezvousString(key, nodes, hashing.Murmur3_128())
		second := hashing.RendezvousString(key, slices.Clone(nodes), hashing.Murmur3_128())
		if first != second || first < 0 || first >= len(nodes) {
			t.Fatalf("unstable assignment %q: %d/%d", key, first, second)
		}
	}
	if hashing.RendezvousString("x", nil, hashing.Murmur3_128()) != -1 {
		t.Fatal("empty nodes")
	}
	bytesIndex := hashing.Rendezvous([]byte("user:42"), [][]byte{[]byte("cache-a.example"), []byte("cache-b.example"), []byte("cache-c.example")}, hashing.Murmur3_128())
	if bytesIndex != hashing.RendezvousString("user:42", nodes, hashing.Murmur3_128()) {
		t.Fatal("string and bytes variants differ")
	}
}

func TestRendezvousOrderAndMinimalRemap(t *testing.T) {
	nodes := []string{"a", "b", "c", "d"}
	rng := rand.New(rand.NewPCG(42, 99))
	keys := make([]string, 1000)
	before := make([]int, len(keys))
	for index := range keys {
		keys[index] = fmt.Sprintf("key-%d", index)
		before[index] = hashing.RendezvousString(keys[index], nodes, hashing.Murmur3_128())
		reversed := []string{"d", "c", "b", "a"}
		selected := hashing.RendezvousString(keys[index], reversed, hashing.Murmur3_128())
		if reversed[selected] != nodes[before[index]] {
			t.Fatal("input order changed assignment")
		}
	}
	removed := []string{"a", "b", "c"}
	for index, key := range keys {
		after := hashing.RendezvousString(key, removed, hashing.Murmur3_128())
		if before[index] != 3 && before[index] != after {
			t.Fatal("unrelated key remapped after removal")
		}
	}
	duplicate := []string{"a", "a", "b"}
	for range 100 {
		key := fmt.Sprintf("key-%d", rng.Int())
		index := hashing.RendezvousString(key, duplicate, hashing.Murmur3_128())
		if index < 0 || index == 1 || index > 2 {
			t.Fatal("later duplicate selected")
		}
	}
}

func TestRendezvousDistribution(t *testing.T) {
	nodes := []string{"a", "b", "c"}
	counts := make([]int, len(nodes))
	for index := range 9000 {
		counts[hashing.RendezvousString(fmt.Sprintf("key-%d", index), nodes, hashing.Murmur3_128())]++
	}
	for _, count := range counts {
		if count < 2400 || count > 3600 {
			t.Fatalf("poor distribution: %v", counts)
		}
	}
}

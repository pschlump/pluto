package minhash_test

import (
	"fmt"
	"testing"

	"github.com/pschlump/pluto/minhash"
)

func BenchmarkBuildSignature(b *testing.B) {
	for b.Loop() {
		builder, _ := minhash.New(128, 42)
		for index := range 100 {
			builder.AddString(fmt.Sprintf("shingle-%d", index))
		}
		_ = builder.Freeze()
	}
}

func BenchmarkLSHCandidates(b *testing.B) {
	index, _ := minhash.NewLSH[int](16, 8, 42)
	var signature *minhash.Signature
	for id := range 1000 {
		builder, _ := minhash.New(128, 42)
		for n := 0; n < 20; n++ {
			builder.AddString(fmt.Sprintf("value-%d", id+n))
		}
		signature = builder.Freeze()
		if err := index.Add(id, signature); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := index.Candidates(signature); err != nil {
			b.Fatal(err)
		}
	}
}

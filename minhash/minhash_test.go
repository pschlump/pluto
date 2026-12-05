package minhash_test

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/pschlump/pluto/minhash"
)

func signatureFor(t *testing.T, size int, seed uint64, values ...string) *minhash.Signature {
	t.Helper()
	builder, err := minhash.New(size, seed)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range values {
		builder.AddString(value)
	}
	return builder.Freeze()
}

func TestJaccardAgainstExactFamilies(t *testing.T) {
	for _, size := range []int{64, 256, 1024} {
		left := make([]string, 1000)
		right := make([]string, 1000)
		union := make(map[string]struct{})
		intersection := 0
		for index := range left {
			left[index] = fmt.Sprintf("value-%d", index)
			right[index] = fmt.Sprintf("value-%d", index)
			if index >= 100 {
				right[index] = fmt.Sprintf("other-%d", index)
			}
		}
		for _, value := range left {
			union[value] = struct{}{}
		}
		for _, value := range right {
			union[value] = struct{}{}
			if slices.Contains(left, value) {
				intersection++
			}
		}
		exact := float64(intersection) / float64(len(union))
		estimate, err := signatureFor(t, size, 42, left...).Jaccard(signatureFor(t, size, 42, right...))
		if err != nil {
			t.Fatal(err)
		}
		tolerance := .06 * math.Sqrt(256/float64(size))
		if math.Abs(estimate-exact) > tolerance {
			t.Fatalf("size=%d estimate=%g exact=%g tolerance=%g", size, estimate, exact, tolerance)
		}
	}
}

func TestEmptyCompatibilityAndDefensiveCopies(t *testing.T) {
	empty := signatureFor(t, 64, 42)
	otherEmpty := signatureFor(t, 64, 42)
	nonempty := signatureFor(t, 64, 42, "x")
	if got, err := empty.Jaccard(otherEmpty); err != nil || got != 1 {
		t.Fatal("empty-empty", got, err)
	}
	if got, err := empty.Jaccard(nonempty); err != nil || got != 0 {
		t.Fatal("empty-nonempty", got, err)
	}
	if _, err := empty.Jaccard(signatureFor(t, 64, 43)); !errors.Is(err, minhash.ErrIncompatible) {
		t.Fatal("seed mismatch")
	}
	if _, err := empty.Jaccard(signatureFor(t, 32, 42)); !errors.Is(err, minhash.ErrIncompatible) {
		t.Fatal("size mismatch")
	}
	values := nonempty.Values()
	values[0]++
	if values[0] == nonempty.Values()[0] {
		t.Fatal("Values aliases signature")
	}
	if _, err := minhash.New(0, 0); !errors.Is(err, minhash.ErrInvalidSize) {
		t.Fatal("invalid size")
	}
}

func TestLSHCandidatesReplacementAndRemove(t *testing.T) {
	index, err := minhash.NewLSH[string](16, 16, 42)
	if err != nil {
		t.Fatal(err)
	}
	base := make([]string, 1000)
	for index := range base {
		base[index] = fmt.Sprintf("value-%d", index)
	}
	signatures := make([]*minhash.Signature, 20)
	for n := range signatures {
		values := slices.Clone(base)
		for position := 0; position < 20; position++ {
			values[n*20+position] = fmt.Sprintf("changed-%d-%d", n, position)
		}
		signatures[n] = signatureFor(t, 256, 42, values...)
		if err := index.Add(fmt.Sprintf("doc-%02d", n), signatures[n]); err != nil {
			t.Fatal(err)
		}
	}
	query := signatureFor(t, 256, 42, base...)
	candidates, err := index.Candidates(query)
	if err != nil || len(candidates) != 20 {
		t.Fatalf("candidate recall=%d err=%v", len(candidates), err)
	}
	if !slices.IsSorted(candidates) || candidates[0] != "doc-00" {
		t.Fatalf("candidate order=%v", candidates)
	}
	if err := index.Add("doc-00", signatureFor(t, 256, 42, "unrelated")); err != nil {
		t.Fatal(err)
	}
	if !index.Remove("doc-00") || index.Remove("doc-00") || index.Len() != 19 {
		t.Fatal("remove")
	}
	if _, found := index.Get("doc-00"); found {
		t.Fatal("Get removed")
	}
	if err := index.Add("bad", signatureFor(t, 128, 42)); !errors.Is(err, minhash.ErrIncompatible) {
		t.Fatal("incompatible signature")
	}
}

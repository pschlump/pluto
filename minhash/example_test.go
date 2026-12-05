package minhash_test

import (
	"fmt"
	"slices"

	"github.com/pschlump/pluto/minhash"
)

func Example() {
	left, _ := minhash.New(256, 42)
	right, _ := minhash.New(256, 42)
	for _, shingle := range []string{"go generics", "generic data", "data structures"} {
		left.AddString(shingle)
	}
	for _, shingle := range []string{"generic data", "data structures", "structures in go"} {
		right.AddString(shingle)
	}
	leftSignature, rightSignature := left.Freeze(), right.Freeze()
	estimate, err := leftSignature.Jaccard(rightSignature)
	fmt.Println(err == nil, estimate > .1 && estimate < .7)
	// Output:
	// true true
}

func ExampleLSH_Candidates() {
	index, _ := minhash.NewLSH[string](16, 16, 42)
	builder, _ := minhash.New(256, 42)
	for _, shingle := range []string{"a b", "b c", "c d"} {
		builder.AddString(shingle)
	}
	signature := builder.Freeze()
	if err := index.Add("document", signature); err != nil {
		panic(err)
	}
	candidates, err := index.Candidates(signature)
	fmt.Println(err == nil, slices.Contains(candidates, "document"))
	// Output:
	// true true
}

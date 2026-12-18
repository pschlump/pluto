package lcs_subsequence_test

import (
	"fmt"

	lcs "github.com/pschlump/pluto/lcs_subsequence"
)

func ExampleLength() {
	a := []rune("AGGTAB")
	b := []rune("GXTXAYB")
	fmt.Println(lcs.Length(a, b))
	// Output: 4
}

func ExampleSubsequence() {
	a := []rune("AGGTAB")
	b := []rune("GXTXAYB")
	fmt.Println(string(lcs.Subsequence(a, b)))
	// Output: GTAB
}

func ExampleSubsequenceFunc() {
	type item struct {
		key  int
		name string
	}
	a := []item{{1, "first"}, {2, "second"}, {3, "third"}}
	b := []item{{0, "other"}, {1, "one"}, {3, "three"}}
	equal := func(a, b item) bool { return a.key == b.key }
	fmt.Println(lcs.SubsequenceFunc(a, b, equal))
	// Output: [{1 first} {3 third}]
}

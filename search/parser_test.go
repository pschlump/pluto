/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func parserFixture(t *testing.T) *Index[int] {
	t.Helper()
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Text("body", "quick brown fox", false), Keyword("category", "go", false), Keyword("code", "a", false), Float64("rating", -1, false)}},
		{ID: 2, Fields: []Field{Text("body", "fast car", false), Keyword("category", "go", false), Keyword("code", "b", false), Float64("rating", 2, false)}},
		{ID: 3, Fields: []Field{Text("body", "quick red blue fox", false), Keyword("category", "java", false), Keyword("code", "c", false), Float64("rating", 4.5, false)}},
		{ID: 4, Fields: []Field{Text("body", "fast cart", false), Keyword("category", "java", false), Keyword("code", "d", false), Float64("rating", 5, false)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return index
}

func TestParseQueryEndToEnd(t *testing.T) {
	index := parserFixture(t)
	for _, test := range []struct {
		input string
		want  []int
	}{
		{input: "body:quick", want: []int{1, 3}},
		{input: "\"quick brown\"", want: []int{1}},
		{input: "quick AND brown", want: []int{1}},
		{input: "car OR quick", want: []int{1, 2, 3}},
		{input: "quick AND (brown OR car)", want: []int{1}},
		{input: "category:go", want: []int{1, 2}},
		{input: "body:car*", want: []int{2, 4}},
		{input: "body:car~1", want: []int{2, 4}},
		{input: "rating:[2 TO 4.5]", want: []int{2, 3}},
		{input: "rating:[2 TO 4.5}", want: []int{2}},
		{input: "rating:[-1 TO *]", want: []int{1, 2, 3, 4}},
		{input: "code:[a TO c}", want: []int{1, 2}},
		{input: "-quick", want: nil},
	} {
		t.Run(test.input, func(t *testing.T) {
			query, err := ParseQuery("body", test.input)
			if err != nil {
				t.Fatal(err)
			}
			hits, err := index.Search(query, 10)
			if err != nil {
				t.Fatal(err)
			}
			if got := sortedIDs(hits); !slices.Equal(got, test.want) {
				t.Fatalf("ParseQuery(%q) IDs = %v, want %v (query %#v)", test.input, got, test.want, query)
			}
		})
	}
}

func TestParseQueryBoostAndErrors(t *testing.T) {
	index := parserFixture(t)
	plain, err := ParseQuery("body", "car")
	if err != nil {
		t.Fatal(err)
	}
	boosted, err := ParseQuery("body", "car^2")
	if err != nil {
		t.Fatal(err)
	}
	plainHits, err := index.Search(plain, 10)
	if err != nil {
		t.Fatal(err)
	}
	boostedHits, err := index.Search(boosted, 10)
	if err != nil {
		t.Fatal(err)
	}
	if boostedHits[0].Score != 2*plainHits[0].Score {
		t.Fatalf("boosted score = %g, plain=%g", boostedHits[0].Score, plainHits[0].Score)
	}
	for _, input := range []string{
		"", "AND car", "car AND OR quick", "(quick", "quick)", "body:", "car~x", "car*~1",
		"rating:[1 TO]", "rating:[* TO z]", strings.Repeat("(", 65) + "car" + strings.Repeat(")", 65),
	} {
		if _, err := ParseQuery("body", input); !errors.Is(err, ErrInvalidQuery) {
			t.Errorf("ParseQuery(%q) error = %v", input, err)
		}
	}
}

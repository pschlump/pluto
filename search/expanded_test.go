/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"slices"
	"testing"

	"github.com/pschlump/pluto/analysis"
)

func expandedFixture(t *testing.T, maxExpansions int) *Index[int] {
	t.Helper()
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Text("body", "car card cart care cat dog", false), Text("phrase", "car cart", false), Keyword("code", "a1", false)}},
		{ID: 2, Fields: []Field{Text("body", "carbon carrot", false), Keyword("code", "b2", false)}},
		{ID: 3, Fields: []Field{Text("body", "café cafe", false), Keyword("code", "c3", false)}},
	}, Config{K1: 1.2, B: 0.75, MaxExpansions: maxExpansions})
	if err != nil {
		t.Fatal(err)
	}
	return index
}

func sortedIDs(hits []Hit[int]) []int {
	ids := hitIDs(hits)
	slices.Sort(ids)
	return ids
}

func TestDictionaryQueries(t *testing.T) {
	index := expandedFixture(t, 0)
	for _, test := range []struct {
		name  string
		query Query
		want  []int
	}{
		{name: "prefix", query: Prefix("body", "car"), want: []int{1, 2}},
		{name: "wildcard star", query: Wildcard("body", "car*"), want: []int{1, 2}},
		{name: "wildcard rune", query: Wildcard("body", "ca?e"), want: []int{1, 3}},
		{name: "regexp", query: Regexp("body", "car(rot|bon)"), want: []int{2}},
		{name: "fuzzy ASCII", query: Fuzzy("body", "cat", 1), want: []int{1}},
		{name: "fuzzy Unicode", query: Fuzzy("body", "café", 1), want: []int{3}},
		{name: "term range", query: TermRange("body", "car", "care", true, true), want: []int{1, 2}},
		{name: "term range exclusive", query: TermRange("body", "car", "care", false, false), want: []int{1, 2}},
		{name: "keyword prefix", query: Prefix("code", "b"), want: []int{2}},
		{name: "unknown", query: Prefix("missing", "car"), want: nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			hits, err := index.Search(test.query, 10)
			if err != nil {
				t.Fatal(err)
			}
			if got := sortedIDs(hits); !slices.Equal(got, test.want) {
				t.Fatalf("IDs = %v, want %v", got, test.want)
			}
		})
	}
}

func TestExpansionLimitsAndValidation(t *testing.T) {
	index := expandedFixture(t, 1)
	if _, err := index.Search(Prefix("body", "car"), 10); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("expansion limit error = %v", err)
	}
	index = expandedFixture(t, 0)
	for _, query := range []Query{
		Fuzzy("body", "cat", 3), Regexp("body", "("),
		TermRange("body", "z", "a", true, true), Prefix("code", ""),
	} {
		_, err := index.Search(query, 10)
		if query.kind == prefixQuery {
			if err != nil {
				t.Fatalf("empty prefix should match keyword dictionary: %v", err)
			}
			continue
		}
		if !errors.Is(err, ErrInvalidQuery) {
			t.Errorf("query %#v error = %v", query, err)
		}
	}
}

func TestMultiPhraseAndSynonymPhrase(t *testing.T) {
	index := expandedFixture(t, 0)
	query := MultiPhrase("phrase",
		PhrasePosition{Position: 0, Terms: []string{"car", "automobile"}},
		PhrasePosition{Position: 1, Terms: []string{"cart", "care"}},
	)
	hits, err := index.Search(query, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sortedIDs(hits), []int{1}; !slices.Equal(got, want) {
		t.Fatalf("multi-phrase = %v, want %v", got, want)
	}
	limited := expandedFixture(t, 2)
	if _, err := limited.Search(query, 10); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("multi-phrase expansion error = %v", err)
	}

	synonyms, err := analysis.SynonymFilter(map[string][][]string{"new york": {{"big", "apple"}}})
	if err != nil {
		t.Fatal(err)
	}
	pipeline := analysis.New(analysis.WhitespaceTokenizer, synonyms)
	synonymIndex, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Text("body", "new york", false)}},
		{ID: 2, Fields: []Field{Text("body", "new jersey", false)}},
	}, Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{"body": {AnalyzeTokens: pipeline.Analyze}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{"new york", "big apple"} {
		hits, err := synonymIndex.Search(Phrase("body", phrase), 10)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := hitIDs(hits), []int{1}; !slices.Equal(got, want) {
			t.Fatalf("Phrase(%q) = %v, want %v", phrase, got, want)
		}
	}
}

func TestScoreWrappersAndDisMax(t *testing.T) {
	index := expandedFixture(t, 0)
	car := Term("body", "car")
	cart := Term("body", "cart")
	base, _, err := index.Explain(1, car)
	if err != nil || !base.Matched {
		t.Fatalf("base explanation = %#v, %v", base, err)
	}
	hits, err := index.Search(ConstantScore(car, 2.5), 10)
	if err != nil || len(hits) != 1 || hits[0].Score != 2.5 {
		t.Fatalf("constant score = %v, %v", hits, err)
	}
	hits, err = index.Search(Boost(car, 2), 10)
	if err != nil || len(hits) != 1 || hits[0].Score != 2*base.Score {
		t.Fatalf("boost = %v, %v; base=%g", hits, err, base.Score)
	}
	maximum, err := index.Search(DisMax(0, car, cart), 10)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := index.Search(DisMax(1, car, cart), 10)
	if err != nil {
		t.Fatal(err)
	}
	cartExplanation, _, err := index.Explain(1, cart)
	if err != nil {
		t.Fatal(err)
	}
	if maximum[0].Score != max(base.Score, cartExplanation.Score) {
		t.Fatalf("dismax maximum = %g", maximum[0].Score)
	}
	if sum[0].Score != base.Score+cartExplanation.Score {
		t.Fatalf("dismax sum = %g", sum[0].Score)
	}
	explanation, found, err := index.Explain(1, Boost(car, 2))
	if err != nil || !found || len(explanation.Children) != 1 {
		t.Fatalf("wrapper explanation = %#v, %v, %v", explanation, found, err)
	}
}

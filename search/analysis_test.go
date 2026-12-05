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

func TestTokenAnalysisPositionsAndStemming(t *testing.T) {
	stopWords := analysis.New(analysis.WhitespaceTokenizer, analysis.LowerCaseFilter(), analysis.StopWordsFilter("the", "brown"))
	stemmer := analysis.New(analysis.WhitespaceTokenizer, analysis.LowerCaseFilter(), analysis.PorterStemmerFilter())
	index, err := New([]Document[string]{
		{ID: "phrase", Fields: []Field{Text("body", "the quick brown fox", false)}},
		{ID: "other", Fields: []Field{Text("body", "quick red blue fox", false)}},
		{ID: "stem", Fields: []Field{Text("stemmed", "motor", false)}},
	}, Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{
		"body": {AnalyzeTokens: stopWords.Analyze}, "stemmed": {AnalyzeTokens: stemmer.Analyze},
	}})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.Search(Phrase("body", "quick brown fox"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []string{"phrase"}; !slices.Equal(got, want) {
		t.Fatalf("position-gap phrase = %v, want %v", got, want)
	}
	hits, err = index.Search(Match("stemmed", "motoring"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []string{"stem"}; !slices.Equal(got, want) {
		t.Fatalf("stemmed match = %v, want %v", got, want)
	}
}

func TestSynonymAnalysisForMatch(t *testing.T) {
	synonyms, err := analysis.SynonymFilter(map[string][][]string{"car": {{"automobile"}}})
	if err != nil {
		t.Fatal(err)
	}
	pipeline := analysis.New(analysis.WhitespaceTokenizer, analysis.LowerCaseFilter(), synonyms)
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Text("body", "a fast car", false)}},
		{ID: 2, Fields: []Field{Text("body", "a fast bicycle", false)}},
	}, Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{"body": {AnalyzeTokens: pipeline.Analyze}}})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.Search(Match("body", "automobile"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []int{1}; !slices.Equal(got, want) {
		t.Fatalf("synonym match = %v, want %v", got, want)
	}
	hits, err = index.Search(Phrase("body", "car"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []int{1}; !slices.Equal(got, want) {
		t.Fatalf("synonym phrase = %v, want %v", got, want)
	}
}

func TestRejectsBothAnalyzerForms(t *testing.T) {
	_, err := New([]Document[int]{{ID: 1, Fields: []Field{Text("body", "text", false)}}}, Config{
		K1: 1.2, B: 0.75,
		Fields: map[string]FieldConfig{"body": {Analyze: func(string) []string { return nil }, AnalyzeTokens: analysis.Standard().Analyze}},
	})
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("dual analyzer error = %v", err)
	}
}

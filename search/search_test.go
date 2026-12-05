/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/bm25"
)

func fixtureDocuments() []Document[string] {
	return []Document[string]{
		{ID: "go", Fields: []Field{
			Text("title", "Go Search", true),
			Text("body", "Fast embedded search with ranked full text retrieval", true),
			Keyword("category", "go", true), Float64("rating", 4.5, true),
			Vector("embedding", []float64{1, 0}, true),
		}},
		{ID: "java", Fields: []Field{
			Text("title", "Lucene Search", true),
			Text("body", "Full text search in Java applications", true),
			Keyword("category", "java", true), Float64("rating", 4, true),
			Vector("embedding", []float64{0.9, 0.1}, true),
		}},
		{ID: "database", Fields: []Field{
			Text("title", "Database Indexes", true),
			Text("body", "B trees and bitmap indexes for structured data", true),
			Keyword("category", "database", true), Float64("rating", 3, true),
			Vector("embedding", []float64{0, 1}, true),
		}},
		{ID: "guide", Fields: []Field{
			Text("title", "Search Guide", true),
			Text("body", "Ranked retrieval with full text search and search examples", true),
			Keyword("category", "go", true), Float64("rating", 5, true),
			Vector("embedding", []float64{0.8, 0.2}, true),
		}},
	}
}

func newFixture(t *testing.T) *Index[string] {
	t.Helper()
	index, err := New(fixtureDocuments(), Config{
		K1: 1.2, B: 0.75,
		Fields: map[string]FieldConfig{"title": {Boost: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return index
}

func hitIDs[ID comparable](hits []Hit[ID]) []ID {
	ids := make([]ID, len(hits))
	for position, hit := range hits {
		ids[position] = hit.ID
	}
	return ids
}

func TestMatchTermAndStoredFields(t *testing.T) {
	index := newFixture(t)
	hits, err := index.Search(Match("body", "SEARCH search"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []string{"guide", "java", "go"}; !slices.Equal(got, want) {
		t.Fatalf("match IDs = %v, want %v", got, want)
	}
	hits, err = index.Search(Term("body", "SEARCH"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 0 {
		t.Fatalf("raw uppercase term unexpectedly matched: %v", hits)
	}
	hits, err = index.Search(Term("category", "go"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []string{"go", "guide"}; !slices.Equal(got, want) {
		t.Fatalf("keyword IDs = %v, want %v", got, want)
	}
	document, found := index.Document("go")
	if !found || document.ID != "go" || len(document.Fields) != 5 {
		t.Fatalf("stored document = %#v, found=%v", document, found)
	}
	for _, field := range document.Fields {
		if !field.Stored {
			t.Fatalf("unstored field returned: %#v", field)
		}
	}
	if _, found := index.Document("missing"); found {
		t.Fatal("unknown ID found")
	}
}

func TestFieldBoostChangesScore(t *testing.T) {
	index := newFixture(t)
	hits, err := index.Search(Boolean(
		MustClause(Term("category", "go")),
		ShouldClause(Match("title", "search")),
	), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []string{"go", "guide"}; !slices.Equal(got, want) {
		t.Fatalf("IDs = %v, want %v", got, want)
	}
	if hits[0].Score != hits[1].Score {
		t.Fatalf("equal title matches should tie before body clauses: %v", hits)
	}
	explanation, found, err := index.Explain("go", Match("title", "search"))
	if err != nil || !found || !explanation.Matched {
		t.Fatalf("Explain = %#v, found=%v, err=%v", explanation, found, err)
	}
	if len(explanation.Terms) != 1 || explanation.Terms[0].Boost != 2 || explanation.Score <= 0 {
		t.Fatalf("unexpected explanation: %#v", explanation)
	}
}

func TestBooleanSemantics(t *testing.T) {
	index := newFixture(t)
	tests := []struct {
		name  string
		query Query
		want  []string
	}{
		{name: "required filter and exclusion", query: Boolean(
			MustClause(Match("body", "full search")),
			FilterClause(Term("category", "go")),
			MustNotClause(Term("body", "examples")),
		), want: []string{"go"}},
		{name: "optional should with required", query: Boolean(
			MustClause(Term("category", "go")),
			ShouldClause(Term("body", "examples")),
		), want: []string{"guide", "go"}},
		{name: "should disjunction", query: Boolean(
			ShouldClause(Term("body", "java")),
			ShouldClause(Term("body", "bitmap")),
		), want: []string{"java", "database"}},
		{name: "minimum should", query: BooleanMinShould(2,
			ShouldClause(Term("body", "full")),
			ShouldClause(Term("body", "search")),
			ShouldClause(Term("body", "examples")),
		), want: []string{"guide", "java", "go"}},
		{name: "filter only", query: Boolean(
			FilterClause(NumberRange("rating", 4, 5, true, true)),
		), want: []string{"go", "java", "guide"}},
		{name: "pure negative", query: Boolean(
			MustNotClause(MatchAll()),
		), want: nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hits, err := index.Search(test.query, 10)
			if err != nil {
				t.Fatal(err)
			}
			if got := hitIDs(hits); !slices.Equal(got, test.want) {
				t.Fatalf("IDs = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPhraseAndRepeatedFields(t *testing.T) {
	documents := []Document[int]{
		{ID: 1, Fields: []Field{Text("body", "the quick brown fox", false)}},
		{ID: 2, Fields: []Field{Text("body", "quick red fox brown", false)}},
		{ID: 3, Fields: []Field{Text("body", "quick", false), Text("body", "brown", false)}},
		{ID: 4, Fields: []Field{Text("body", "very very quick", false)}},
		{ID: 5, Fields: []Field{Text("body", "very good very quick", false)}},
	}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		phrase string
		want   []int
	}{
		{phrase: "quick brown", want: []int{1}},
		{phrase: "brown quick", want: nil},
		{phrase: "very very", want: []int{4}},
		{phrase: "very quick", want: []int{4, 5}},
	} {
		hits, err := index.Search(Phrase("body", test.phrase), 10)
		if err != nil {
			t.Fatal(err)
		}
		if got := hitIDs(hits); !slices.Equal(got, test.want) {
			t.Errorf("Phrase(%q) = %v, want %v", test.phrase, got, test.want)
		}
	}
}

func TestNumberRangeBoundaries(t *testing.T) {
	index := newFixture(t)
	for _, test := range []struct {
		query Query
		want  []string
	}{
		{query: NumberRange("rating", 4, 4.5, true, true), want: []string{"go", "java"}},
		{query: NumberRange("rating", 4, 4.5, false, false), want: nil},
		{query: NumberRange("rating", 4, 4.5, true, false), want: []string{"java"}},
		{query: NumberRange("rating", 4, 4.5, false, true), want: []string{"go"}},
		{query: NumberRange("rating", 4.5, math.Inf(1), true, false), want: []string{"go", "guide"}},
	} {
		hits, err := index.Search(test.query, 10)
		if err != nil {
			t.Fatal(err)
		}
		if got := hitIDs(hits); !slices.Equal(got, test.want) {
			t.Errorf("range IDs = %v, want %v", got, test.want)
		}
	}
	if _, err := index.Search(NumberRange("rating", math.NaN(), 2, true, true), 10); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("NaN range error = %v", err)
	}
	if _, err := index.Search(NumberRange("title", 1, 2, true, true), 10); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("wrong field-kind error = %v", err)
	}
}

func TestBM25Differential(t *testing.T) {
	documents := fixtureDocuments()
	bmDocuments := make([]bm25.Document[string], len(documents))
	for position, document := range documents {
		bmDocuments[position] = bm25.Document[string]{ID: document.ID, Text: document.Fields[1].Text}
	}
	wantIndex, err := bm25.New(bmDocuments)
	if err != nil {
		t.Fatal(err)
	}
	index := newFixture(t)
	for _, query := range []string{"search", "full search", "retrieval missing", "search search"} {
		want := wantIndex.Search(query, 4)
		got, err := index.Search(Match("body", query), 4)
		if err != nil {
			t.Fatal(err)
		}
		wantIDs := make([]string, len(want))
		for position, hit := range want {
			wantIDs[position] = hit.ID
		}
		if !slices.Equal(hitIDs(got), wantIDs) {
			t.Errorf("query %q IDs = %v, want %v", query, hitIDs(got), wantIDs)
		}
		for position := range got {
			if math.Abs(got[position].Score-want[position].Score) > 1e-12 {
				t.Errorf("query %q hit %d score = %.15g, want %.15g", query, position, got[position].Score, want[position].Score)
			}
		}
	}
}

func TestVectorAndHybridSearch(t *testing.T) {
	index := newFixture(t)
	vectors, err := index.VectorSearch("embedding", []float64{1, 0}, 3, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 3 || vectors[0].ID != "go" || vectors[0].Distance != 0 {
		t.Fatalf("vector hits = %#v", vectors)
	}
	hybrid, err := index.Hybrid(HybridConfig{
		Lexical: Match("body", "bitmap"), VectorField: "embedding", Vector: []float64{1, 0},
		Candidates: 4,
	}, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(hybrid) != 4 || hybrid[0].ID != "database" {
		t.Fatalf("hybrid hits = %#v", hybrid)
	}
	if _, err := index.VectorSearch("body", []float64{1, 0}, 2, 0); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("wrong vector field error = %v", err)
	}
	if _, err := index.VectorSearch("missing", []float64{1, 0}, 2, 0); !errors.Is(err, ErrUnknownField) {
		t.Fatalf("unknown vector field error = %v", err)
	}
}

func TestInputAndResultVectorsAreCopied(t *testing.T) {
	vector := []float64{1, 2}
	index, err := New([]Document[int]{{ID: 1, Fields: []Field{Vector("v", vector, true)}}})
	if err != nil {
		t.Fatal(err)
	}
	vector[0] = 99
	hits, err := index.VectorSearch("v", []float64{1, 2}, 1, 0)
	if err != nil || len(hits) != 1 || hits[0].Distance != 0 {
		t.Fatalf("input was retained: hits=%v err=%v", hits, err)
	}
	document, _ := index.Document(1)
	document.Fields[0].Vector[0] = 100
	again, _ := index.Document(1)
	if again.Fields[0].Vector[0] != 1 {
		t.Fatalf("stored vector was not copied: %v", again.Fields[0].Vector)
	}
}

func TestValidationAndNilBehavior(t *testing.T) {
	if _, err := New([]Document[int]{{ID: 1}, {ID: 1}}); !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := New([]Document[int]{{ID: 1, Fields: []Field{Vector("v", []float64{1}, false), Vector("v", []float64{2}, false)}}}); !errors.Is(err, ErrInvalidField) {
		t.Fatalf("repeated vector error = %v", err)
	}
	if _, err := New([]Document[int]{{ID: 1, Fields: []Field{Text("f", "x", false), Float64("f", 1, false)}}}); !errors.Is(err, ErrInvalidField) {
		t.Fatalf("inconsistent field error = %v", err)
	}
	index := newFixture(t)
	if _, err := index.Search(Query{}, 10); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("zero query error = %v", err)
	}
	if _, err := index.Search(Boolean(), 10); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("empty Boolean error = %v", err)
	}
	var nilIndex *Index[string]
	if hits, err := nilIndex.Search(MatchAll(), 10); err != nil || hits != nil {
		t.Fatalf("nil Search = %v, %v", hits, err)
	}
	if count, err := nilIndex.Count(MatchAll()); err != nil || count != 0 {
		t.Fatalf("nil Count = %d, %v", count, err)
	}
	if index.Len() != 4 {
		t.Fatalf("Len = %d", index.Len())
	}
}

func TestStableTopKAndCount(t *testing.T) {
	index := newFixture(t)
	hits, err := index.Search(MatchAll(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []string{"go", "java"}; !slices.Equal(got, want) {
		t.Fatalf("stable top-k = %v, want %v", got, want)
	}
	count, err := index.Count(Boolean(MustClause(Match("body", "search"))))
	if err != nil || count != 3 {
		t.Fatalf("Count = %d, %v", count, err)
	}
	explanation, found, err := index.Explain("go", Boolean(MustClause(Term("body", "search")), FilterClause(Term("category", "go"))))
	if err != nil || !found || !explanation.Matched || len(explanation.Children) != 2 || explanation.Children[1].Occur != Filter {
		t.Fatalf("Boolean Explain = %#v, found=%v, err=%v", explanation, found, err)
	}
}

func TestConcurrentQueries(t *testing.T) {
	index := newFixture(t)
	var wait sync.WaitGroup
	errorsSeen := make(chan error, 16)
	for worker := 0; worker < 16; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				hits, err := index.Search(Match("body", "full search"), 3)
				if err != nil {
					errorsSeen <- err
					return
				}
				if len(hits) != 3 {
					errorsSeen <- fmt.Errorf("got %d hits", len(hits))
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errorsSeen)
	for err := range errorsSeen {
		t.Error(err)
	}
}

func TestDuplicateNumericValuesAndEmptyKeyword(t *testing.T) {
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Float64("rating", 2, false), Float64("rating", 4, false), Keyword("empty", "", false)}},
		{ID: 2, Fields: []Field{Float64("rating", 3, false)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.Search(NumberRange("rating", 0, 5, true, true), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []int{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("duplicate numeric IDs = %v, want %v", got, want)
	}
	hits, err = index.Search(Term("empty", ""), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := hitIDs(hits), []int{1}; !slices.Equal(got, want) {
		t.Fatalf("empty keyword IDs = %v, want %v", got, want)
	}
	for _, query := range []Query{Phrase("missing", "text"), Phrase("body", "")} {
		if hits, err := index.Search(query, 10); err != nil || len(hits) != 0 {
			t.Fatalf("empty phrase search = %v, %v", hits, err)
		}
	}
}

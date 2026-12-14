/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func resultsFixture(t testing.TB) *Index[int] {
	t.Helper()
	documents := []Document[int]{
		{ID: 1, Fields: []Field{Text("title", "Quick brown fox", true), Keyword("category", "go", true), Float64("rating", 2, true)}},
		{ID: 2, Fields: []Field{Text("title", "Quick red fox", true), Keyword("category", "java", true), Float64("rating", 5, true)}},
		{ID: 3, Fields: []Field{Text("title", "A fast car", true), Keyword("category", "go", true), Float64("rating", 3, true)}},
		{ID: 4, Fields: []Field{Text("title", "Quick brown dog", true), Keyword("category", "go", true), Float64("rating", 4, true)}},
		{ID: 5, Fields: []Field{Text("title", "No match", true), Keyword("category", "java", true)}},
	}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	return index
}

func resultIDs[ID comparable](results *SearchResults[ID]) []ID {
	ids := make([]ID, len(results.Hits))
	for position, hit := range results.Hits {
		ids[position] = hit.ID
	}
	return ids
}

func TestSearchWithPaginationProjectionFacetsAndHighlight(t *testing.T) {
	index := resultsFixture(t)
	results, err := index.SearchWith(context.Background(), SearchOptions[int]{
		Query: Match("title", "quick"), K: 2, Fields: []string{"title"},
		Facets:     []FacetRequest{{Field: "category"}},
		Highlights: []HighlightRequest{{Field: "title", PreTag: "<b>", PostTag: "</b>"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results.Total != 3 || results.Next == nil || results.Next.Position != 2 {
		t.Fatalf("page metadata = %#v", results)
	}
	if got, want := resultIDs(results), []int{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("first page = %v, want %v", got, want)
	}
	for _, hit := range results.Hits {
		if len(hit.Document.Fields) != 1 || hit.Document.Fields[0].Name != "title" {
			t.Fatalf("projection = %#v", hit.Document.Fields)
		}
		if len(hit.Highlights["title"]) != 1 || !strings.Contains(hit.Highlights["title"][0], "<b>Quick</b>") {
			t.Fatalf("highlight = %#v", hit.Highlights)
		}
	}
	facets := results.Facets["category"]
	if len(facets) != 2 || facets[0] != (FacetResult{Value: "go", Count: 2}) || facets[1] != (FacetResult{Value: "java", Count: 1}) {
		t.Fatalf("facets = %#v", facets)
	}
	page2, err := index.SearchWith(context.Background(), SearchOptions[int]{
		Query: Match("title", "quick"), K: 2, After: results.Next,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := resultIDs(page2), []int{4}; !slices.Equal(got, want) || page2.Next != nil {
		t.Fatalf("second page = %v, next=%v", got, page2.Next)
	}
	other := resultsFixture(t)
	if _, err := other.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), After: results.Next}); !errors.Is(err, ErrCursorMismatch) {
		t.Fatalf("cursor mismatch error = %v", err)
	}
}

func TestSearchWithSortMissingLastAndNumericFacets(t *testing.T) {
	index := resultsFixture(t)
	results, err := index.SearchWith(context.Background(), SearchOptions[int]{
		Query: MatchAll(), K: 5, Fields: []string{}, Sort: []SortField{{Field: "rating", Descending: true}},
		Facets: []FacetRequest{{Field: "rating"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := resultIDs(results), []int{2, 4, 3, 1, 5}; !slices.Equal(got, want) {
		t.Fatalf("sorted IDs = %v, want %v", got, want)
	}
	for _, hit := range results.Hits {
		if len(hit.Document.Fields) != 0 {
			t.Fatalf("empty projection returned fields: %#v", hit.Document.Fields)
		}
	}
	if len(results.Facets["rating"]) != 4 {
		t.Fatalf("numeric facets = %#v", results.Facets["rating"])
	}
}

type countingCollector struct{ count int }

func (c *countingCollector) Collect(_ context.Context, _ int, _ float64) error {
	c.count++
	return nil
}

func TestSearchWithCancellationLimitsAndCollector(t *testing.T) {
	index := resultsFixture(t)
	collector := &countingCollector{}
	results, err := index.SearchWith(context.Background(), SearchOptions[int]{
		Query: Match("title", "quick"), Collector: collector,
	})
	if err != nil || results.Total != 3 || collector.count != 3 {
		t.Fatalf("collector total = %#v, count=%d, err=%v", results, collector.count, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := index.SearchWith(ctx, SearchOptions[int]{Query: MatchAll()}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation error = %v", err)
	}
	if _, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: Match("title", "quick"), MaxMatches: 2}); !errors.Is(err, ErrResourceLimit) {
		t.Fatalf("match limit error = %v", err)
	}
}

func TestSearchWithBoundedRerankAndElimination(t *testing.T) {
	index := resultsFixture(t)
	results, err := index.SearchWith(context.Background(), SearchOptions[int]{
		Query: Match("title", "quick"), K: 3, Candidates: 2,
		Rerank: func(_ context.Context, hits []Hit[int]) ([]Hit[int], error) {
			return hits[1:2], nil
		},
		Facets: []FacetRequest{{Field: "category"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if results.Total != 3 {
		t.Fatalf("rerank changed total to %d", results.Total)
	}
	if got, want := resultIDs(results), []int{2, 4}; !slices.Equal(got, want) {
		t.Fatalf("reranked IDs = %v, want %v", got, want)
	}
	if results.Facets["category"][0].Count != 2 {
		t.Fatalf("rerank changed facets: %#v", results.Facets)
	}
}

func TestSearchWithValidation(t *testing.T) {
	index := resultsFixture(t)
	if _, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), Facets: []FacetRequest{{Field: "category"}, {Field: "category"}}}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("duplicate facet error = %v", err)
	}
	if _, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), Sort: []SortField{{Field: "missing"}}}); err != nil {
		t.Fatalf("missing sort field should behave as missing: %v", err)
	}
	vectorIndex, err := New([]Document[int]{{ID: 1, Fields: []Field{Vector("v", []float64{1}, true)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vectorIndex.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), Sort: []SortField{{Field: "v"}}}); !errors.Is(err, ErrInvalidField) {
		t.Fatalf("vector sort error = %v", err)
	}
}

func TestHighlightRequiresOffsetsForCustomLegacyAnalyzer(t *testing.T) {
	index, err := New([]Document[int]{{ID: 1, Fields: []Field{Text("title", "quick fox", true)}}}, Config{
		K1: 1.2, B: 0.75,
		Fields: map[string]FieldConfig{"title": {Analyze: func(text string) []string { return strings.Fields(text) }}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = index.SearchWith(context.Background(), SearchOptions[int]{
		Query: Match("title", "quick"), Highlights: []HighlightRequest{{Field: "title"}},
	})
	if !errors.Is(err, ErrInvalidField) {
		t.Fatalf("legacy highlight error = %v", err)
	}
}

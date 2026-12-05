/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestTermVectorMoreLikeThisAndSuggest(t *testing.T) {
	index := resultsFixture(t)
	vector, found, err := index.TermVector(1, "title")
	if err != nil || !found || len(vector) != 3 {
		t.Fatalf("TermVector = %#v, %v, %v", vector, found, err)
	}
	if vector[0].Term != "brown" || vector[0].Positions[0] != 1 {
		t.Fatalf("first vector entry = %#v", vector[0])
	}
	if vector[2].Term != "quick" || len(vector[2].Offsets) != 1 || vector[2].Offsets[0] != (TermOffset{Start: 0, End: 5}) {
		t.Fatalf("quick offsets = %#v", vector[2])
	}
	similar, err := index.MoreLikeThis(1, "title", 1)
	if err != nil || len(similar) != 1 || similar[0].ID != 2 {
		t.Fatalf("MoreLikeThis = %v, %v", similar, err)
	}
	suggestions, err := index.SuggestTerms("title", "quik", 1, 5)
	if err != nil || len(suggestions) != 1 || suggestions[0].Term != "quick" || suggestions[0].Distance != 1 {
		t.Fatalf("suggestions = %#v, %v", suggestions, err)
	}
	completions, err := index.Complete("title", "qu", 5)
	if err != nil || len(completions) != 1 || completions[0].DocumentFrequency != 3 {
		t.Fatalf("completions = %#v, %v", completions, err)
	}
}

func TestGrouping(t *testing.T) {
	index := resultsFixture(t)
	groups, err := index.GroupBy(MatchAll(), "category", 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || groups[0].Value != "go" || groups[0].Total != 3 || len(groups[0].Hits) != 1 || groups[1].Total != 2 {
		t.Fatalf("groups = %#v", groups)
	}
}

func joinDocuments() []Document[string] {
	return []Document[string]{
		{ID: "parent-a", Fields: []Field{Keyword("kind", "parent", true), Keyword("join", "a", true)}},
		{ID: "child-a", Fields: []Field{Keyword("kind", "child", true), Keyword("join", "a", true)}},
		{ID: "parent-b", Fields: []Field{Keyword("kind", "parent", true), Keyword("join", "b", true)}},
		{ID: "child-b", Fields: []Field{Keyword("kind", "child", true), Keyword("join", "b", true)}},
	}
}

func TestJoinsAndDocumentBlock(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.AddBlock(joinDocuments()); err != nil {
		t.Fatal(err)
	}
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	children, err := searcher.Index().JoinChildren(Term("kind", "parent"), "join", "join", 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sortedStringHits(children), []string{"child-a", "child-b"}; !slices.Equal(got, want) {
		t.Fatalf("JoinChildren = %v, want %v", got, want)
	}
	parents, err := searcher.Index().JoinParents(Term("kind", "child"), "join", "join", 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sortedStringHits(parents), []string{"parent-a", "parent-b"}; !slices.Equal(got, want) {
		t.Fatalf("JoinParents = %v, want %v", got, want)
	}
}

func TestSearchAfterKeyAndSortValidation(t *testing.T) {
	index := resultsFixture(t)
	sort := []SortField{{Field: "rating", Descending: true}}
	first, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), K: 2, Sort: sort})
	if err != nil || first.NextKey == nil || first.NextKey.ID != 4 {
		t.Fatalf("first page = %#v, %v", first, err)
	}
	second, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), K: 2, Sort: sort, AfterKey: first.NextKey})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := resultIDs(second), []int{3, 1}; !slices.Equal(got, want) {
		t.Fatalf("search-after IDs = %v, want %v", got, want)
	}
	if _, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), AfterKey: first.NextKey}); !errors.Is(err, ErrCursorMismatch) {
		t.Fatalf("sort mismatch error = %v", err)
	}
	missing := *first.NextKey
	missing.ID = 99
	if _, err := index.SearchWith(context.Background(), SearchOptions[int]{Query: MatchAll(), Sort: sort, AfterKey: &missing}); !errors.Is(err, ErrCursorMismatch) {
		t.Fatalf("missing ID error = %v", err)
	}
}

func TestQueryCacheInvalidationEvictionAndCopies(t *testing.T) {
	index := resultsFixture(t)
	cache := NewQueryCache[int](2)
	query := Match("title", "quick")
	first, err := index.SearchCached(cache, query, 2)
	if err != nil {
		t.Fatal(err)
	}
	first[0].ID = 99
	second, err := index.SearchCached(cache, query, 2)
	if err != nil || second[0].ID != 1 {
		t.Fatalf("cached copy = %v, %v", second, err)
	}
	if stats := cache.Stats(); stats.Hits != 1 || stats.Misses != 1 || stats.Entries != 1 {
		t.Fatalf("cache stats = %#v", stats)
	}
	index.SearchCached(cache, Match("title", "car"), 2)
	index.SearchCached(cache, Match("title", "match"), 2)
	if stats := cache.Stats(); stats.Entries != 2 {
		t.Fatalf("eviction stats = %#v", stats)
	}
	cache.InvalidateQuery(query)
	if stats := cache.Stats(); stats.Entries != 2 {
		t.Fatalf("quick should have been evicted already: %#v", stats)
	}
	cache.Invalidate()
	if stats := cache.Stats(); stats.Entries != 0 {
		t.Fatalf("invalidation stats = %#v", stats)
	}
	other := resultsFixture(t)
	other.SearchCached(cache, query, 2)
	if stats := cache.Stats(); stats.Misses != 4 {
		t.Fatalf("miss stats = %#v", stats)
	}
}

func TestQueryCacheConcurrentUse(t *testing.T) {
	index := resultsFixture(t)
	cache := NewQueryCache[int](8)
	var wait sync.WaitGroup
	for range 16 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for range 50 {
				if _, err := index.SearchCached(cache, Match("title", "quick"), 2); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wait.Wait()
}

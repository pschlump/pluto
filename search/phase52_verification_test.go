package search

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPhase52PureNegativeQueryMatchesNothing(t *testing.T) {
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Text("body", "go search", false)}},
		{ID: 2, Fields: []Field{Text("body", "database index", false)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.Search(Boolean(MustNotClause(Term("body", "search"))), 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("pure negative hits = %#v, %v", hits, err)
	}
}

func TestPhase52ThreeTermPhraseAndDeclaredLengthPartialWAL(t *testing.T) {
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Text("body", "quick brown fox", false)}},
		{ID: 2, Fields: []Field{Text("body", "quick red fox", false)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.Search(Phrase("body", "quick brown fox"), 10)
	if err != nil || !slices.Equal(hitIDs(hits), []int{1}) {
		t.Fatalf("three-term phrase = %#v, %v", hits, err)
	}
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("one", "durable")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	wal, err := os.OpenFile(filepath.Join(directory, "wal.log"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := wal.Write([]byte{0, 0, 0, 20, 0, 0, 0, 0})
	closeErr := wal.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatalf("append partial WAL: %v, %v", writeErr, closeErr)
	}
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPhase52StoredVectorOwnership(t *testing.T) {
	input := []float64{1, 2}
	documents := []Document[string]{{ID: "one", Fields: []Field{Vector("v", input, true)}}}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	input[0] = 99
	documents[0].Fields[0].Vector[1] = 88
	document, found := index.Document("one")
	if !found || !slices.Equal(document.Fields[0].Vector, []float64{1, 2}) {
		t.Fatalf("stored vector changed with input: %#v", document)
	}
	document.Fields[0].Vector[0] = 77
	again, _ := index.Document("one")
	if !slices.Equal(again.Fields[0].Vector, []float64{1, 2}) {
		t.Fatalf("stored vector changed through result: %#v", again)
	}
}

func TestPhase52CursorIsBoundToImmutableGeneration(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"one", "two"} {
		if _, err := writer.Add(liveDocument(id, "common text")); err != nil {
			t.Fatal(err)
		}
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	old := searcher.Index()
	first, err := old.SearchWith(context.Background(), SearchOptions[string]{Query: MatchAll(), K: 1})
	if err != nil || first.Next == nil || first.NextKey == nil {
		t.Fatalf("first page = %#v, %v", first, err)
	}
	if _, err := writer.Add(liveDocument("three", "common text")); err != nil {
		t.Fatal(err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	if _, err := searcher.SearchWith(context.Background(), SearchOptions[string]{Query: MatchAll(), K: 1, After: first.Next}); !errors.Is(err, ErrCursorMismatch) {
		t.Fatalf("stale offset cursor error = %v", err)
	}
	if _, err := searcher.SearchWith(context.Background(), SearchOptions[string]{Query: MatchAll(), K: 1, AfterKey: first.NextKey}); !errors.Is(err, ErrCursorMismatch) {
		t.Fatalf("stale key cursor error = %v", err)
	}
	second, err := old.SearchWith(context.Background(), SearchOptions[string]{Query: MatchAll(), K: 1, After: first.Next})
	if err != nil || len(second.Hits) != 1 || second.Hits[0].ID != "two" {
		t.Fatalf("old snapshot second page = %#v, %v", second, err)
	}
}

func TestPhase52FilteredVectorMatchesExactOracle(t *testing.T) {
	documents := make([]Document[int], 80)
	for number := range documents {
		documents[number] = Document[int]{ID: number, Fields: []Field{
			Vector("v", []float64{float64(number % 11)}, false),
			Keyword("category", string(rune('a'+number%3)), false),
		}}
	}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range []string{"a", "b", "c"} {
		filter := Term("category", category)
		allowed, err := index.Search(filter, len(documents))
		if err != nil {
			t.Fatal(err)
		}
		want := make([]int, 0, 4)
		for _, hit := range allowed {
			want = append(want, hit.ID)
		}
		slices.SortStableFunc(want, func(a, b int) int {
			da := (a%11 - 3) * (a%11 - 3)
			db := (b%11 - 3) * (b%11 - 3)
			if da != db {
				return da - db
			}
			return a - b
		})
		want = want[:4]
		got, err := index.FilteredVectorSearch(context.Background(), "v", []float64{3}, filter, 4, 0)
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]int, len(got))
		for position, hit := range got {
			ids[position] = hit.ID
		}
		if !slices.Equal(ids, want) {
			t.Fatalf("category %s filtered IDs = %v, want %v", category, ids, want)
		}
	}
	exact, err := index.FilteredVectorSearch(context.Background(), "v", []float64{3}, Term("category", "a"), 1000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(exact) != 27 {
		t.Fatalf("small exact filter returned %d hits, want 27", len(exact))
	}
	for _, hit := range exact {
		if hit.ID%3 != 0 {
			t.Fatalf("small exact filter returned rejected ID %d", hit.ID)
		}
	}
}

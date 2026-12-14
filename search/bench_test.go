/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"
	"fmt"
	"math"
	"os"
	"strconv"
	"sync"
	"testing"
)

var benchmarkTopics = []string{"database", "search", "vector", "graph", "storage", "index", "ranking", "retrieval"}
var benchmarkModifiers = []string{"fast", "embedded", "reliable", "compressed", "concurrent", "generic"}

func benchmarkDocument(number int) Document[int] {
	ending := "embedded retrieval"
	if number%3 == 0 {
		ending = "embedded search"
	}
	body := fmt.Sprintf("%s %s %s document %d with %s %s",
		benchmarkModifiers[(number/8)%len(benchmarkModifiers)],
		benchmarkTopics[number%len(benchmarkTopics)], ending, number,
		benchmarkTopics[(number*3+2)%len(benchmarkTopics)],
		benchmarkModifiers[(number*5+1)%len(benchmarkModifiers)],
	)
	category := "odd"
	if number%2 == 0 {
		category = "even"
	}
	return Document[int]{ID: number, Fields: []Field{
		Text("body", body, false), Keyword("category", category, false), Vector("embedding", benchmarkVector(number), false),
	}}
}

func benchmarkVector(number int) []float64 {
	vector := make([]float64, 16)
	for dimension := range vector {
		vector[dimension] = float64(float32(math.Sin(float64(number*16+dimension) * 0.017)))
	}
	return vector
}

func benchmarkDocuments(count int) []Document[int] {
	documents := make([]Document[int], count)
	for number := range documents {
		documents[number] = benchmarkDocument(number)
	}
	return documents
}

func benchmarkDocumentCount() int {
	if value := os.Getenv("SEARCH_BENCH_DOCS"); value != "" {
		count, err := strconv.Atoi(value)
		if err == nil && count > 0 {
			return count
		}
	}
	return 10000
}

var (
	benchmarkOnce  sync.Once
	benchmarkIndex *Index[int]
	benchmarkErr   error
	benchmarkHits  []Hit[int]
	benchmarkVecs  []VectorHit[int]
)

func getBenchmarkIndex(b testing.TB) *Index[int] {
	b.Helper()
	benchmarkOnce.Do(func() {
		benchmarkIndex, benchmarkErr = New(benchmarkDocuments(benchmarkDocumentCount()), Config{
			K1: 1.2, B: 0.75,
			Fields: map[string]FieldConfig{"embedding": {M: 16, EfConstruction: 100, Seed: 42}},
		})
	})
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
	return benchmarkIndex
}

func TestBenchmarkCorpusContract(t *testing.T) {
	index, err := New(benchmarkDocuments(10000), Config{
		K1: 1.2, B: 0.75,
		Fields: map[string]FieldConfig{"embedding": {M: 16, EfConstruction: 100, Seed: 42}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		query Query
		want  int
	}{
		{query: Term("body", "search"), want: 5001},
		{query: Term("body", "9999"), want: 1},
		{query: Prefix("body", "sear"), want: 5001},
		{query: Wildcard("body", "sea*"), want: 5001},
		{query: Fuzzy("body", "serch", 1), want: 5001},
		{query: Phrase("body", "embedded search"), want: 3334},
	} {
		got, err := index.Count(test.query)
		if err != nil || got != test.want {
			t.Errorf("Count(%#v) = %d, %v; want %d", test.query, got, err, test.want)
		}
	}
	vectors, err := index.VectorSearch("embedding", benchmarkVector(17), 1, 100)
	if err != nil || len(vectors) != 1 || vectors[0].ID != 17 {
		t.Errorf("vector contract = %v, %v; want document 17", vectors, err)
	}
	filtered, err := index.FilteredVectorSearch(context.Background(), "embedding", benchmarkVector(17), Term("category", "even"), 10, 10)
	if err != nil || len(filtered) != 10 {
		t.Fatalf("filtered vector contract = %v, %v", filtered, err)
	}
	for _, hit := range filtered {
		if hit.ID%2 != 0 {
			t.Fatalf("filtered vector returned odd document %d", hit.ID)
		}
	}
}

func benchmarkRecallQueries(documentCount int) [][]float64 {
	queries := make([][]float64, 16)
	for position := range queries {
		queries[position] = benchmarkVector((17 + position*997) % documentCount)
	}
	return queries
}

func benchmarkFilteredRecall(t *testing.T, index *Index[int], queries [][]float64, k, ef int) float64 {
	t.Helper()
	field := index.fields["embedding"]
	iterator, err := index.compile(Term("category", "even"))
	if err != nil {
		t.Fatal(err)
	}
	allowed := make([]bool, index.Len())
	for iterator.next() {
		allowed[iterator.current] = true
	}
	total := 0.0
	for _, query := range queries {
		exact, err := index.exactVectorSearch(field, query, k, allowed)
		if err != nil {
			t.Fatal(err)
		}
		approximate, err := index.FilteredVectorSearch(context.Background(), "embedding", query, Term("category", "even"), k, ef)
		if err != nil {
			t.Fatal(err)
		}
		found := make(map[int]struct{}, len(approximate))
		for _, hit := range approximate {
			found[hit.ID] = struct{}{}
		}
		matched := 0
		for _, hit := range exact {
			if _, exists := found[hit.ID]; exists {
				matched++
			}
		}
		if len(exact) != 0 {
			total += float64(matched) / float64(len(exact))
		}
	}
	return total / float64(len(queries))
}

func TestBenchmarkVectorRecall(t *testing.T) {
	index := getBenchmarkIndex(t)
	queries := benchmarkRecallQueries(index.Len())
	vectorRecall, err := index.VectorRecall("embedding", queries, 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	filteredRecall := benchmarkFilteredRecall(t, index, queries, 10, 10)
	matchedVectorRecall, err := index.VectorRecall("embedding", queries, 10, 100)
	if err != nil {
		t.Fatal(err)
	}
	matchedFilteredRecall := benchmarkFilteredRecall(t, index, queries, 10, 100)
	highVectorRecall, err := index.VectorRecall("embedding", queries, 10, 1000)
	if err != nil {
		t.Fatal(err)
	}
	highFilteredRecall := benchmarkFilteredRecall(t, index, queries, 10, 1000)
	for name, recall := range map[string]float64{"vector": vectorRecall, "filtered": filteredRecall, "matched vector": matchedVectorRecall, "matched filtered": matchedFilteredRecall, "high vector": highVectorRecall, "high filtered": highFilteredRecall} {
		if recall < 0 || recall > 1 {
			t.Fatalf("invalid %s recall: %g", name, recall)
		}
	}
	t.Logf("Go recall@10: vector=%.4f filtered=%.4f queries=%d ef=10", vectorRecall, filteredRecall, len(queries))
	t.Logf("Go recall@10: vector=%.4f filtered=%.4f queries=%d ef=100", matchedVectorRecall, matchedFilteredRecall, len(queries))
	t.Logf("Go broad recall@10: vector=%.4f filtered=%.4f queries=%d ef=1000", highVectorRecall, highFilteredRecall, len(queries))
}

func BenchmarkLuceneTerm(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Term("body", "search")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneRareTerm(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Term("body", "9999")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneMatch(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Match("body", "search vector")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLucenePrefix(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Prefix("body", "sear")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneWildcard(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Wildcard("body", "sea*")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneFuzzy(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Fuzzy("body", "serch", 1)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneBoolean(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Boolean(MustClause(Term("body", "search")), FilterClause(Term("category", "even")))
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLucenePhrase(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := Phrase("body", "embedded search")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkHits, benchmarkErr = index.Search(query, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneVector(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := benchmarkVector(17)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkVecs, benchmarkErr = index.VectorSearch("embedding", query, 10, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneVectorBroad(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := benchmarkVector(17)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkVecs, benchmarkErr = index.VectorSearch("embedding", query, 10, 1000)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneFilteredVector(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := benchmarkVector(17)
	filter := Term("category", "even")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkVecs, benchmarkErr = index.FilteredVectorSearch(context.Background(), "embedding", query, filter, 10, 10)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneFilteredVectorBroad(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := benchmarkVector(17)
	filter := Term("category", "even")
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkVecs, benchmarkErr = index.FilteredVectorSearch(context.Background(), "embedding", query, filter, 10, 1000)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneVectorExact(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := benchmarkVector(17)
	field := index.fields["embedding"]
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkVecs, benchmarkErr = index.exactVectorSearch(field, query, 10, nil)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkLuceneFilteredVectorExact(b *testing.B) {
	index := getBenchmarkIndex(b)
	query := benchmarkVector(17)
	field := index.fields["embedding"]
	allowed := make([]bool, index.Len())
	iterator, err := index.compile(Term("category", "even"))
	if err != nil {
		b.Fatal(err)
	}
	for iterator.next() {
		allowed[iterator.current] = true
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkVecs, benchmarkErr = index.exactVectorSearch(field, query, 10, allowed)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

func BenchmarkWriterRefresh(b *testing.B) {
	documents := benchmarkDocuments(benchmarkDocumentCount())
	writer, err := NewWriter(WriterConfig[int]{Config: Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{"embedding": {M: 16, EfConstruction: 100, Seed: 42}}}})
	if err != nil {
		b.Fatal(err)
	}
	defer writer.Close()
	for _, document := range documents {
		if _, err := writer.Add(document); err != nil {
			b.Fatal(err)
		}
	}
	searcher, err := NewSearcher(writer)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for position := range b.N {
		if _, err := writer.Add(benchmarkDocument(len(documents) + position)); err != nil {
			b.Fatal(err)
		}
		if err := searcher.Refresh(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWriterCommit(b *testing.B) {
	documents := benchmarkDocuments(benchmarkDocumentCount())
	writer, err := NewWriter(WriterConfig[int]{
		Directory: b.TempDir(), SyncMode: SyncCommit,
		IDs: IDCodec[int]{
			Encode: func(id int) ([]byte, error) { return []byte(strconv.Itoa(id)), nil },
			Decode: func(encoded []byte) (int, error) { return strconv.Atoi(string(encoded)) },
		},
		Config: Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{"embedding": {M: 16, EfConstruction: 100, Seed: 42}}},
	})
	if err != nil {
		b.Fatal(err)
	}
	defer writer.Close()
	for _, document := range documents {
		if _, err := writer.Add(document); err != nil {
			b.Fatal(err)
		}
	}
	if err := writer.Commit(); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for position := range b.N {
		if _, err := writer.Add(benchmarkDocument(len(documents) + position)); err != nil {
			b.Fatal(err)
		}
		if err := writer.Commit(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLuceneIndexBuild(b *testing.B) {
	documents := benchmarkDocuments(benchmarkDocumentCount())
	config := Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{"embedding": {M: 16, EfConstruction: 100, Seed: 42}}}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkIndex, benchmarkErr = New(documents, config)
	}
	if benchmarkErr != nil {
		b.Fatal(benchmarkErr)
	}
}

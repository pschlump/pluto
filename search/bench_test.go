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

func getBenchmarkIndex(b *testing.B) *Index[int] {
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

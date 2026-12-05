package bm25_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pschlump/pluto/bm25"
)

func benchmarkDocuments(count int) []bm25.Document[int] {
	documents := make([]bm25.Document[int], count)
	for n := range documents {
		documents[n] = bm25.Document[int]{ID: n, Text: fmt.Sprintf("common shared document%d token%d alpha beta gamma", n%1000, n%97)}
	}
	return documents
}

func BenchmarkNew(b *testing.B) {
	documents := benchmarkDocuments(10_000)
	b.ResetTimer()
	for b.Loop() {
		if _, err := bm25.New(documents); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	index, err := bm25.New(benchmarkDocuments(10_000))
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		if len(index.Search("common document999 absent", 10)) != 10 {
			b.Fatal("unexpected result count")
		}
	}
}

func BenchmarkLinearTokenScan(b *testing.B) {
	documents := benchmarkDocuments(10_000)
	queries := map[string]bool{"common": true, "document999": true, "absent": true}
	b.ResetTimer()
	for b.Loop() {
		matches := 0
		for _, document := range documents {
			for token := range strings.FieldsSeq(document.Text) {
				if queries[token] {
					matches++
					break
				}
			}
		}
		if matches == 0 {
			b.Fatal("no matches")
		}
	}
}

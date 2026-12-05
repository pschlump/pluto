/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search_test

import (
	"fmt"

	"github.com/pschlump/pluto/search"
)

func ExampleIndex() {
	index, err := search.New([]search.Document[string]{
		{ID: "go", Fields: []search.Field{
			search.Text("title", "Embedded Go Search", true),
			search.Keyword("language", "go", true),
			search.Vector("embedding", []float64{1, 0}, false),
		}},
		{ID: "java", Fields: []search.Field{
			search.Text("title", "Embedded Java Search", true),
			search.Keyword("language", "java", true),
			search.Vector("embedding", []float64{0.8, 0.2}, false),
		}},
		{ID: "database", Fields: []search.Field{
			search.Text("title", "Database Storage", true),
			search.Keyword("language", "go", true),
			search.Vector("embedding", []float64{0, 1}, false),
		}},
	})
	if err != nil {
		panic(err)
	}
	hits, err := index.Search(search.Boolean(
		search.MustClause(search.Match("title", "embedded search")),
		search.FilterClause(search.Term("language", "go")),
	), 5)
	if err != nil {
		panic(err)
	}
	for _, hit := range hits {
		document, _ := index.Document(hit.ID)
		fmt.Println(document.ID, document.Fields[0].Text)
	}
	// Output:
	// go Embedded Go Search
}

func ExampleIndex_Hybrid() {
	index, err := search.New([]search.Document[int]{
		{ID: 1, Fields: []search.Field{search.Text("body", "lexical search", false), search.Vector("v", []float64{1, 0}, false)}},
		{ID: 2, Fields: []search.Field{search.Text("body", "vector retrieval", false), search.Vector("v", []float64{0.9, 0.1}, false)}},
	})
	if err != nil {
		panic(err)
	}
	hits, err := index.Hybrid(search.HybridConfig{
		Lexical: search.Match("body", "search"), VectorField: "v", Vector: []float64{1, 0},
	}, 2)
	if err != nil {
		panic(err)
	}
	for _, hit := range hits {
		fmt.Println(hit.ID)
	}
	// Output:
	// 1
	// 2
}

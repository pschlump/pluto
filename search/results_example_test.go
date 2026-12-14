/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search_test

import (
	"context"
	"fmt"

	"github.com/pschlump/pluto/search"
)

func ExampleIndex_SearchWith() {
	index, err := search.New([]search.Document[string]{
		{ID: "go", Fields: []search.Field{search.Text("title", "Quick Go search", true), search.Keyword("language", "go", true)}},
		{ID: "java", Fields: []search.Field{search.Text("title", "Quick Java search", true), search.Keyword("language", "java", true)}},
	})
	if err != nil {
		panic(err)
	}
	results, err := index.SearchWith(context.Background(), search.SearchOptions[string]{
		Query: search.Match("title", "quick"), K: 1,
		Fields: []string{"title"}, Facets: []search.FacetRequest{{Field: "language"}},
		Highlights: []search.HighlightRequest{{Field: "title"}},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(results.Hits[0].Document.ID, results.Hits[0].Highlights["title"][0])
	fmt.Println(results.Facets["language"])
	if results.Next != nil {
		next, err := index.SearchWith(context.Background(), search.SearchOptions[string]{
			Query: search.Match("title", "quick"), K: 1, After: results.Next,
		})
		if err != nil {
			panic(err)
		}
		fmt.Println(next.Hits[0].Document.ID)
	}
	// Output:
	// go <em>Quick</em> Go search
	// [{go 1} {java 1}]
	// java
}

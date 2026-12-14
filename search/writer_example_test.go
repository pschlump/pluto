/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search_test

import (
	"fmt"

	"github.com/pschlump/pluto/search"
)

func ExampleWriter() {
	writer, err := search.NewWriter(search.WriterConfig[string]{})
	if err != nil {
		panic(err)
	}
	defer writer.Close()
	searcher, err := search.NewSearcher(writer)
	if err != nil {
		panic(err)
	}
	if _, err := writer.Add(search.Document[string]{ID: "one", Fields: []search.Field{
		search.Text("body", "live document search", true),
	}}); err != nil {
		panic(err)
	}
	// The existing searcher remains unchanged until Refresh.
	if err := searcher.Refresh(); err != nil {
		panic(err)
	}
	hits, err := searcher.Search(search.Match("body", "document"), 5)
	if err != nil {
		panic(err)
	}
	for _, hit := range hits {
		fmt.Println(hit.ID)
	}
	// Output:
	// one
}

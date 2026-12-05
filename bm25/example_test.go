/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bm25_test

import (
	"fmt"

	"github.com/pschlump/pluto/bm25"
)

func Example() {
	documents := []bm25.Document[string]{
		{ID: "generics", Text: "Generic data structures in Go"},
		{ID: "graphs", Text: "Graph search and shortest paths"},
		{ID: "search", Text: "Ranked search over a document collection"},
	}
	index, err := bm25.New(documents)
	if err != nil {
		panic(err)
	}
	for _, hit := range index.Search("generic search", 3) {
		fmt.Printf("%s %.4f\n", hit.ID, hit.Score)
	}
	// Output:
	// generics 1.0066
	// graphs 0.4823
	// search 0.4471
}

func ExampleIndex_Explain() {
	index, err := bm25.New([]bm25.Document[int]{{ID: 7, Text: "Go Go search"}})
	if err != nil {
		panic(err)
	}
	explanation, found := index.Explain(7, "go missing go")
	fmt.Println(found, explanation.ID, len(explanation.Terms))
	for _, term := range explanation.Terms {
		fmt.Printf("%s frequency=%d score>0=%t\n", term.Term, term.TermFrequency, term.Score > 0)
	}
	// Output:
	// true 7 2
	// go frequency=2 score>0=true
	// missing frequency=0 score>0=false
}

func ExampleUnicodeWords() {
	fmt.Printf("%q\n", bm25.UnicodeWords("Go, GÖOPHER_42!"))
	// Output:
	// ["go" "göopher" "42"]
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Command search demonstrates lexical document retrieval with package bm25.
// With no -dir it searches a built-in corpus. With -dir it indexes the regular
// files immediately inside that directory; file names become document IDs.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pschlump/pluto/bm25"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(arguments []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("search", flag.ContinueOnError)
	flags.SetOutput(stderr)
	directory := flags.String("dir", "", "index regular files in this directory instead of the built-in corpus")
	limit := flags.Int("k", 5, "maximum number of hits")
	explain := flags.String("explain", "", "explain the score for this document ID")
	if err := flags.Parse(arguments); err != nil {
		return 2
	}
	query := strings.Join(flags.Args(), " ")
	if query == "" {
		fmt.Fprintln(stderr, "usage: search [-dir directory] [-k hits] [-explain id] query ...")
		return 2
	}
	documents, err := loadDocuments(*directory)
	if err != nil {
		fmt.Fprintln(stderr, "search:", err)
		return 1
	}
	index, err := bm25.New(documents)
	if err != nil {
		fmt.Fprintln(stderr, "search:", err)
		return 1
	}
	if *explain != "" {
		explanation, found := index.Explain(*explain, query)
		if !found {
			fmt.Fprintf(stderr, "search: unknown document ID %q\n", *explain)
			return 1
		}
		fmt.Fprintf(stdout, "%s score=%.6f\n", explanation.ID, explanation.Score)
		for _, term := range explanation.Terms {
			fmt.Fprintf(stdout, "  %q tf=%d df=%d idf=%.6f score=%.6f\n", term.Term, term.TermFrequency, term.DocumentFrequency, term.InverseDocumentFrequency, term.Score)
		}
		return 0
	}
	for _, hit := range index.Search(query, *limit) {
		fmt.Fprintf(stdout, "%.6f %s\n", hit.Score, hit.ID)
	}
	return 0
}

func loadDocuments(directory string) ([]bm25.Document[string], error) {
	if directory == "" {
		return []bm25.Document[string]{
			{ID: "bm25", Text: "Ranked lexical search uses term frequency inverse document frequency and document length normalization."},
			{ID: "graphs", Text: "Graph algorithms find shortest paths through weighted directed graphs."},
			{ID: "strings", Text: "String algorithms search text for exact patterns and keyword matches."},
			{ID: "sets", Text: "Compressed bitmap sets support fast intersection union and analytics predicates."},
		}, nil
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	var documents []bm25.Document[string]
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		contents, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			return nil, err
		}
		documents = append(documents, bm25.Document[string]{ID: entry.Name(), Text: string(contents)})
	}
	return documents, nil
}

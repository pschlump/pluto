/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package main

import (
	"testing"

	"github.com/pschlump/pluto/search"
)

func TestRelevanceMetrics(t *testing.T) {
	hits := []search.Hit[string]{{ID: "a", Score: 3}, {ID: "b", Score: 2}, {ID: "c", Score: 1}}
	relevant := map[string]int{"a": 2, "c": 1}
	perfect := []search.Hit[string]{{ID: "a", Score: 3}, {ID: "c", Score: 2}, {ID: "b", Score: 1}}
	if got := ndcg(perfect, relevant, 3); got != 1 {
		t.Fatalf("nDCG = %g, want 1", got)
	}
	if got := reciprocalRank(hits, relevant); got != 1 {
		t.Fatalf("MRR = %g, want 1", got)
	}
	if got := recall(hits, relevant, 2); got != 0.5 {
		t.Fatalf("recall@2 = %g, want 0.5", got)
	}
	if got := recall(hits, relevant, 3); got != 1 {
		t.Fatalf("recall@3 = %g, want 1", got)
	}
}

func TestParseQrels(t *testing.T) {
	values, err := parseQrels([]byte("query-id\tcorpus-id\tscore\nq1\td1\t2\nq1\td2\t0\n"))
	if err != nil || values["q1"]["d1"] != 2 || len(values["q1"]) != 2 {
		t.Fatalf("qrels = %#v, %v", values, err)
	}
}

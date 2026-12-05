package bm25_test

import (
	"math"
	"testing"

	"github.com/pschlump/pluto/bm25"
)

func TestRelevanceFixtureRecallAndNDCG(t *testing.T) {
	index, err := bm25.New([]bm25.Document[string]{
		{ID: "complete", Text: "alpha beta"},
		{ID: "alpha-only", Text: "alpha alpha alpha alpha"},
		{ID: "beta-only", Text: "beta beta beta beta"},
		{ID: "irrelevant", Text: "unrelated words"},
	})
	if err != nil {
		t.Fatal(err)
	}
	hits := index.Search("alpha beta", 3)
	wantOrder := []string{"complete", "alpha-only", "beta-only"}
	relevance := map[string]float64{"complete": 3, "alpha-only": 1, "beta-only": 1}
	if len(hits) != len(wantOrder) {
		t.Fatalf("hits=%v", hits)
	}
	dcg := 0.0
	for rank, hit := range hits {
		if hit.ID != wantOrder[rank] {
			t.Fatalf("ranking=%v want IDs=%v", hits, wantOrder)
		}
		dcg += (math.Pow(2, relevance[hit.ID]) - 1) / math.Log2(float64(rank+2))
	}
	idealDCG := 7/math.Log2(2) + 1/math.Log2(3) + 1/math.Log2(4)
	ndcg := dcg / idealDCG
	if math.Abs(ndcg-1) > 1e-12 {
		t.Fatalf("nDCG@3=%g DCG=%g ideal=%g", ndcg, dcg, idealDCG)
	}
	if len(index.Search("alpha beta", 1)) == 1 && index.Search("alpha beta", 1)[0].ID == "complete" {
		return
	}
	t.Fatal("recall@1 did not contain the highly relevant document")
}

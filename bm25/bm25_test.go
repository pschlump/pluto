/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bm25_test

import (
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/pschlump/pluto/bm25"
)

func TestConfigurationAndEmptyCorpus(t *testing.T) {
	if _, err := bm25.New([]bm25.Document[int]{{ID: 1}, {ID: 1}}); err == nil {
		t.Fatal("duplicate ID accepted")
	}
	for _, config := range []bm25.Config{{K1: 0, B: .75}, {K1: math.NaN(), B: .75}, {K1: 1.2, B: -1}, {K1: 1.2, B: 2}} {
		if _, err := bm25.New([]bm25.Document[int]{{ID: 1, Text: "x"}}, config); err == nil {
			t.Fatalf("invalid config accepted: %+v", config)
		}
	}
	if _, err := bm25.New([]bm25.Document[int]{}, bm25.DefaultConfig(), bm25.DefaultConfig()); err == nil {
		t.Fatal("multiple configs accepted")
	}
	empty, err := bm25.New([]bm25.Document[int]{})
	if err != nil {
		t.Fatal(err)
	}
	if empty.Len() != 0 || empty.Search("x", 10) != nil || empty.AverageDocumentLength() != 0 {
		t.Fatal("bad empty index")
	}
	var nilIndex *bm25.Index[int]
	if nilIndex.Len() != 0 || nilIndex.Search("x", 1) != nil {
		t.Fatal("bad nil index")
	}
	if _, found := nilIndex.Explain(1, "x"); found {
		t.Fatal("nil index contains ID")
	}
}

func TestScoreAndLengthNormalization(t *testing.T) {
	documents := []bm25.Document[string]{
		{ID: "short", Text: "rare rare common"},
		{ID: "long", Text: "rare common padding padding padding padding padding padding padding"},
		{ID: "common", Text: "common other"},
		{ID: "empty", Text: ""},
	}
	index, err := bm25.New(documents, bm25.Config{K1: 1.2, B: .75})
	if err != nil {
		t.Fatal(err)
	}
	if index.Len() != 4 || index.VocabularySize() != 4 || index.AverageDocumentLength() != 3.5 {
		t.Fatalf("bad statistics: len=%d vocabulary=%d average=%g", index.Len(), index.VocabularySize(), index.AverageDocumentLength())
	}
	explanation, found := index.Explain("short", "rare rare unknown")
	if !found || len(explanation.Terms) != 2 {
		t.Fatalf("bad explanation: %+v, %t", explanation, found)
	}
	idf := math.Log1p((4 - 2 + .5) / (2 + .5))
	want := idf * 2 * 2.2 / (2 + 1.2*(1-.75+.75*3/3.5))
	if math.Abs(explanation.Score-want) > 1e-12 || explanation.Score != explanation.Terms[0].Score {
		t.Fatalf("score=%g want=%g explanation=%+v", explanation.Score, want, explanation)
	}
	if explanation.Terms[1].DocumentFrequency != 0 || explanation.Terms[1].Score != 0 {
		t.Fatal("unknown term contributed")
	}
	long, _ := index.Explain("long", "rare")
	if explanation.Score <= long.Score {
		t.Fatalf("length normalization did not favor short document: short=%g long=%g", explanation.Score, long.Score)
	}

	withoutLength, err := bm25.New(documents, bm25.Config{K1: 1.2, B: 0})
	if err != nil {
		t.Fatal(err)
	}
	longWithoutLength, _ := withoutLength.Explain("long", "rare")
	wantWithoutLength := idf * 2.2 / (1 + 1.2)
	if math.Abs(longWithoutLength.Score-wantWithoutLength) > 1e-12 {
		t.Fatalf("b=0 score=%g want=%g", longWithoutLength.Score, wantWithoutLength)
	}
}

func TestSearchOrderDuplicatesAndLimits(t *testing.T) {
	index, err := bm25.New([]bm25.Document[int]{
		{ID: 30, Text: "same"},
		{ID: 10, Text: "same"},
		{ID: 20, Text: "other"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := index.Search("same SAME", 10)
	want := []bm25.Hit[int]{{ID: 30, Score: got[0].Score}, {ID: 10, Score: got[0].Score}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("hits=%v want=%v", got, want)
	}
	if got[0].Score != index.Search("same", 1)[0].Score {
		t.Fatal("duplicate query term changed score")
	}
	if len(index.Search("same", -1)) != 0 || len(index.Search("missing", 3)) != 0 || len(index.Search(" . ", 3)) != 0 {
		t.Fatal("empty search contract broken")
	}
	ids := slices.Collect(index.All())
	if !reflect.DeepEqual(ids, []int{30, 10, 20}) {
		t.Fatalf("All=%v", ids)
	}
}

func TestCustomAnalyzerAndUnicode(t *testing.T) {
	analyzer := func(text string) []string { return strings.Split(text, "|") }
	index, err := bm25.New([]bm25.Document[string]{{ID: "x", Text: "CamelCase|ID"}}, bm25.Config{K1: 1.2, B: .75, Analyze: analyzer})
	if err != nil {
		t.Fatal(err)
	}
	if len(index.Search("CamelCase", 1)) != 1 || len(index.Search("camelcase", 1)) != 0 {
		t.Fatal("custom analyzer not used consistently")
	}
	words := bm25.UnicodeWords("  Héllo,世界_42!e\u0301 ")
	if !reflect.DeepEqual(words, []string{"héllo", "世界", "42", "e"}) {
		t.Fatalf("UnicodeWords=%q", words)
	}
}

func TestDifferentialNaiveScorer(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	vocabulary := []string{"a", "b", "c", "d", "e"}
	for trial := 0; trial < 100; trial++ {
		count := 1 + rng.IntN(20)
		documents := make([]bm25.Document[int], count)
		tokens := make([][]string, count)
		for n := range documents {
			for range rng.IntN(15) {
				tokens[n] = append(tokens[n], vocabulary[rng.IntN(len(vocabulary))])
			}
			documents[n] = bm25.Document[int]{ID: n, Text: strings.Join(tokens[n], " ")}
		}
		config := bm25.Config{K1: .5 + rng.Float64()*2, B: rng.Float64()}
		index, err := bm25.New(documents, config)
		if err != nil {
			t.Fatal(err)
		}
		for range 10 {
			queryTokens := make([]string, rng.IntN(7))
			for n := range queryTokens {
				queryTokens[n] = vocabulary[rng.IntN(len(vocabulary))]
			}
			query := strings.Join(queryTokens, " ")
			seen := map[string]bool{}
			var unique []string
			for _, token := range queryTokens {
				if !seen[token] {
					seen[token] = true
					unique = append(unique, token)
				}
			}
			average := 0.0
			for _, documentTokens := range tokens {
				average += float64(len(documentTokens))
			}
			average /= float64(count)
			var want []bm25.Hit[int]
			for number, documentTokens := range tokens {
				score := 0.0
				for _, term := range unique {
					frequency, documentFrequency := 0, 0
					for _, candidate := range tokens {
						if slices.Contains(candidate, term) {
							documentFrequency++
						}
					}
					for _, token := range documentTokens {
						if token == term {
							frequency++
						}
					}
					if frequency == 0 {
						continue
					}
					idf := math.Log1p((float64(count-documentFrequency) + .5) / (float64(documentFrequency) + .5))
					score += idf * float64(frequency) * (config.K1 + 1) / (float64(frequency) + config.K1*(1-config.B+config.B*float64(len(documentTokens))/average))
				}
				if score > 0 {
					want = append(want, bm25.Hit[int]{ID: number, Score: score})
				}
			}
			slices.SortStableFunc(want, func(a, b bm25.Hit[int]) int {
				if a.Score > b.Score {
					return -1
				}
				if a.Score < b.Score {
					return 1
				}
				return a.ID - b.ID
			})
			limit := 1 + rng.IntN(count)
			got := index.Search(query, limit)
			want = want[:min(limit, len(want))]
			if len(got) != len(want) {
				t.Fatalf("trial=%d query=%q got %d hits want %d", trial, query, len(got), len(want))
			}
			for n := range got {
				if got[n].ID != want[n].ID || math.Abs(got[n].Score-want[n].Score) > 1e-11 {
					t.Fatalf("trial=%d query=%q hit=%+v want=%+v", trial, query, got[n], want[n])
				}
			}
		}
	}
}

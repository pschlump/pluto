/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

type modelDocument struct {
	body     string
	category string
	rating   float64
}

func TestRandomizedCorpusAgainstModel(t *testing.T) {
	words := []string{"alpha", "beta", "gamma", "delta", "epsilon"}
	documents := make([]Document[int], 120)
	model := make([]modelDocument, len(documents))
	for number := range documents {
		body := fmt.Sprintf("%s %s %s %s", words[number%len(words)], words[(number/3)%len(words)], words[(number*number+7)%len(words)], words[(number/11)%len(words)])
		if number%7 == 0 {
			body += " alpha beta"
		}
		category := "odd"
		if number%2 == 0 {
			category = "even"
		}
		rating := float64(number % 13)
		documents[number] = Document[int]{ID: number, Fields: []Field{
			Text("body", body, false), Keyword("category", category, false), Float64("rating", rating, false),
		}}
		model[number] = modelDocument{body: body, category: category, rating: rating}
	}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	queries := []Query{
		Match("body", "alpha beta"),
		Phrase("body", "alpha beta"),
		NumberRange("rating", 3, 8, true, false),
		Boolean(MustClause(Term("body", "alpha")), FilterClause(Term("category", "even"))),
		Boolean(MustClause(Match("body", "alpha beta")), MustNotClause(Phrase("body", "alpha beta"))),
		BooleanMinShould(2, ShouldClause(Term("body", "alpha")), ShouldClause(Term("body", "beta")), ShouldClause(Term("body", "missing"))),
		Boolean(FilterClause(NumberRange("rating", 2, 11, true, true)), ShouldClause(Term("body", "gamma"))),
	}
	for _, query := range queries {
		hits, err := index.Search(query, len(documents))
		if err != nil {
			t.Fatal(err)
		}
		got := hitIDs(hits)
		want := modelMatches(model, query)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("query %#v IDs = %v, want %v", query, got, want)
		}
		scores := make(map[int]float64, len(hits))
		for _, hit := range hits {
			scores[hit.ID] = hit.Score
		}
		for number := range documents {
			explanation, found, err := index.Explain(number, query)
			if err != nil || !found {
				t.Fatalf("Explain(%d): found=%v, err=%v", number, found, err)
			}
			_, matched := scores[number]
			if explanation.Matched != matched || matched && explanation.Score != scores[number] {
				t.Errorf("Explain(%d) = matched=%v score=%g; want matched=%v score=%g", number, explanation.Matched, explanation.Score, matched, scores[number])
			}
		}
	}
}

func modelMatches(documents []modelDocument, query Query) []int {
	var result []int
	for number, document := range documents {
		matched, _ := modelMatch(document, query)
		if matched {
			result = append(result, number)
		}
	}
	return result
}

func modelMatch(document modelDocument, query Query) (bool, float64) {
	switch query.kind {
	case termQuery:
		switch query.field {
		case "body":
			return slices.Contains(strings.Fields(document.body), query.text), 1
		case "category":
			return document.category == query.text, 1
		}
	case matchQuery:
		matched := false
		for _, term := range uniqueTerms(strings.Fields(query.text)) {
			matched = matched || slices.Contains(strings.Fields(document.body), term)
		}
		return matched, 1
	case phraseQuery:
		return strings.Contains(" "+document.body+" ", " "+query.text+" "), 1
	case numberRangeQuery:
		lower := document.rating > query.lower || query.includeLower && document.rating == query.lower
		upper := document.rating < query.upper || query.includeUpper && document.rating == query.upper
		return lower && upper, 1
	case matchAllQuery:
		return true, 1
	case booleanQuery:
		matchedShould, shouldCount, score := 0, 0, 0.0
		required := false
		for _, clause := range query.clauses {
			if clause.Occur == Should {
				shouldCount++
			}
			if clause.Occur == Must || clause.Occur == Filter {
				required = true
			}
		}
		for _, clause := range query.clauses {
			matched, childScore := modelMatch(document, clause.Query)
			switch clause.Occur {
			case Must:
				if !matched {
					return false, 0
				}
				score += childScore
			case Filter:
				if !matched {
					return false, 0
				}
			case MustNot:
				if matched {
					return false, 0
				}
			case Should:
				if matched {
					matchedShould++
					score += childScore
				}
			}
		}
		minimum := query.minimumShould
		if !required && minimum == 0 && shouldCount != 0 {
			minimum = 1
		}
		if !required && shouldCount == 0 {
			return false, 0
		}
		return matchedShould >= minimum, score
	}
	return false, 0
}

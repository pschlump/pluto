/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"math"
	"slices"
)

type queryKind uint8

const (
	invalidQuery queryKind = iota
	termQuery
	matchQuery
	phraseQuery
	booleanQuery
	matchAllQuery
	numberRangeQuery
	prefixQuery
	wildcardQuery
	regexpQuery
	fuzzyQuery
	termRangeQuery
	multiPhraseQuery
	disMaxQuery
	constantScoreQuery
	boostQuery
)

// PhrasePosition supplies raw alternative terms at one analyzed position.
// Positions must be nonnegative and strictly increasing.
type PhrasePosition struct {
	Position int
	Terms    []string
}

// Query is a composable search request. Its zero value is invalid. Use the
// constructor functions rather than direct struct literals.
type Query struct {
	kind          queryKind
	field         string
	text          string
	upperText     string
	clauses       []Clause
	queries       []Query
	phrase        []PhrasePosition
	minimumShould int
	maxEdits      int
	lower         float64
	upper         float64
	factor        float64
	tieBreak      float64
	includeLower  bool
	includeUpper  bool
}

// Term returns an exact indexed-term query for a text or keyword field. It does
// not run the field analyzer.
func Term(field, term string) Query {
	return Query{kind: termQuery, field: field, text: term}
}

// Match analyzes text and ORs its distinct nonempty terms with summed BM25
// scores. On a keyword field it matches the entire input as one exact term.
func Match(field, text string) Query {
	return Query{kind: matchQuery, field: field, text: text}
}

// Phrase analyzes text and requires terms at their analyzed relative positions.
// Same-position alternatives are compiled as multi-phrase combinations. Repeated
// field values have a one-position gap, so phrases cannot cross values.
func Phrase(field, text string) Query {
	return Query{kind: phraseQuery, field: field, text: text}
}

// MultiPhrase matches raw alternative terms at explicit relative positions.
// It does not run the analyzer. Every combination is subject to the index's
// expansion limit.
func MultiPhrase(field string, positions ...PhrasePosition) Query {
	copied := make([]PhrasePosition, len(positions))
	for index, position := range positions {
		copied[index] = PhrasePosition{Position: position.Position, Terms: slices.Clone(position.Terms)}
	}
	return Query{kind: multiPhraseQuery, field: field, phrase: copied}
}

// Prefix matches indexed terms beginning with prefix.
func Prefix(field, prefix string) Query { return Query{kind: prefixQuery, field: field, text: prefix} }

// Wildcard matches entire indexed terms using * for zero or more runes, ? for
// one rune, and backslash to escape metacharacters.
func Wildcard(field, pattern string) Query {
	return Query{kind: wildcardQuery, field: field, text: pattern}
}

// Regexp matches entire indexed terms with Go RE2 syntax. This is not Lucene's
// automaton regexp syntax. Expansion is bounded by Config.MaxExpansions.
func Regexp(field, pattern string) Query {
	return Query{kind: regexpQuery, field: field, text: pattern}
}

// Fuzzy matches terms within maxEdits Unicode-code-point Levenshtein edits.
// Lucene-compatible limits of zero through two edits are enforced.
func Fuzzy(field, term string, maxEdits int) Query {
	return Query{kind: fuzzyQuery, field: field, text: term, maxEdits: maxEdits}
}

// TermRange matches raw indexed terms in a lexicographic range. Empty strings
// are ordinary terms, not unbounded markers.
func TermRange(field, lower, upper string, includeLower, includeUpper bool) Query {
	return Query{
		kind: termRangeQuery, field: field, text: lower, upperText: upper,
		includeLower: includeLower, includeUpper: includeUpper,
	}
}

// DisMax returns documents matching any query. A document's score is its maximum
// child score plus tieBreak times the sum of the other matching child scores.
// tieBreak must be in [0,1].
func DisMax(tieBreak float64, queries ...Query) Query {
	return Query{kind: disMaxQuery, queries: slices.Clone(queries), tieBreak: tieBreak}
}

// ConstantScore matches query and replaces its score with a finite nonnegative
// constant. The child is evaluated without computing its lexical scores.
func ConstantScore(query Query, score float64) Query {
	return Query{kind: constantScoreQuery, queries: []Query{query}, factor: score}
}

// Boost multiplies a child query's score by a finite nonnegative factor.
func Boost(query Query, factor float64) Query {
	return Query{kind: boostQuery, queries: []Query{query}, factor: factor}
}

// MatchAll returns every document with score 1.
func MatchAll() Query { return Query{kind: matchAllQuery} }

// NumberRange constructs a float64 range query. Infinite bounds are permitted
// for open-ended ranges. NaN bounds and an empty range are invalid at search.
func NumberRange(field string, lower, upper float64, includeLower, includeUpper bool) Query {
	return Query{
		kind: numberRangeQuery, field: field, lower: lower, upper: upper,
		includeLower: includeLower, includeUpper: includeUpper,
	}
}

// Occur controls a Boolean clause's matching and scoring role.
type Occur uint8

const (
	Should Occur = iota + 1
	Must
	Filter
	MustNot
)

// Clause associates a query with its Boolean role.
type Clause struct {
	Occur Occur
	Query Query
}

// ShouldClause makes an optional scoring clause. With no required clauses, at
// least one should clause must match unless BooleanMinShould says otherwise.
func ShouldClause(query Query) Clause { return Clause{Occur: Should, Query: query} }

// MustClause makes a required scoring clause.
func MustClause(query Query) Clause { return Clause{Occur: Must, Query: query} }

// FilterClause makes a required non-scoring clause.
func FilterClause(query Query) Clause { return Clause{Occur: Filter, Query: query} }

// MustNotClause excludes documents matching query.
func MustNotClause(query Query) Clause { return Clause{Occur: MustNot, Query: query} }

// Boolean constructs a Boolean query. Required must/filter clauses are
// intersected. Without required clauses, one should clause must match. With
// required clauses, should clauses are optional but contribute to scores.
func Boolean(clauses ...Clause) Query {
	return BooleanMinShould(0, clauses...)
}

// BooleanMinShould constructs a Boolean query with a minimum number of matching
// should clauses. The default minimum is one only when there are no required
// clauses. A negative minimum or an empty Boolean query is invalid at search.
func BooleanMinShould(minimum int, clauses ...Clause) Query {
	return Query{kind: booleanQuery, clauses: slices.Clone(clauses), minimumShould: minimum}
}

func validateQuery(query Query) error {
	switch query.kind {
	case termQuery, matchQuery, phraseQuery, prefixQuery, wildcardQuery, regexpQuery, fuzzyQuery, termRangeQuery, multiPhraseQuery:
		if query.field == "" {
			return fmt.Errorf("%w: empty field", ErrInvalidQuery)
		}
	case matchAllQuery:
		return nil
	case numberRangeQuery:
		if query.field == "" || math.IsNaN(query.lower) || math.IsNaN(query.upper) || query.lower > query.upper || query.lower == query.upper && (!query.includeLower || !query.includeUpper) {
			return fmt.Errorf("%w: invalid numeric range for %q", ErrInvalidQuery, query.field)
		}
	case booleanQuery:
		if len(query.clauses) == 0 || query.minimumShould < 0 {
			return fmt.Errorf("%w: empty Boolean query or negative minimum", ErrInvalidQuery)
		}
		for _, clause := range query.clauses {
			if clause.Occur < Should || clause.Occur > MustNot {
				return fmt.Errorf("%w: invalid Boolean occurrence %d", ErrInvalidQuery, clause.Occur)
			}
			if err := validateQuery(clause.Query); err != nil {
				return err
			}
		}
	case disMaxQuery:
		if len(query.queries) == 0 || math.IsNaN(query.tieBreak) || math.IsInf(query.tieBreak, 0) || query.tieBreak < 0 || query.tieBreak > 1 {
			return fmt.Errorf("%w: invalid disjunction-max query", ErrInvalidQuery)
		}
	case constantScoreQuery, boostQuery:
		if len(query.queries) != 1 || math.IsNaN(query.factor) || math.IsInf(query.factor, 0) || query.factor < 0 {
			return fmt.Errorf("%w: invalid score wrapper", ErrInvalidQuery)
		}
	default:
		return fmt.Errorf("%w: zero or unknown query", ErrInvalidQuery)
	}
	if query.kind == fuzzyQuery && (query.maxEdits < 0 || query.maxEdits > 2) {
		return fmt.Errorf("%w: fuzzy edits must be in [0,2]", ErrInvalidQuery)
	}
	if query.kind == termRangeQuery && (query.text > query.upperText || query.text == query.upperText && (!query.includeLower || !query.includeUpper)) {
		return fmt.Errorf("%w: invalid term range", ErrInvalidQuery)
	}
	if query.kind == multiPhraseQuery {
		previous := -1
		if len(query.phrase) == 0 {
			return fmt.Errorf("%w: empty multi-phrase", ErrInvalidQuery)
		}
		for _, position := range query.phrase {
			if position.Position <= previous || len(position.Terms) == 0 {
				return fmt.Errorf("%w: multi-phrase positions must increase and contain terms", ErrInvalidQuery)
			}
			previous = position.Position
		}
	}
	for _, child := range query.queries {
		if err := validateQuery(child); err != nil {
			return err
		}
	}
	return nil
}

func expandedQuery(kind queryKind) bool {
	return kind == prefixQuery || kind == wildcardQuery || kind == regexpQuery || kind == fuzzyQuery || kind == termRangeQuery
}

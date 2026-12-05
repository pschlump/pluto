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
)

// Query is a composable search request. Its zero value is invalid. Construct
// queries with Term, Match, Phrase, Boolean, MatchAll, or NumberRange.
type Query struct {
	kind          queryKind
	field         string
	text          string
	clauses       []Clause
	minimumShould int
	lower         float64
	upper         float64
	includeLower  bool
	includeUpper  bool
}

// Term returns an exact indexed-term query for a text or keyword field. It does
// not run the field analyzer.
func Term(field, term string) Query {
	return Query{kind: termQuery, field: field, text: term}
}

// Match analyzes text and ORs its distinct nonempty terms with summed BM25
// scores. Match requires a text field.
func Match(field, text string) Query {
	return Query{kind: matchQuery, field: field, text: text}
}

// Phrase analyzes text and requires terms at consecutive positions. Repeated
// field values have a one-position gap, so a phrase cannot cross values.
func Phrase(field, text string) Query {
	return Query{kind: phraseQuery, field: field, text: text}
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
	case termQuery:
		if query.field == "" {
			return fmt.Errorf("%w: empty term field", ErrInvalidQuery)
		}
	case matchQuery, phraseQuery:
		if query.field == "" {
			return fmt.Errorf("%w: empty match field", ErrInvalidQuery)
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
	default:
		return fmt.Errorf("%w: zero or unknown query", ErrInvalidQuery)
	}
	return nil
}

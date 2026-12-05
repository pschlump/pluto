/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/pschlump/pluto/edit_distance"
)

func (i *Index[ID]) compileExpanded(query Query) (*queryIterator, error) {
	result := newQueryIterator(len(i.documents), matchQuery, i.k1, i.b)
	field := i.fields[query.field]
	if field == nil {
		return result, nil
	}
	if field.kind != TextKind && field.kind != KeywordKind {
		return nil, fmt.Errorf("%w: expanded term query requires text or keyword field %q", ErrInvalidQuery, query.field)
	}
	var terms []string
	switch query.kind {
	case prefixQuery:
		start := sort.SearchStrings(field.dictionary, query.text)
		for _, term := range field.dictionary[start:] {
			if !strings.HasPrefix(term, query.text) {
				break
			}
			terms = append(terms, term)
		}
	case wildcardQuery:
		pattern, err := wildcardRegexp(query.text)
		if err != nil {
			return nil, err
		}
		for _, term := range field.dictionary {
			if pattern.MatchString(term) {
				terms = append(terms, term)
			}
		}
	case regexpQuery:
		pattern, err := regexp.Compile("^(?:" + query.text + ")$")
		if err != nil {
			return nil, fmt.Errorf("%w: invalid regexp: %v", ErrInvalidQuery, err)
		}
		for _, term := range field.dictionary {
			if pattern.MatchString(term) {
				terms = append(terms, term)
			}
		}
	case fuzzyQuery:
		queryLength := utf8.RuneCountInString(query.text)
		for _, term := range field.dictionary {
			length := utf8.RuneCountInString(term)
			if length-queryLength > query.maxEdits || queryLength-length > query.maxEdits {
				continue
			}
			if edit_distance.Runes(query.text, term) <= query.maxEdits {
				terms = append(terms, term)
			}
		}
	case termRangeQuery:
		lower := sort.Search(len(field.dictionary), func(index int) bool {
			if query.includeLower {
				return field.dictionary[index] >= query.text
			}
			return field.dictionary[index] > query.text
		})
		upper := sort.Search(len(field.dictionary), func(index int) bool {
			if query.includeUpper {
				return field.dictionary[index] > query.upperText
			}
			return field.dictionary[index] >= query.upperText
		})
		terms = field.dictionary[lower:upper]
	default:
		return nil, ErrInvalidQuery
	}
	if len(terms) > i.maxExpansions {
		return nil, fmt.Errorf("%w: %d expansions exceed limit %d", ErrInvalidQuery, len(terms), i.maxExpansions)
	}
	result.setDisjunction(field, terms)
	return result, nil
}

func wildcardRegexp(pattern string) (*regexp.Regexp, error) {
	var expression strings.Builder
	expression.WriteByte('^')
	escaped := false
	for _, r := range pattern {
		if escaped {
			expression.WriteString(regexp.QuoteMeta(string(r)))
			escaped = false
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case '*':
			expression.WriteString(".*")
		case '?':
			expression.WriteByte('.')
		default:
			expression.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	if escaped {
		expression.WriteString(`\\`)
	}
	expression.WriteByte('$')
	compiled, err := regexp.Compile(expression.String())
	if err != nil {
		return nil, fmt.Errorf("%w: invalid wildcard: %v", ErrInvalidQuery, err)
	}
	return compiled, nil
}

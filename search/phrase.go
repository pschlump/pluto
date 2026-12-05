/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import "fmt"

func (i *Index[ID]) compilePhraseLevels(fieldName string, levels []PhrasePosition) (*queryIterator, error) {
	combinations := 1
	for _, level := range levels {
		if len(level.Terms) > i.maxExpansions || combinations > i.maxExpansions/len(level.Terms) {
			return nil, fmt.Errorf("%w: multi-phrase combinations exceed limit %d", ErrInvalidQuery, i.maxExpansions)
		}
		combinations *= len(level.Terms)
	}
	field := i.fields[fieldName]
	if field == nil {
		result := newQueryIterator(len(i.documents), phraseQuery, i.k1, i.b)
		result.cursors = []postingCursor{{}}
		return result, nil
	}
	if field.kind != TextKind {
		return nil, fmt.Errorf("%w: Phrase requires text field %q", ErrInvalidQuery, fieldName)
	}
	alternatives := false
	for _, level := range levels {
		alternatives = alternatives || len(level.Terms) > 1
	}
	if !alternatives {
		terms := make([]string, len(levels))
		positions := make([]int, len(levels))
		for index, level := range levels {
			terms[index] = level.Terms[0]
			positions[index] = level.Position
		}
		return i.compileExactPhrase(field, terms, positions), nil
	}
	result := newQueryIterator(len(i.documents), booleanQuery, i.k1, i.b)
	result.minimumShould = 1
	terms := make([]string, len(levels))
	positions := make([]int, len(levels))
	var build func(int) error
	build = func(level int) error {
		if level == len(levels) {
			child := i.compileExactPhrase(field, terms, positions)
			result.children = append(result.children, booleanChild{occur: Should, iterator: child})
			return nil
		}
		positions[level] = levels[level].Position
		for _, term := range levels[level].Terms {
			terms[level] = term
			if err := build(level + 1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := build(0); err != nil {
		return nil, err
	}
	return result, nil
}

func (i *Index[ID]) compileExactPhrase(field *fieldData, terms []string, positions []int) *queryIterator {
	result := newQueryIterator(len(i.documents), phraseQuery, i.k1, i.b)
	result.field = field
	result.terms = append([]string(nil), terms...)
	result.phrasePositions = append([]int(nil), positions...)
	result.cursors = make([]postingCursor, len(terms))
	result.idfs = make([]float64, len(terms))
	for position, term := range terms {
		postings := field.postings[term]
		result.cursors[position].postings = postings
		result.idfs[position] = inverseDocumentFrequency(field.docCount, len(postings))
		if len(postings) < len(result.cursors[result.phraseBase].postings) {
			result.phraseBase = position
		}
	}
	result.phrasePostings = make([]posting, len(terms))
	result.phraseOffsets = make([]int, len(terms))
	return result
}

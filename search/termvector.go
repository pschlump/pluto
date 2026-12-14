/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"slices"

	"github.com/pschlump/pluto/analysis"
	"github.com/pschlump/pluto/edit_distance"
)

// TermOffset is a UTF-8 byte range in a stored field value.
type TermOffset struct {
	Start int
	End   int
}

// TermVectorEntry contains indexed frequency and positions. Offsets are populated
// when one stored field value and an offset-capable analyzer are available.
type TermVectorEntry struct {
	Term      string
	Frequency int
	Positions []int
	Offsets   []TermOffset
}

// TermVector returns a document field's lexicographically ordered term vector.
// The second result reports whether the document ID exists. Positions are copied;
// offsets are best-effort and remain nil for custom legacy or repeated values.
func (i *Index[ID]) TermVector(id ID, fieldName string) ([]TermVectorEntry, bool, error) {
	if i == nil {
		return nil, false, nil
	}
	documentNumber, found := i.ids[id]
	if !found {
		return nil, false, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, true, nil
	}
	if field.kind != TextKind && field.kind != KeywordKind {
		return nil, true, fmt.Errorf("%w: term vector requires text or keyword field %q", ErrInvalidField, fieldName)
	}
	result := make([]TermVectorEntry, 0, len(field.dictionary))
	for _, term := range field.dictionary {
		posting := findPosting(field.postings[term], documentNumber)
		if posting.frequency == 0 {
			continue
		}
		result = append(result, TermVectorEntry{
			Term: term, Frequency: posting.frequency, Positions: append([]int(nil), posting.positions...),
		})
	}
	i.addTermOffsets(documentNumber, field, result)
	return result, true, nil
}

func (i *Index[ID]) addTermOffsets(documentNumber int, field *fieldData, entries []TermVectorEntry) {
	var stored []Field
	for _, fieldValue := range i.documents[documentNumber].fields {
		if fieldValue.Name == field.name {
			stored = append(stored, fieldValue)
		}
	}
	if len(stored) != 1 {
		return
	}
	text := stored[0].Text
	var tokens []Token
	if field.kind == KeywordKind {
		tokens = analysis.KeywordTokenizer(text, nil)
	} else if field.analyzeTokens != nil {
		tokens = field.analyzeTokens(text)
	} else if field.defaultAnalysis {
		tokens = analysis.Standard().Analyze(text)
	} else {
		return
	}
	offsets := make(map[int][]TermOffset)
	position := -1
	for _, token := range tokens {
		position += token.PositionIncrement
		offsets[position] = append(offsets[position], TermOffset{Start: token.StartOffset, End: token.EndOffset})
	}
	for index := range entries {
		for _, position := range entries[index].Positions {
			entries[index].Offsets = append(entries[index].Offsets, offsets[position]...)
		}
	}
}

// MoreLikeThis selects up to ten source terms by TF-IDF weight, ORs them, excludes
// the source document, and returns at most k similar documents.
func (i *Index[ID]) MoreLikeThis(id ID, field string, k int) ([]Hit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	vector, found, err := i.TermVector(id, field)
	if err != nil || !found || len(vector) == 0 {
		return nil, err
	}
	fieldData := i.fields[field]
	slices.SortStableFunc(vector, func(a, b TermVectorEntry) int {
		aIDF := inverseDocumentFrequency(fieldData.docCount, len(fieldData.postings[a.Term]))
		bIDF := inverseDocumentFrequency(fieldData.docCount, len(fieldData.postings[b.Term]))
		aWeight := float64(a.Frequency) * aIDF
		bWeight := float64(b.Frequency) * bIDF
		if aWeight > bWeight {
			return -1
		}
		if aWeight < bWeight {
			return 1
		}
		if a.Term < b.Term {
			return -1
		}
		if a.Term > b.Term {
			return 1
		}
		return 0
	})
	vector = vector[:min(10, len(vector))]
	clauses := make([]Clause, len(vector))
	for position, entry := range vector {
		clauses[position] = ShouldClause(Term(field, entry.Term))
	}
	hits, err := i.Search(Boolean(clauses...), k+1)
	if err != nil {
		return nil, err
	}
	result := hits[:0]
	for _, hit := range hits {
		if hit.ID != id {
			result = append(result, hit)
		}
	}
	if len(result) > k {
		result = result[:k]
	}
	return result, nil
}

// Suggestion is one dictionary term with edit distance and document frequency.
type Suggestion struct {
	Term              string
	Distance          int
	DocumentFrequency int
}

// SuggestTerms returns spelling suggestions ordered by edit distance, descending
// document frequency, then term. k<=0 returns no suggestions.
func (i *Index[ID]) SuggestTerms(field, term string, maxEdits, k int) ([]Suggestion, error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	iterator, err := i.compileExpanded(Fuzzy(field, term, maxEdits))
	if err != nil {
		return nil, err
	}
	distances := make(map[string]int, len(iterator.terms))
	for _, candidate := range iterator.terms {
		distances[candidate] = edit_distance.Runes(term, candidate)
	}
	return rankedSuggestions(iterator.terms, i.fields[field], distances, k), nil
}

// Complete returns prefix-completion suggestions ordered by descending document
// frequency then term. Distances are zero.
func (i *Index[ID]) Complete(field, prefix string, k int) ([]Suggestion, error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	iterator, err := i.compileExpanded(Prefix(field, prefix))
	if err != nil {
		return nil, err
	}
	return rankedSuggestions(iterator.terms, i.fields[field], nil, k), nil
}

func rankedSuggestions(terms []string, field *fieldData, distances map[string]int, k int) []Suggestion {
	suggestions := make([]Suggestion, len(terms))
	for position, term := range terms {
		suggestions[position] = Suggestion{
			Term: term, Distance: distances[term], DocumentFrequency: len(field.postings[term]),
		}
	}
	slices.SortStableFunc(suggestions, func(a, b Suggestion) int {
		if a.Distance != b.Distance {
			return a.Distance - b.Distance
		}
		if a.DocumentFrequency != b.DocumentFrequency {
			return b.DocumentFrequency - a.DocumentFrequency
		}
		if a.Term < b.Term {
			return -1
		}
		if a.Term > b.Term {
			return 1
		}
		return 0
	})
	return suggestions[:min(k, len(suggestions))]
}

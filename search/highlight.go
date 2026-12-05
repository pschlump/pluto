/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pschlump/pluto/analysis"
)

// HighlightRequest selects a stored text/keyword field. Tags default to <em> and
// </em>. FragmentSize is in bytes and adjusted to UTF-8 boundaries; zero returns
// the whole field. MaxFragments zero defaults to 1. Character filters that change
// offsets before tokenization can make original-text highlighting unsuitable.
type HighlightRequest struct {
	Field        string
	PreTag       string
	PostTag      string
	FragmentSize int
	MaxFragments int
}

type highlightSpan struct {
	start int
	end   int
}

func (i *Index[ID]) highlightDocument(document Document[ID], query Query, requests []HighlightRequest) (map[string][]string, error) {
	if len(requests) == 0 {
		return nil, nil
	}
	result := make(map[string][]string)
	for _, request := range requests {
		if request.Field == "" || request.FragmentSize < 0 || request.MaxFragments < 0 {
			return nil, fmt.Errorf("%w: invalid highlight request", ErrInvalidConfig)
		}
		var text string
		found := false
		for _, field := range document.Fields {
			if field.Name == request.Field {
				text = field.Text
				found = true
				break
			}
		}
		if !found {
			continue
		}
		field := i.fields[request.Field]
		if field == nil || field.kind != TextKind && field.kind != KeywordKind {
			return nil, fmt.Errorf("%w: highlight requires text or keyword field %q", ErrInvalidField, request.Field)
		}
		terms, err := i.highlightTerms(query, request.Field)
		if err != nil || len(terms) == 0 {
			return nil, err
		}
		var tokens []Token
		if field.kind == KeywordKind {
			tokens = analysis.KeywordTokenizer(text, nil)
		} else if field.analyzeTokens != nil {
			tokens = field.analyzeTokens(text)
		} else if field.defaultAnalysis {
			tokens = analysis.Standard().Analyze(text)
		} else {
			return nil, fmt.Errorf("%w: highlighting custom legacy analyzer for %q requires AnalyzeTokens", ErrInvalidField, request.Field)
		}
		var spans []highlightSpan
		for _, token := range tokens {
			if _, matches := terms[token.Term]; !matches {
				continue
			}
			if token.StartOffset < 0 || token.EndOffset > len(text) || token.StartOffset >= token.EndOffset {
				return nil, fmt.Errorf("%w: invalid highlight offsets for %q", ErrInvalidField, request.Field)
			}
			spans = append(spans, highlightSpan{start: token.StartOffset, end: token.EndOffset})
		}
		if len(spans) == 0 {
			continue
		}
		slices.SortStableFunc(spans, func(a, b highlightSpan) int { return a.start - b.start })
		spans = mergeHighlightSpans(spans)
		preTag, postTag := request.PreTag, request.PostTag
		if preTag == "" {
			preTag = "<em>"
		}
		if postTag == "" {
			postTag = "</em>"
		}
		fragments := highlightFragments(text, spans, request.FragmentSize)
		maximum := request.MaxFragments
		if maximum == 0 {
			maximum = 1
		}
		fragments = fragments[:min(maximum, len(fragments))]
		for _, fragment := range fragments {
			result[request.Field] = append(result[request.Field], renderHighlight(text, fragment, spans, preTag, postTag))
		}
	}
	return result, nil
}

func (i *Index[ID]) highlightTerms(query Query, fieldName string) (map[string]struct{}, error) {
	terms := make(map[string]struct{})
	var collect func(Query) error
	collect = func(query Query) error {
		switch query.kind {
		case termQuery:
			if query.field == fieldName {
				terms[query.text] = struct{}{}
			}
		case matchQuery, phraseQuery:
			if query.field == fieldName {
				field := i.fields[fieldName]
				if field != nil {
					if field.kind == KeywordKind {
						terms[query.text] = struct{}{}
					} else {
						for _, term := range field.terms(query.text) {
							terms[term] = struct{}{}
						}
					}
				}
			}
		case multiPhraseQuery:
			if query.field == fieldName {
				for _, level := range query.phrase {
					for _, term := range level.Terms {
						terms[term] = struct{}{}
					}
				}
			}
		case prefixQuery, wildcardQuery, regexpQuery, fuzzyQuery, termRangeQuery:
			if query.field == fieldName {
				iterator, err := i.compileExpanded(query)
				if err != nil {
					return err
				}
				for _, term := range iterator.terms {
					terms[term] = struct{}{}
				}
			}
		case booleanQuery:
			for _, clause := range query.clauses {
				if clause.Occur != MustNot {
					if err := collect(clause.Query); err != nil {
						return err
					}
				}
			}
		case disMaxQuery, constantScoreQuery, boostQuery:
			for _, child := range query.queries {
				if err := collect(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return terms, collect(query)
}

func mergeHighlightSpans(spans []highlightSpan) []highlightSpan {
	result := spans[:0]
	for _, span := range spans {
		if len(result) != 0 && span.start <= result[len(result)-1].end {
			result[len(result)-1].end = max(result[len(result)-1].end, span.end)
			continue
		}
		result = append(result, span)
	}
	return result
}

func highlightFragments(text string, spans []highlightSpan, size int) []highlightSpan {
	if size <= 0 || len(text) <= size {
		return []highlightSpan{{start: 0, end: len(text)}}
	}
	fragments := make([]highlightSpan, 0, len(spans))
	for _, span := range spans {
		start := max(0, span.start-size/3)
		end := min(len(text), start+size)
		for start > 0 && !utf8.RuneStart(text[start]) {
			start--
		}
		for end < len(text) && !utf8.RuneStart(text[end]) {
			end++
		}
		if len(fragments) != 0 && start <= fragments[len(fragments)-1].end {
			fragments[len(fragments)-1].end = max(fragments[len(fragments)-1].end, end)
		} else {
			fragments = append(fragments, highlightSpan{start: start, end: end})
		}
	}
	return fragments
}

func renderHighlight(text string, fragment highlightSpan, spans []highlightSpan, preTag, postTag string) string {
	var result strings.Builder
	position := fragment.start
	for _, span := range spans {
		if span.end <= fragment.start {
			continue
		}
		if span.start >= fragment.end {
			break
		}
		start, end := max(span.start, fragment.start), min(span.end, fragment.end)
		result.WriteString(text[position:start])
		result.WriteString(preTag)
		result.WriteString(text[start:end])
		result.WriteString(postTag)
		position = end
	}
	result.WriteString(text[position:fragment.end])
	return result.String()
}

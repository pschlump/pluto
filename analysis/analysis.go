/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package analysis provides composable character filters, tokenizers, and token
// filters for full-text indexing and queries. Tokens carry terms, UTF-8 byte
// offsets, position increments, position lengths, and types. A zero position
// increment represents another term at the preceding token's position.
//
// Pipeline.AnalyzeInto reuses caller token storage when capacity and the selected
// filters permit it. Filters may allocate replacement strings or larger token
// slices. Offsets refer to the text after character filters; character filters
// currently do not maintain a mapping to the original input.
package analysis

// Token is one analyzed term and its source metadata. StartOffset and EndOffset
// are UTF-8 byte offsets, with EndOffset exclusive. PositionIncrement normally
// starts at 1. PositionLength is 1 for ordinary tokens and greater than 1 for
// synonyms or shingles spanning multiple positions.
type Token struct {
	Term              string
	StartOffset       int
	EndOffset         int
	PositionIncrement int
	PositionLength    int
	Type              string
}

// CharFilter rewrites input before tokenization.
type CharFilter func(text string) string

// Tokenizer converts text to tokens, appending to dst. Implementations must not
// retain text or dst after return.
type Tokenizer func(text string, dst []Token) []Token

// TokenFilter transforms a token slice. Filters may reuse or replace the slice.
type TokenFilter func(tokens []Token) []Token

// Pipeline applies character filters in order, one tokenizer, then token filters
// in order. Its zero value uses UnicodeWordsTokenizer with no filters.
type Pipeline struct {
	charFilters []CharFilter
	tokenizer   Tokenizer
	filters     []TokenFilter
}

// New constructs a pipeline. A nil tokenizer selects UnicodeWordsTokenizer.
// Filter slices are copied.
func New(tokenizer Tokenizer, filters ...TokenFilter) Pipeline {
	return NewWithCharFilters(nil, tokenizer, filters...)
}

// NewWithCharFilters constructs a pipeline with character filters.
func NewWithCharFilters(charFilters []CharFilter, tokenizer Tokenizer, filters ...TokenFilter) Pipeline {
	if tokenizer == nil {
		tokenizer = UnicodeWordsTokenizer
	}
	return Pipeline{
		charFilters: append([]CharFilter(nil), charFilters...), tokenizer: tokenizer,
		filters: append([]TokenFilter(nil), filters...),
	}
}

// Standard returns Unicode word tokenization followed by Unicode lowercase.
func Standard() Pipeline { return New(UnicodeWordsTokenizer, LowerCaseFilter()) }

// Analyze applies the pipeline to text. The returned tokens are caller-owned.
func (p Pipeline) Analyze(text string) []Token { return p.AnalyzeInto(text, nil) }

// AnalyzeInto applies the pipeline using dst's spare capacity for token structs.
// Character filters and token filters may allocate. The input is not retained.
func (p Pipeline) AnalyzeInto(text string, dst []Token) []Token {
	for _, filter := range p.charFilters {
		if filter != nil {
			text = filter(text)
		}
	}
	tokenizer := p.tokenizer
	if tokenizer == nil {
		tokenizer = UnicodeWordsTokenizer
	}
	tokens := tokenizer(text, dst[:0])
	for _, filter := range p.filters {
		if filter != nil {
			tokens = filter(tokens)
		}
	}
	return tokens
}

// Terms returns token terms in analyzed order, including same-position synonyms.
func Terms(tokens []Token) []string {
	terms := make([]string, len(tokens))
	for position, token := range tokens {
		terms[position] = token.Term
	}
	return terms
}

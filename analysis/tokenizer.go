/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package analysis

import (
	"strings"
	"unicode"
)

// UnicodeWordsTokenizer splits at runes that are not Unicode letters or numbers.
// It preserves case and reports original UTF-8 byte offsets. Combining marks are
// separators; this is deliberately not UAX #29 word segmentation.
func UnicodeWordsTokenizer(text string, dst []Token) []Token {
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		dst = append(dst, Token{
			Term: text[start:end], StartOffset: start, EndOffset: end,
			PositionIncrement: 1, PositionLength: 1, Type: "word",
		})
		start = -1
	}
	for offset, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			if start < 0 {
				start = offset
			}
		} else {
			flush(offset)
		}
	}
	flush(len(text))
	return dst
}

// WhitespaceTokenizer splits at Unicode whitespace and preserves all other runes
// and their case. Offsets are UTF-8 byte offsets.
func WhitespaceTokenizer(text string, dst []Token) []Token {
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		dst = append(dst, Token{
			Term: text[start:end], StartOffset: start, EndOffset: end,
			PositionIncrement: 1, PositionLength: 1, Type: "word",
		})
		start = -1
	}
	for offset, r := range text {
		if unicode.IsSpace(r) {
			flush(offset)
		} else if start < 0 {
			start = offset
		}
	}
	flush(len(text))
	return dst
}

// KeywordTokenizer emits the entire nonempty input as one token.
func KeywordTokenizer(text string, dst []Token) []Token {
	if text == "" {
		return dst
	}
	return append(dst, Token{
		Term: text, StartOffset: 0, EndOffset: len(text),
		PositionIncrement: 1, PositionLength: 1, Type: "keyword",
	})
}

// ReplaceCharFilter applies strings.ReplaceAll before tokenization. Offsets in
// the resulting tokens refer to the replacement text, not the original input.
func ReplaceCharFilter(old, replacement string) CharFilter {
	return func(text string) string { return strings.ReplaceAll(text, old, replacement) }
}

// MapRunesCharFilter maps individual runes before tokenization. Unmapped runes
// are preserved. The mapping is copied during construction.
func MapRunesCharFilter(mapping map[rune]rune) CharFilter {
	copied := make(map[rune]rune, len(mapping))
	for from, to := range mapping {
		copied[from] = to
	}
	return func(text string) string {
		return strings.Map(func(r rune) rune {
			if replacement, exists := copied[r]; exists {
				return replacement
			}
			return r
		}, text)
	}
}

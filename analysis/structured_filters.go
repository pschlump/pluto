/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package analysis

import (
	"fmt"
	"slices"
	"strings"
)

// ShingleFilter creates token shingles of exactly size adjacent positions.
// Shingles do not cross position gaps or same-position synonym alternatives.
// When includeUnigrams is true, originals are emitted before each same-position
// shingle. Separator joins the original terms.
func ShingleFilter(size int, separator string, includeUnigrams bool) (TokenFilter, error) {
	if size < 2 {
		return nil, fmt.Errorf("analysis: shingle size must be at least 2, got %d", size)
	}
	return func(tokens []Token) []Token {
		result := make([]Token, 0, len(tokens)*2)
		for start := range tokens {
			original := tokens[start]
			if includeUnigrams {
				result = append(result, original)
			}
			if start+size > len(tokens) {
				continue
			}
			contiguous := true
			parts := make([]string, size)
			for offset := range size {
				part := tokens[start+offset]
				if offset != 0 && part.PositionIncrement != 1 {
					contiguous = false
					break
				}
				parts[offset] = part.Term
			}
			if !contiguous {
				continue
			}
			increment := original.PositionIncrement
			if includeUnigrams {
				increment = 0
			}
			result = append(result, Token{
				Term:        strings.Join(parts, separator),
				StartOffset: original.StartOffset, EndOffset: tokens[start+size-1].EndOffset,
				PositionIncrement: increment, PositionLength: size, Type: "shingle",
			})
		}
		return result
	}, nil
}

// NGramFilter emits all rune-based substrings with lengths in [minimum,maximum]
// at each token's position. Generated tokens have precise UTF-8 byte offsets.
// Terms too short to produce an n-gram leave a position gap.
func NGramFilter(minimum, maximum int) (TokenFilter, error) {
	if minimum <= 0 || maximum < minimum {
		return nil, fmt.Errorf("analysis: invalid n-gram range %d..%d", minimum, maximum)
	}
	return func(tokens []Token) []Token {
		result := make([]Token, 0, len(tokens)*2)
		removedIncrement := 0
		for _, original := range tokens {
			runes := []rune(original.Term)
			offsets := make([]int, 0, len(runes)+1)
			for offset := range original.Term {
				offsets = append(offsets, offset)
			}
			offsets = append(offsets, len(original.Term))
			generated := 0
			for length := minimum; length <= maximum && length <= len(runes); length++ {
				for start := 0; start+length <= len(runes); start++ {
					increment := 0
					if generated == 0 {
						increment = original.PositionIncrement + removedIncrement
						removedIncrement = 0
					}
					result = append(result, Token{
						Term:              string(runes[start : start+length]),
						StartOffset:       original.StartOffset + offsets[start],
						EndOffset:         original.StartOffset + offsets[start+length],
						PositionIncrement: increment, PositionLength: original.PositionLength,
						Type: "ngram",
					})
					generated++
				}
			}
			if generated == 0 {
				removedIncrement += original.PositionIncrement
			}
		}
		return result
	}, nil
}

type synonymRule struct {
	input        []string
	alternatives [][]string
}

// SynonymFilter expands single- or multi-token phrases. Rule keys are input
// phrases split on whitespace; values are alternative token phrases. Every
// alternative must have the same token count as its input so phrase positions
// remain unambiguous. Alternatives are sorted and emitted deterministically.
// Unequal-length token graphs are deliberately rejected.
func SynonymFilter(rules map[string][][]string) (TokenFilter, error) {
	byKey := make(map[string]synonymRule, len(rules))
	maximum := 0
	for inputText, alternatives := range rules {
		input := strings.Fields(inputText)
		if len(input) == 0 {
			return nil, fmt.Errorf("analysis: empty synonym input")
		}
		if len(input) > maximum {
			maximum = len(input)
		}
		rule := synonymRule{input: input}
		for _, alternative := range alternatives {
			if len(alternative) != len(input) || len(alternative) == 0 {
				return nil, fmt.Errorf("analysis: synonym %q must have %d tokens", inputText, len(input))
			}
			for _, term := range alternative {
				if term == "" {
					return nil, fmt.Errorf("analysis: synonym %q contains an empty term", inputText)
				}
			}
			rule.alternatives = append(rule.alternatives, append([]string(nil), alternative...))
		}
		slices.SortFunc(rule.alternatives, func(a, b []string) int {
			return strings.Compare(strings.Join(a, "\x00"), strings.Join(b, "\x00"))
		})
		byKey[strings.Join(input, "\x00")] = rule
	}
	return func(tokens []Token) []Token {
		result := make([]Token, 0, len(tokens)*2)
		for start := 0; start < len(tokens); {
			matched := synonymRule{}
			for length := min(maximum, len(tokens)-start); length > 0; length-- {
				keyParts := make([]string, length)
				valid := true
				for offset := range length {
					if offset != 0 && tokens[start+offset].PositionIncrement != 1 {
						valid = false
						break
					}
					keyParts[offset] = tokens[start+offset].Term
				}
				if !valid {
					continue
				}
				if rule, exists := byKey[strings.Join(keyParts, "\x00")]; exists {
					matched = rule
					break
				}
			}
			if len(matched.input) == 0 {
				result = append(result, tokens[start])
				start++
				continue
			}
			length := len(matched.input)
			for offset := range length {
				for alternative := -1; alternative < len(matched.alternatives); alternative++ {
					token := tokens[start+offset]
					if alternative >= 0 {
						token.Term = matched.alternatives[alternative][offset]
						token.Type = "synonym"
						token.PositionIncrement = 0
					}
					if offset == 0 {
						token.PositionLength = length
					}
					token.StartOffset = tokens[start].StartOffset
					token.EndOffset = tokens[start+length-1].EndOffset
					result = append(result, token)
				}
			}
			start += length
		}
		return result
	}, nil
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package analysis

import (
	"strings"
	"unicode"
)

// LowerCaseFilter maps Unicode letters to lowercase without changing positions.
func LowerCaseFilter() TokenFilter {
	return func(tokens []Token) []Token {
		for position := range tokens {
			tokens[position].Term = strings.ToLower(tokens[position].Term)
		}
		return tokens
	}
}

// TrimFilter removes whitespace around terms and drops empty results while
// preserving position gaps left by removed tokens.
func TrimFilter() TokenFilter {
	forPosition := func(tokens []Token) []Token {
		for position := range tokens {
			tokens[position].Term = strings.TrimSpace(tokens[position].Term)
		}
		return tokens
	}
	return func(tokens []Token) []Token {
		return removeTokens(forPosition(tokens), func(token Token) bool { return token.Term != "" })
	}
}

// StopWordsFilter removes case-sensitive terms and adds their position
// increments to the next retained token. Apply LowerCaseFilter first for
// case-insensitive stop words.
func StopWordsFilter(words ...string) TokenFilter {
	stop := make(map[string]struct{}, len(words))
	for _, word := range words {
		stop[word] = struct{}{}
	}
	return func(tokens []Token) []Token {
		return removeTokens(tokens, func(token Token) bool {
			_, found := stop[token.Term]
			return !found
		})
	}
}

// LengthFilter retains terms whose UTF-8 rune count is in [minimum,maximum].
// A nonpositive maximum means no upper limit. Removed terms leave position gaps.
func LengthFilter(minimum, maximum int) TokenFilter {
	return func(tokens []Token) []Token {
		return removeTokens(tokens, func(token Token) bool {
			length := len([]rune(token.Term))
			return length >= minimum && (maximum <= 0 || length <= maximum)
		})
	}
}

func removeTokens(tokens []Token, keep func(Token) bool) []Token {
	result := tokens[:0]
	removedIncrement := 0
	for _, token := range tokens {
		if !keep(token) {
			removedIncrement += token.PositionIncrement
			continue
		}
		if removedIncrement != 0 {
			token.PositionIncrement += removedIncrement
			removedIncrement = 0
		}
		result = append(result, token)
	}
	return result
}

// ASCIIFoldFilter maps common precomposed Latin letters to ASCII and removes
// combining marks. It is a deliberately dependency-free subset, not complete
// Unicode normalization or locale-specific folding.
func ASCIIFoldFilter() TokenFilter {
	return func(tokens []Token) []Token {
		for position := range tokens {
			tokens[position].Term = foldASCII(tokens[position].Term)
		}
		return tokens
	}
}

var asciiFolder = strings.NewReplacer(
	"À", "A", "Á", "A", "Â", "A", "Ã", "A", "Ä", "A", "Å", "A", "Ā", "A", "Ă", "A", "Ą", "A",
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ā", "a", "ă", "a", "ą", "a",
	"Æ", "AE", "æ", "ae", "Ç", "C", "Ć", "C", "Ĉ", "C", "Ċ", "C", "Č", "C",
	"ç", "c", "ć", "c", "ĉ", "c", "ċ", "c", "č", "c", "Ð", "D", "ð", "d",
	"È", "E", "É", "E", "Ê", "E", "Ë", "E", "Ē", "E", "Ĕ", "E", "Ė", "E", "Ę", "E", "Ě", "E",
	"è", "e", "é", "e", "ê", "e", "ë", "e", "ē", "e", "ĕ", "e", "ė", "e", "ę", "e", "ě", "e",
	"Ì", "I", "Í", "I", "Î", "I", "Ï", "I", "Ĩ", "I", "Ī", "I", "Ĭ", "I", "Į", "I", "İ", "I",
	"ì", "i", "í", "i", "î", "i", "ï", "i", "ĩ", "i", "ī", "i", "ĭ", "i", "į", "i", "ı", "i",
	"Ñ", "N", "Ń", "N", "Ņ", "N", "Ň", "N", "ñ", "n", "ń", "n", "ņ", "n", "ň", "n",
	"Ò", "O", "Ó", "O", "Ô", "O", "Õ", "O", "Ö", "O", "Ø", "O", "Ō", "O", "Ŏ", "O", "Ő", "O",
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ō", "o", "ŏ", "o", "ő", "o",
	"Œ", "OE", "œ", "oe", "ß", "ss", "Þ", "TH", "þ", "th",
	"Ù", "U", "Ú", "U", "Û", "U", "Ü", "U", "Ũ", "U", "Ū", "U", "Ŭ", "U", "Ů", "U", "Ű", "U", "Ų", "U",
	"ù", "u", "ú", "u", "û", "u", "ü", "u", "ũ", "u", "ū", "u", "ŭ", "u", "ů", "u", "ű", "u", "ų", "u",
	"Ý", "Y", "Ÿ", "Y", "Ŷ", "Y", "ý", "y", "ÿ", "y", "ŷ", "y", "Ź", "Z", "Ż", "Z", "Ž", "Z",
	"ź", "z", "ż", "z", "ž", "z",
)

func foldASCII(text string) string {
	text = asciiFolder.Replace(text)
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, text)
}

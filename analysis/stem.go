/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package analysis

import "strings"

// PorterStem applies the original Porter English stemming algorithm to one
// lowercase-or-mixed-case token. It lowercases before stemming.
func PorterStem(term string) string {
	word := []rune(strings.ToLower(term))
	if len(word) <= 2 {
		return string(word)
	}
	word = porterStep1a(word)
	word = porterStep1b(word)
	word = porterStep1c(word)
	word = porterSuffix(word, 2, []suffixRule{
		{"ational", "ate"}, {"tional", "tion"}, {"enci", "ence"}, {"anci", "ance"},
		{"izer", "ize"}, {"bli", "ble"}, {"alli", "al"}, {"entli", "ent"},
		{"eli", "e"}, {"ousli", "ous"}, {"ization", "ize"}, {"ation", "ate"},
		{"ator", "ate"}, {"alism", "al"}, {"iveness", "ive"}, {"fulness", "ful"},
		{"ousness", "ous"}, {"aliti", "al"}, {"iviti", "ive"}, {"biliti", "ble"}, {"logi", "log"},
	}, 0)
	word = porterSuffix(word, 3, []suffixRule{
		{"icate", "ic"}, {"ative", ""}, {"alize", "al"}, {"iciti", "ic"},
		{"ical", "ic"}, {"ful", ""}, {"ness", ""},
	}, 0)
	word = porterSuffix(word, 4, []suffixRule{
		{"al", ""}, {"ance", ""}, {"ence", ""}, {"er", ""}, {"ic", ""},
		{"able", ""}, {"ible", ""}, {"ant", ""}, {"ement", ""}, {"ment", ""},
		{"ent", ""}, {"ion", ""}, {"ou", ""}, {"ism", ""}, {"ate", ""},
		{"iti", ""}, {"ous", ""}, {"ive", ""}, {"ize", ""},
	}, 1)
	if hasSuffix(word, "e") {
		stem := word[:len(word)-1]
		measure := porterMeasure(stem)
		if measure > 1 || measure == 1 && !porterCVC(stem) {
			word = stem
		}
	}
	if porterMeasure(word) > 1 && hasSuffix(word, "ll") {
		word = word[:len(word)-1]
	}
	return string(word)
}

// PorterStemmerFilter applies PorterStem to each token without changing its
// position or offset metadata.
func PorterStemmerFilter() TokenFilter {
	return func(tokens []Token) []Token {
		for position := range tokens {
			tokens[position].Term = PorterStem(tokens[position].Term)
		}
		return tokens
	}
}

type suffixRule struct {
	suffix      string
	replacement string
}

func porterStep1a(word []rune) []rune {
	switch {
	case hasSuffix(word, "sses"):
		return replaceSuffix(word, "sses", "ss")
	case hasSuffix(word, "ies"):
		return replaceSuffix(word, "ies", "i")
	case hasSuffix(word, "ss"):
		return word
	case hasSuffix(word, "s"):
		return word[:len(word)-1]
	default:
		return word
	}
}

func porterStep1b(word []rune) []rune {
	if hasSuffix(word, "eed") {
		stem := word[:len(word)-3]
		if porterMeasure(stem) > 0 {
			return word[:len(word)-1]
		}
		return word
	}
	for _, suffix := range []string{"ed", "ing"} {
		if !hasSuffix(word, suffix) {
			continue
		}
		stem := word[:len(word)-len([]rune(suffix))]
		if !porterHasVowel(stem) {
			return word
		}
		word = stem
		if hasSuffix(word, "at") || hasSuffix(word, "bl") || hasSuffix(word, "iz") {
			return append(word, 'e')
		}
		if porterDoubleConsonant(word) {
			last := word[len(word)-1]
			if last != 'l' && last != 's' && last != 'z' {
				return word[:len(word)-1]
			}
		}
		if porterMeasure(word) == 1 && porterCVC(word) {
			return append(word, 'e')
		}
		return word
	}
	return word
}

func porterStep1c(word []rune) []rune {
	if hasSuffix(word, "y") && porterHasVowel(word[:len(word)-1]) {
		word = append([]rune(nil), word...)
		word[len(word)-1] = 'i'
	}
	return word
}

func porterSuffix(word []rune, step int, rules []suffixRule, minimumMeasure int) []rune {
	for _, rule := range rules {
		if !hasSuffix(word, rule.suffix) {
			continue
		}
		stem := word[:len(word)-len([]rune(rule.suffix))]
		if step == 4 && rule.suffix == "ion" && (len(stem) == 0 || stem[len(stem)-1] != 's' && stem[len(stem)-1] != 't') {
			return word
		}
		threshold := 0
		if step == 4 {
			threshold = 1
		}
		if minimumMeasure != 0 {
			threshold = minimumMeasure
		}
		if porterMeasure(stem) > threshold {
			return append(stem, []rune(rule.replacement)...)
		}
		return word
	}
	return word
}

func porterConsonant(word []rune, position int) bool {
	switch word[position] {
	case 'a', 'e', 'i', 'o', 'u':
		return false
	case 'y':
		if position == 0 {
			return true
		}
		return !porterConsonant(word, position-1)
	default:
		return true
	}
}

func porterMeasure(word []rune) int {
	measure := 0
	previousVowel := false
	for position := range word {
		consonant := porterConsonant(word, position)
		if previousVowel && consonant {
			measure++
		}
		previousVowel = !consonant
	}
	return measure
}

func porterHasVowel(word []rune) bool {
	for position := range word {
		if !porterConsonant(word, position) {
			return true
		}
	}
	return false
}

func porterDoubleConsonant(word []rune) bool {
	if len(word) < 2 || word[len(word)-1] != word[len(word)-2] {
		return false
	}
	return porterConsonant(word, len(word)-1)
}

func porterCVC(word []rune) bool {
	if len(word) < 3 || !porterConsonant(word, len(word)-1) || porterConsonant(word, len(word)-2) || !porterConsonant(word, len(word)-3) {
		return false
	}
	switch word[len(word)-1] {
	case 'w', 'x', 'y':
		return false
	}
	return true
}

func hasSuffix(word []rune, suffix string) bool {
	runes := []rune(suffix)
	if len(runes) > len(word) {
		return false
	}
	for position, r := range runes {
		if word[len(word)-len(runes)+position] != r {
			return false
		}
	}
	return true
}

func replaceSuffix(word []rune, suffix, replacement string) []rune {
	stem := word[:len(word)-len([]rune(suffix))]
	return append(stem, []rune(replacement)...)
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package bm25

import (
	"strings"
	"unicode"
)

// UnicodeWords splits text at every rune that is not a Unicode letter or
// number and maps letters to lowercase. Empty tokens are never returned.
// Combining marks are separators under this deliberately small analyzer.
func UnicodeWords(text string) []string {
	var result []string
	var word strings.Builder
	flush := func() {
		if word.Len() == 0 {
			return
		}
		result = append(result, word.String())
		word.Reset()
	}
	for _, r := range text {
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			flush()
			continue
		}
		word.WriteRune(unicode.ToLower(r))
	}
	flush()
	return result
}

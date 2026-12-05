/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package edit_distance computes Levenshtein insertion, deletion, and
// substitution distance. Runes treats UTF-8 text as Unicode code points; Bytes
// treats arbitrary input as bytes. Invalid UTF-8 follows Go's range conversion
// to RuneError. Both functions use two dynamic-programming rows and O(min(m,n))
// memory with O(mn) time.
package edit_distance

// Runes returns the Levenshtein distance between UTF-8 strings by code point.
func Runes(a, b string) int {
	return distance([]rune(a), []rune(b))
}

// Bytes returns the Levenshtein distance between arbitrary byte slices.
func Bytes(a, b []byte) int {
	return distance(a, b)
}

// ByteStrings returns byte-based distance without requiring slice conversions.
func ByteStrings(a, b string) int {
	return distance([]byte(a), []byte(b))
}

func distance[Element comparable](a, b []Element) int {
	if len(a) > len(b) {
		a, b = b, a
	}
	previous := make([]int, len(a)+1)
	current := make([]int, len(a)+1)
	for index := range previous {
		previous[index] = index
	}
	for row, right := range b {
		current[0] = row + 1
		for column, left := range a {
			cost := 0
			if left != right {
				cost = 1
			}
			current[column+1] = min(previous[column]+cost, previous[column+1]+1, current[column]+1)
		}
		previous, current = current, previous
	}
	return previous[len(a)]
}

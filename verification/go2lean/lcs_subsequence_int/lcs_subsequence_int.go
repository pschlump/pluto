// Package lcs_subsequence_int provides concrete int-sequence wrappers for go2lean.
package lcs_subsequence_int

import "github.com/pschlump/pluto/lcs_subsequence"

func SubsequenceInt(a, b []int) []int {
	return lcs_subsequence.Subsequence(a, b)
}

// go2lean:spec SubsequenceInt
func SpecSubsequenceInt(a, b []int, got []int) bool {
	return len(got) == lcs_subsequence.Length(a, b) && isSubsequence(got, a) && isSubsequence(got, b)
}

func isSubsequence(sub, whole []int) bool {
	position := 0
	for _, value := range whole {
		if position < len(sub) && value == sub[position] {
			position++
		}
	}
	return position == len(sub)
}

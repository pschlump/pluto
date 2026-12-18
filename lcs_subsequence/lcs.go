// Package lcs_subsequence computes longest common subsequences.
package lcs_subsequence

// Length returns the length of a longest common subsequence of a and b.
// Elements are compared with ==. Neither input is modified.
func Length[T comparable](a, b []T) int {
	return LengthFunc(a, b, func(x, y T) bool { return x == y })
}

// LengthFunc returns the length of a longest common subsequence of a and b,
// using equal to compare elements. It panics if equal is nil. Neither input is
// modified. Working space is O(min(len(a), len(b))).
func LengthFunc[T any](a, b []T, equal func(a, b T) bool) int {
	if equal == nil {
		panic("lcs_subsequence: nil equality function")
	}
	if len(b) > len(a) {
		a, b = b, a
	}
	if len(b) == 0 {
		return 0
	}

	previous := make([]int, len(b)+1)
	current := make([]int, len(b)+1)
	for i := range a {
		current[0] = 0
		for j := range b {
			if equal(a[i], b[j]) {
				current[j+1] = previous[j] + 1
			} else if previous[j+1] > current[j] {
				current[j+1] = previous[j+1]
			} else {
				current[j+1] = current[j]
			}
		}
		previous, current = current, previous
	}
	return previous[len(b)]
}

// Subsequence returns a longest common subsequence of a and b. Elements are
// compared with ==. Neither input is modified.
func Subsequence[T comparable](a, b []T) []T {
	return SubsequenceFunc(a, b, func(x, y T) bool { return x == y })
}

// SubsequenceFunc returns a longest common subsequence of a and b, using equal
// to compare elements. It panics if equal is nil. Neither input is modified.
// The result contains values from a; empty inputs or disjoint inputs produce an
// empty result.
//
// Hirschberg's algorithm uses O(min(len(a), len(b))) working space for length
// calculations and O(len(b)) reusable working space during reconstruction.
// Among equally good recursive partitions, the smallest split in b is chosen;
// base cases select the earliest match. These rules make the result
// deterministic without promising any other lexicographic ordering.
func SubsequenceFunc[T any](a, b []T, equal func(a, b T) bool) []T {
	if equal == nil {
		panic("lcs_subsequence: nil equality function")
	}
	if len(a) == 0 || len(b) == 0 {
		return nil
	}

	scratch := make([]int, 3*(len(b)+1))
	result := make([]T, 0)
	appendSubsequence(a, b, equal, scratch, &result)
	return result
}

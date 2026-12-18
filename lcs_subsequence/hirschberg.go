package lcs_subsequence

func appendSubsequence[T any](a, b []T, equal func(a, b T) bool, scratch []int, result *[]T) {
	if len(a) == 0 || len(b) == 0 {
		return
	}
	if len(a) == 1 {
		for _, value := range b {
			if equal(a[0], value) {
				*result = append(*result, a[0])
				return
			}
		}
		return
	}
	if len(b) == 1 {
		for _, value := range a {
			if equal(value, b[0]) {
				*result = append(*result, value)
				return
			}
		}
		return
	}

	mid := len(a) / 2
	width := len(b) + 1
	left := scratch[:width]
	work := scratch[width : 2*width]
	right := scratch[2*width : 3*width]
	fillLengths(a[:mid], b, equal, left, work)
	fillReverseLengths(a[mid:], b, equal, right, work)

	split, best := 0, -1
	for j := 0; j <= len(b); j++ {
		score := left[j] + right[len(b)-j]
		if score > best {
			split, best = j, score
		}
	}

	appendSubsequence(a[:mid], b[:split], equal, scratch, result)
	appendSubsequence(a[mid:], b[split:], equal, scratch, result)
}

func fillLengths[T any](a, b []T, equal func(a, b T) bool, destination, work []int) {
	previous, current := work, destination
	clear(previous)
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
	copy(destination, previous)
}

func fillReverseLengths[T any](a, b []T, equal func(a, b T) bool, destination, work []int) {
	previous, current := work, destination
	clear(previous)
	for i := len(a) - 1; i >= 0; i-- {
		current[0] = 0
		for j := 1; j <= len(b); j++ {
			if equal(a[i], b[len(b)-j]) {
				current[j] = previous[j-1] + 1
			} else if previous[j] > current[j-1] {
				current[j] = previous[j]
			} else {
				current[j] = current[j-1]
			}
		}
		previous, current = current, previous
	}
	copy(destination, previous)
}

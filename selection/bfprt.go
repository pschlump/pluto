/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package selection

func selectBFPRT[T any](data []T, low, high, k int, cmpFn func(a, b T) int) T {
	for high-low >= insertionSortCutoff {
		pivot := data[medianOfMedians(data, low, high, cmpFn)]
		lower, upper := partition3(data, low, high, pivot, cmpFn)
		switch {
		case k < lower:
			high = lower - 1
		case k > upper:
			low = upper + 1
		default:
			return data[k]
		}
	}
	insertionSort(data, low, high, cmpFn)
	return data[k]
}

func medianOfMedians[T any](data []T, low, high int, cmpFn func(a, b T) int) int {
	count := high - low + 1
	if count <= 5 {
		insertionSort(data, low, high, cmpFn)
		return low + count/2
	}
	medians := 0
	for group := low; group <= high; group += 5 {
		end := min(group+4, high)
		insertionSort(data, group, end, cmpFn)
		median := group + (end-group)/2
		data[low+medians], data[median] = data[median], data[low+medians]
		medians++
	}
	return medianOfMedians(data, low, low+medians-1, cmpFn)
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package selection

import "cmp"

const introPartitionBudget = 8

// SelectIntro rearranges data in place and returns its zero-based kth smallest
// element. It starts with median-of-three/ninther quickselect and switches to
// BFPRT after at most eight cheap-pivot partitions. Selection takes O(n) time in
// the worst case and O(log n) stack space. An invalid k returns the zero value
// and ErrIndex without modifying data.
func SelectIntro[T cmp.Ordered](data []T, k int) (T, error) {
	return SelectIntroFunc(data, k, cmp.Compare[T])
}

// SelectIntroFunc is SelectIntro with a caller-supplied comparison function.
// It panics if cmpFn is nil.
func SelectIntroFunc[T any](data []T, k int, cmpFn func(a, b T) int) (T, error) {
	if cmpFn == nil {
		panic("selection: SelectIntroFunc called with a nil comparison function")
	}
	if k < 0 || k >= len(data) {
		var zero T
		return zero, ErrIndex
	}
	return selectIntro(data, 0, len(data)-1, k, introPartitionBudget, cmpFn), nil
}

func selectIntro[T any](data []T, low, high, k, depth int, cmpFn func(a, b T) int) T {
	for high-low >= insertionSortCutoff {
		if depth <= 0 {
			return selectBFPRT(data, low, high, k, cmpFn)
		}
		depth--
		pivot := choosePivot(data, low, high, cmpFn)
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

func choosePivot[T any](data []T, low, high int, cmpFn func(a, b T) int) T {
	mid := low + (high-low)/2
	if high-low < 128 {
		return median3(data[low], data[mid], data[high], cmpFn)
	}
	step := (high - low) / 8
	return median3(
		median3(data[low], data[low+step], data[low+2*step], cmpFn),
		median3(data[mid-step], data[mid], data[mid+step], cmpFn),
		median3(data[high-2*step], data[high-step], data[high], cmpFn),
		cmpFn,
	)
}

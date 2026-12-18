/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package selection finds order statistics in mutable slices without fully
// sorting them. It provides quickselect, worst-case-linear BFPRT selection,
// and introselect with a bounded quickselect phase followed by BFPRT.
package selection

import (
	"cmp"
	"errors"
)

// ErrIndex reports a k outside the zero-based range 0..len(data)-1.
var ErrIndex = errors.New("selection: k outside 0..len(data)-1")

const insertionSortCutoff = 16

// Select rearranges data in place and returns its zero-based kth smallest
// element. It uses quickselect with median-of-three pivots and three-way
// partitioning. Selection takes expected O(n) time, O(n²) worst-case time, and
// O(1) auxiliary space. An invalid k returns the zero value and ErrIndex
// without modifying data.
func Select[T cmp.Ordered](data []T, k int) (T, error) {
	return SelectFunc(data, k, cmp.Compare[T])
}

// SelectFunc is Select with a caller-supplied comparison function. The
// comparison returns a negative value when a < b, zero when a == b, and a
// positive value when a > b. It panics if cmpFn is nil.
func SelectFunc[T any](data []T, k int, cmpFn func(a, b T) int) (T, error) {
	if cmpFn == nil {
		panic("selection: SelectFunc called with a nil comparison function")
	}
	if k < 0 || k >= len(data) {
		var zero T
		return zero, ErrIndex
	}
	return quickselect(data, 0, len(data)-1, k, cmpFn), nil
}

// SelectBFPRT rearranges data in place and returns its zero-based kth smallest
// element using the Blum-Floyd-Pratt-Rivest-Tarjan median-of-medians algorithm.
// Selection takes O(n) time in the worst case and O(log n) stack space. An
// invalid k returns the zero value and ErrIndex without modifying data.
func SelectBFPRT[T cmp.Ordered](data []T, k int) (T, error) {
	return SelectBFPRTFunc(data, k, cmp.Compare[T])
}

// SelectBFPRTFunc is SelectBFPRT with a caller-supplied comparison function.
// It panics if cmpFn is nil.
func SelectBFPRTFunc[T any](data []T, k int, cmpFn func(a, b T) int) (T, error) {
	if cmpFn == nil {
		panic("selection: SelectBFPRTFunc called with a nil comparison function")
	}
	if k < 0 || k >= len(data) {
		var zero T
		return zero, ErrIndex
	}
	return selectBFPRT(data, 0, len(data)-1, k, cmpFn), nil
}

func quickselect[T any](data []T, low, high, k int, cmpFn func(a, b T) int) T {
	for high-low >= insertionSortCutoff {
		mid := low + (high-low)/2
		pivot := median3(data[low], data[mid], data[high], cmpFn)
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

func partition3[T any](data []T, low, high int, pivot T, cmpFn func(a, b T) int) (int, int) {
	lower, current, upper := low, low, high
	for current <= upper {
		switch comparison := cmpFn(data[current], pivot); {
		case comparison < 0:
			data[lower], data[current] = data[current], data[lower]
			lower++
			current++
		case comparison > 0:
			data[current], data[upper] = data[upper], data[current]
			upper--
		default:
			current++
		}
	}
	return lower, upper
}

func median3[T any](a, b, c T, cmpFn func(a, b T) int) T {
	if cmpFn(b, a) < 0 {
		a, b = b, a
	}
	if cmpFn(c, b) < 0 {
		b = c
		if cmpFn(b, a) < 0 {
			b = a
		}
	}
	return b
}

func insertionSort[T any](data []T, low, high int, cmpFn func(a, b T) int) {
	for i := low + 1; i <= high; i++ {
		value := data[i]
		j := i
		for j > low && cmpFn(value, data[j-1]) < 0 {
			data[j] = data[j-1]
			j--
		}
		data[j] = value
	}
}

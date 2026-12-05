/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package roaring

import (
	"math/bits"
	"slices"
)

type operation uint8

const (
	intersect operation = iota
	union
	difference
	xor
)

// Intersection returns values present in both operands.
func (b *Bitmap) Intersection(other *Bitmap) *Bitmap { return combineBitmaps(b, other, intersect) }

// Union returns values present in either operand.
func (b *Bitmap) Union(other *Bitmap) *Bitmap { return combineBitmaps(b, other, union) }

// Difference returns values present in b but not other.
func (b *Bitmap) Difference(other *Bitmap) *Bitmap { return combineBitmaps(b, other, difference) }

// Xor returns values present in exactly one operand.
func (b *Bitmap) Xor(other *Bitmap) *Bitmap { return combineBitmaps(b, other, xor) }

func combineBitmaps(left, right *Bitmap, op operation) *Bitmap {
	result := &Bitmap{}
	if left == nil && right == nil {
		return result
	}
	if left == nil || right == nil {
		switch op {
		case intersect:
			return result
		case union:
			if left == nil {
				return right.Clone()
			}
			return left.Clone()
		case difference:
			if left == nil {
				return result
			}
			return left.Clone()
		case xor:
			if left == nil {
				return right.Clone()
			}
			return left.Clone()
		}
	}
	leftIndex, rightIndex := 0, 0
	for leftIndex < len(left.containers) || rightIndex < len(right.containers) {
		var current container
		switch {
		case rightIndex == len(right.containers) || leftIndex < len(left.containers) && left.containers[leftIndex].key < right.containers[rightIndex].key:
			current = combineOne(left.containers[leftIndex], op == union || op == xor || op == difference)
			leftIndex++
		case leftIndex == len(left.containers) || right.containers[rightIndex].key < left.containers[leftIndex].key:
			current = combineOne(right.containers[rightIndex], op == union || op == xor)
			rightIndex++
		default:
			current = combineContainers(left.containers[leftIndex], right.containers[rightIndex], op)
			leftIndex++
			rightIndex++
		}
		if current.count != 0 {
			result.containers = append(result.containers, current)
			result.cardinality += uint64(current.count)
		}
	}
	return result
}

func combineOne(input container, keep bool) container {
	if !keep {
		return container{key: input.key}
	}
	return input.clone()
}

func combineContainers(left, right container, op operation) container {
	key := left.key
	if left.words == nil && right.words == nil {
		return normalizeArray(key, combineArrays(left.values, right.values, op))
	}
	if left.words != nil && right.words != nil {
		return combineBitmapContainers(key, left.words, right.words, op)
	}
	if op == union || op == xor || op == intersect {
		if left.words == nil {
			return combineMixed(key, left, right, op, false)
		}
		return combineMixed(key, right, left, op, false)
	}
	if left.words == nil {
		return combineMixed(key, left, right, difference, false)
	}
	return combineMixed(key, right, left, difference, true)
}

func normalizeArray(key uint16, values []uint16) container {
	result := container{key: key, values: values, count: len(values)}
	result.normalize()
	return result
}

func combineArrays(left, right []uint16, op operation) []uint16 {
	var result []uint16
	leftIndex, rightIndex := 0, 0
	for leftIndex < len(left) || rightIndex < len(right) {
		switch {
		case rightIndex == len(right) || leftIndex < len(left) && left[leftIndex] < right[rightIndex]:
			if op == union || op == difference || op == xor {
				result = append(result, left[leftIndex])
			}
			leftIndex++
		case leftIndex == len(left) || right[rightIndex] < left[leftIndex]:
			if op == union || op == xor {
				result = append(result, right[rightIndex])
			}
			rightIndex++
		default:
			if op == intersect || op == union {
				result = append(result, left[leftIndex])
			}
			leftIndex++
			rightIndex++
		}
	}
	return result
}

func combineBitmapContainers(key uint16, left, right []uint64, op operation) container {
	result := container{key: key, words: make([]uint64, bitmapWords)}
	for index := range result.words {
		switch op {
		case intersect:
			result.words[index] = left[index] & right[index]
		case union:
			result.words[index] = left[index] | right[index]
		case difference:
			result.words[index] = left[index] &^ right[index]
		case xor:
			result.words[index] = left[index] ^ right[index]
		}
		result.count += bits.OnesCount64(result.words[index])
	}
	result.normalize()
	return result
}

// combineMixed takes the array first. reverseDifference computes bitmap-array
// instead of array-bitmap when op is difference.
func combineMixed(key uint16, array, bitmap container, op operation, reverseDifference bool) container {
	if op == intersect || op == difference && !reverseDifference {
		values := make([]uint16, 0, array.count)
		for _, value := range array.values {
			present := bitmap.contains(value)
			if op == intersect && present || op == difference && !present {
				values = append(values, value)
			}
		}
		return normalizeArray(key, values)
	}
	result := bitmap.clone()
	result.key = key
	for _, value := range array.values {
		switch op {
		case union:
			result.add(value)
		case xor:
			if result.contains(value) {
				result.remove(value)
			} else {
				result.add(value)
			}
		case difference:
			result.remove(value)
		}
	}
	result.normalize()
	return result
}

// validate checks representation and cardinality invariants. It is used by
// package tests after operation sequences and container conversions.
func (b *Bitmap) validate() bool {
	if b == nil {
		return true
	}
	var total uint64
	var previous uint16
	for index, current := range b.containers {
		if current.count == 0 || index > 0 && current.key <= previous {
			return false
		}
		previous = current.key
		if current.words == nil {
			if current.count != len(current.values) || current.count > arrayThreshold || !slices.IsSorted(current.values) {
				return false
			}
			for n := 1; n < len(current.values); n++ {
				if current.values[n] == current.values[n-1] {
					return false
				}
			}
		} else {
			if len(current.words) != bitmapWords || current.count <= arrayThreshold {
				return false
			}
			count := 0
			for _, word := range current.words {
				count += bits.OnesCount64(word)
			}
			if count != current.count {
				return false
			}
		}
		total += uint64(current.count)
	}
	return total == b.cardinality
}

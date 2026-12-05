package roaring

import (
	"testing"
)

func denseBenchmarkBitmaps() (*Bitmap, *Bitmap) {
	left, right := New(), New()
	for value := uint32(0); value < 100_000; value++ {
		if value%2 == 0 {
			left.Add(value)
		}
		if value%3 == 0 {
			right.Add(value)
		}
	}
	return left, right
}

func BenchmarkAdd(b *testing.B) {
	for b.Loop() {
		var bitmap Bitmap
		for value := uint32(0); value < 10_000; value++ {
			bitmap.Add(value * 17)
		}
	}
}

func BenchmarkContains(b *testing.B) {
	bitmap, _ := denseBenchmarkBitmaps()
	b.ResetTimer()
	for b.Loop() {
		for value := uint32(0); value < 100_000; value += 100 {
			_ = bitmap.Contains(value)
		}
	}
}

func BenchmarkIntersection(b *testing.B) {
	left, right := denseBenchmarkBitmaps()
	b.ResetTimer()
	for b.Loop() {
		_ = left.Intersection(right)
	}
}

func BenchmarkMapIntersection(b *testing.B) {
	leftRoaring, rightRoaring := denseBenchmarkBitmaps()
	left, right := map[uint32]struct{}{}, map[uint32]struct{}{}
	for _, value := range leftRoaring.ToSlice() {
		left[value] = struct{}{}
	}
	for _, value := range rightRoaring.ToSlice() {
		right[value] = struct{}{}
	}
	b.ResetTimer()
	for b.Loop() {
		result := make(map[uint32]struct{})
		for value := range left {
			if _, found := right[value]; found {
				result[value] = struct{}{}
			}
		}
	}
}

func BenchmarkRawBitmapIntersection(b *testing.B) {
	leftRoaring, rightRoaring := denseBenchmarkBitmaps()
	left, right := make([]uint64, 1563), make([]uint64, 1563)
	for _, value := range leftRoaring.ToSlice() {
		left[value/64] |= 1 << (value % 64)
	}
	for _, value := range rightRoaring.ToSlice() {
		right[value/64] |= 1 << (value % 64)
	}
	b.ResetTimer()
	for b.Loop() {
		result := make([]uint64, len(left))
		for index := range result {
			result[index] = left[index] & right[index]
		}
	}
}

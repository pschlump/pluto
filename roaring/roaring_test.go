/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package roaring

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestZeroValueMutationAndBounds(t *testing.T) {
	var bitmap Bitmap
	if !bitmap.IsEmpty() || bitmap.Contains(0) {
		t.Fatal("zero bitmap not empty")
	}
	for _, value := range []uint32{math.MaxUint32, 0, 65536, 5} {
		if !bitmap.Add(value) || bitmap.Add(value) {
			t.Fatalf("duplicate handling for %d", value)
		}
	}
	if bitmap.Cardinality() != 4 || !bitmap.validate() {
		t.Fatalf("cardinality=%d valid=%t", bitmap.Cardinality(), bitmap.validate())
	}
	want := []uint32{0, 5, 65536, math.MaxUint32}
	if got := bitmap.ToSlice(); !reflect.DeepEqual(got, want) {
		t.Fatalf("values=%v", got)
	}
	if minimum, _ := bitmap.Minimum(); minimum != 0 {
		t.Fatal("minimum")
	}
	if maximum, _ := bitmap.Maximum(); maximum != math.MaxUint32 {
		t.Fatal("maximum")
	}
	if bitmap.Rank(math.MaxUint32) != 4 || bitmap.Rank(65535) != 2 || bitmap.Rank(0) != 1 {
		t.Fatal("rank")
	}
	for index, expected := range want {
		if got, found := bitmap.Select(uint64(index)); !found || got != expected {
			t.Fatalf("select(%d)=%d,%t want=%d", index, got, found, expected)
		}
	}
	if _, found := bitmap.Select(4); found {
		t.Fatal("out-of-range select")
	}
	if !bitmap.Remove(65536) || bitmap.Remove(65536) || !bitmap.validate() {
		t.Fatal("remove")
	}
	bitmap.Clear()
	if !bitmap.IsEmpty() || bitmap.ToSlice() != nil {
		t.Fatal("clear")
	}
}

func TestContainerThresholdsAndBitsetSelect(t *testing.T) {
	var bitmap Bitmap
	for value := uint32(0); value < arrayThreshold; value++ {
		bitmap.Add(value)
	}
	if bitmap.containers[0].words != nil {
		t.Fatal("4096-member container became bitset")
	}
	bitmap.Add(arrayThreshold)
	if bitmap.containers[0].words == nil || !bitmap.validate() {
		t.Fatal("4097-member container did not become bitset")
	}
	for _, index := range []uint64{0, 1, 63, 64, 1000, 4095, 4096} {
		got, found := bitmap.Select(index)
		if !found || got != uint32(index) {
			t.Fatalf("bitset select(%d)=%d,%t", index, got, found)
		}
	}
	if bitmap.Rank(1000) != 1001 || bitmap.Rank(4096) != 4097 {
		t.Fatal("bitset rank")
	}
	if !bitmap.Remove(arrayThreshold) || bitmap.containers[0].words != nil {
		t.Fatal("4096-member container did not become array")
	}
	if !bitmap.Remove((arrayThreshold - 1)) || bitmap.containers[0].words != nil || !bitmap.validate() {
		t.Fatal("array removal broke invariants")
	}
}

func TestSnapshotsCloneAndAliasing(t *testing.T) {
	bitmap := New(3, 1, 2)
	iterator := bitmap.All()
	clone := bitmap.Clone()
	frozen := bitmap.Freeze()
	bitmap.Add(4)
	bitmap.Remove(1)
	if got := slices.Collect(iterator); !reflect.DeepEqual(got, []uint32{1, 2, 3}) {
		t.Fatalf("iterator saw mutation: %v", got)
	}
	if !clone.Equal(New(1, 2, 3)) || !frozen.Equal(clone.Freeze()) {
		t.Fatal("snapshot contents changed")
	}
	clone.Add(100)
	if frozen.Contains(100) || bitmap.Contains(100) {
		t.Fatal("clone aliases original")
	}
	thawed := frozen.Thaw()
	thawed.Remove(2)
	if !frozen.Contains(2) || thawed.Equal(frozen.Thaw()) {
		t.Fatal("thaw aliases snapshot")
	}
}

func TestNilAndEmptyAlgebra(t *testing.T) {
	var nilBitmap *Bitmap
	empty := New()
	if !nilBitmap.Equal(empty) || !empty.Equal(nilBitmap) || nilBitmap.Rank(10) != 0 {
		t.Fatal("nil empty contract")
	}
	for name, result := range map[string]*Bitmap{
		"intersection": nilBitmap.Intersection(nil),
		"union":        nilBitmap.Union(nil),
		"difference":   nilBitmap.Difference(nil),
		"xor":          nilBitmap.Xor(nil),
	} {
		if result == nil || !result.IsEmpty() || !result.validate() {
			t.Fatalf("%s returned invalid empty result", name)
		}
	}
	if got := empty.Union(nil).ToSlice(); got != nil {
		t.Fatal(got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("nil Add did not panic")
		}
	}()
	nilBitmap.Add(1)
}

func TestAllEarlyTermination(t *testing.T) {
	bitmap := New(1, 2, 3)
	var got []uint32
	for value := range bitmap.All() {
		got = append(got, value)
		break
	}
	if !reflect.DeepEqual(got, []uint32{1}) {
		t.Fatal(got)
	}
}

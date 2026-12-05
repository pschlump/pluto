/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package roaring implements a compressed mutable set of uint32 values. Values
// are partitioned by their high 16 bits; each chunk uses a sorted array through
// 4096 members and an 8 KiB bitset above that threshold. This is the core
// Roaring representation, with ordered iteration, rank/select, cloning,
// immutable snapshots, and set algebra.
//
// The zero value is empty and ready for Add. A nil *Bitmap behaves as empty for
// reads and algebra; mutation through a nil pointer panics. All and ToSlice are
// snapshots, so they do not alias subsequent mutations. Set operations return
// independent bitmaps and never modify either operand.
//
// This package is not safe for concurrent mutation; roaring_ts is its
// mutex-guarded twin. Run containers and the portable Roaring wire format are
// deliberately separate compatibility milestones.
package roaring

import (
	"iter"
	"math/bits"
	"slices"
	"sort"
)

const arrayThreshold = 4096
const bitmapWords = 1024

type container struct {
	key    uint16
	values []uint16
	words  []uint64
	count  int
}

// Bitmap is a mutable compressed uint32 set.
type Bitmap struct {
	containers  []container
	cardinality uint64
}

// New returns a bitmap containing values. Duplicate values are ignored. The
// variadic input is not retained.
func New(values ...uint32) *Bitmap {
	bitmap := &Bitmap{}
	for _, value := range values {
		bitmap.Add(value)
	}
	return bitmap
}

func high(value uint32) uint16 { return uint16(value >> 16) }
func low(value uint32) uint16  { return uint16(value) }
func join(key uint16, value uint16) uint32 {
	return uint32(key)<<16 | uint32(value)
}

func (b *Bitmap) find(key uint16) (int, bool) {
	index := sort.Search(len(b.containers), func(index int) bool {
		return b.containers[index].key >= key
	})
	return index, index < len(b.containers) && b.containers[index].key == key
}

// Add inserts value and reports whether the set changed. It panics on a nil
// receiver; the zero value is ready for use.
func (b *Bitmap) Add(value uint32) bool {
	if b == nil {
		panic("roaring: Add called on nil Bitmap; use a zero value or New")
	}
	key, lowValue := high(value), low(value)
	index, found := b.find(key)
	if !found {
		b.containers = slices.Insert(b.containers, index, container{key: key})
	}
	changed := b.containers[index].add(lowValue)
	if changed {
		b.cardinality++
	}
	return changed
}

// Remove deletes value and reports whether it was present. It panics on a nil
// receiver.
func (b *Bitmap) Remove(value uint32) bool {
	if b == nil {
		panic("roaring: Remove called on nil Bitmap")
	}
	index, found := b.find(high(value))
	if !found || !b.containers[index].remove(low(value)) {
		return false
	}
	b.cardinality--
	if b.containers[index].count == 0 {
		b.containers = slices.Delete(b.containers, index, index+1)
	}
	return true
}

// Contains reports whether value is in the set.
func (b *Bitmap) Contains(value uint32) bool {
	if b == nil {
		return false
	}
	index, found := b.find(high(value))
	return found && b.containers[index].contains(low(value))
}

// Cardinality returns the number of members in O(1) time.
func (b *Bitmap) Cardinality() uint64 {
	if b == nil {
		return 0
	}
	return b.cardinality
}

// Len returns Cardinality as an int. It is convenient for ordinary in-memory
// sets; use Cardinality when a full uint32 universe could exceed int capacity.
func (b *Bitmap) Len() int { return int(b.Cardinality()) }

// IsEmpty reports whether the set has no members.
func (b *Bitmap) IsEmpty() bool { return b.Cardinality() == 0 }

// Clear removes all members. A nil receiver is ignored.
func (b *Bitmap) Clear() {
	if b != nil {
		b.containers = nil
		b.cardinality = 0
	}
}

// Minimum returns the least member.
func (b *Bitmap) Minimum() (uint32, bool) {
	if b == nil || len(b.containers) == 0 {
		return 0, false
	}
	return join(b.containers[0].key, b.containers[0].minimum()), true
}

// Maximum returns the greatest member.
func (b *Bitmap) Maximum() (uint32, bool) {
	if b == nil || len(b.containers) == 0 {
		return 0, false
	}
	last := &b.containers[len(b.containers)-1]
	return join(last.key, last.maximum()), true
}

// Rank returns the number of members less than or equal to value.
func (b *Bitmap) Rank(value uint32) uint64 {
	if b == nil {
		return 0
	}
	key, lowValue := high(value), low(value)
	index, found := b.find(key)
	var result uint64
	for n := 0; n < index; n++ {
		result += uint64(b.containers[n].count)
	}
	if found {
		result += uint64(b.containers[index].rank(lowValue))
	}
	return result
}

// Select returns the index-th member in ascending order, using zero-based
// indexes. It returns false when index>=Cardinality.
func (b *Bitmap) Select(index uint64) (uint32, bool) {
	if b == nil {
		return 0, false
	}
	for _, current := range b.containers {
		if index < uint64(current.count) {
			value, found := current.selectValue(int(index))
			return join(current.key, value), found
		}
		index -= uint64(current.count)
	}
	return 0, false
}

// ToSlice returns all members in ascending order as a caller-owned slice.
func (b *Bitmap) ToSlice() []uint32 {
	if b == nil || b.cardinality == 0 {
		return nil
	}
	result := make([]uint32, 0, int(b.cardinality))
	for _, current := range b.containers {
		current.appendValues(&result, current.key)
	}
	return result
}

// All returns a lazy iterator over an ascending snapshot. Mutations after All
// is called are not visible to the iterator.
func (b *Bitmap) All() iter.Seq[uint32] { return slices.Values(b.ToSlice()) }

// Clone returns a deep, independent copy. A nil receiver returns nil.
func (b *Bitmap) Clone() *Bitmap {
	if b == nil {
		return nil
	}
	clone := &Bitmap{containers: make([]container, len(b.containers)), cardinality: b.cardinality}
	for index := range b.containers {
		clone.containers[index] = b.containers[index].clone()
	}
	return clone
}

// Equal reports set equality. Canonical container representations make a direct
// structural comparison equivalent to member-by-member comparison.
func (b *Bitmap) Equal(other *Bitmap) bool {
	if b.Cardinality() != other.Cardinality() {
		return false
	}
	if b == nil || other == nil {
		return b.Cardinality() == other.Cardinality()
	}
	if len(b.containers) != len(other.containers) {
		return false
	}
	for index := range b.containers {
		left, right := &b.containers[index], &other.containers[index]
		if left.key != right.key || left.count != right.count {
			return false
		}
		if left.words == nil {
			if right.words != nil || !slices.Equal(left.values, right.values) {
				return false
			}
		} else if right.words == nil || !slices.Equal(left.words, right.words) {
			return false
		}
	}
	return true
}

// Frozen is an immutable deep snapshot. Its zero value and nil pointer are empty.
type Frozen struct {
	bitmap Bitmap
}

// Freeze returns an independent immutable snapshot. A nil receiver returns nil.
func (b *Bitmap) Freeze() *Frozen {
	if b == nil {
		return nil
	}
	clone := b.Clone()
	return &Frozen{bitmap: *clone}
}

// Thaw returns an independent mutable copy. A nil receiver returns nil.
func (f *Frozen) Thaw() *Bitmap {
	if f == nil {
		return nil
	}
	return f.bitmap.Clone()
}

// Contains reports whether value is in the snapshot.
func (f *Frozen) Contains(value uint32) bool {
	return f != nil && f.bitmap.Contains(value)
}

// Cardinality returns the number of snapshot members.
func (f *Frozen) Cardinality() uint64 {
	if f == nil {
		return 0
	}
	return f.bitmap.Cardinality()
}

// Len returns Cardinality as an int.
func (f *Frozen) Len() int { return int(f.Cardinality()) }

// IsEmpty reports whether the snapshot is empty.
func (f *Frozen) IsEmpty() bool { return f.Cardinality() == 0 }

// Rank returns the number of snapshot members less than or equal to value.
func (f *Frozen) Rank(value uint32) uint64 {
	if f == nil {
		return 0
	}
	return f.bitmap.Rank(value)
}

// Select returns the zero-based index-th snapshot member.
func (f *Frozen) Select(index uint64) (uint32, bool) {
	if f == nil {
		return 0, false
	}
	return f.bitmap.Select(index)
}

// Minimum returns the least snapshot member.
func (f *Frozen) Minimum() (uint32, bool) {
	if f == nil {
		return 0, false
	}
	return f.bitmap.Minimum()
}

// Maximum returns the greatest snapshot member.
func (f *Frozen) Maximum() (uint32, bool) {
	if f == nil {
		return 0, false
	}
	return f.bitmap.Maximum()
}

// ToSlice returns an ascending caller-owned snapshot slice.
func (f *Frozen) ToSlice() []uint32 {
	if f == nil {
		return nil
	}
	return f.bitmap.ToSlice()
}

// All returns a lazy iterator over an ascending caller-owned snapshot slice.
func (f *Frozen) All() iter.Seq[uint32] { return slices.Values(f.ToSlice()) }

// Equal reports set equality between snapshots.
func (f *Frozen) Equal(other *Frozen) bool {
	if f == nil || other == nil {
		return f.Cardinality() == other.Cardinality()
	}
	return f.bitmap.Equal(&other.bitmap)
}

func (c *container) add(value uint16) bool {
	if c.words != nil {
		word, mask := uint(value>>6), uint64(1)<<(value&63)
		if c.words[word]&mask != 0 {
			return false
		}
		c.words[word] |= mask
		c.count++
		return true
	}
	index := sort.Search(len(c.values), func(index int) bool { return c.values[index] >= value })
	if index < len(c.values) && c.values[index] == value {
		return false
	}
	c.values = slices.Insert(c.values, index, value)
	c.count++
	if c.count > arrayThreshold {
		c.toBitmap()
	}
	return true
}

func (c *container) remove(value uint16) bool {
	if c.words != nil {
		word, mask := uint(value>>6), uint64(1)<<(value&63)
		if c.words[word]&mask == 0 {
			return false
		}
		c.words[word] &^= mask
		c.count--
		if c.count <= arrayThreshold {
			c.toArray()
		}
		return true
	}
	index := sort.Search(len(c.values), func(index int) bool { return c.values[index] >= value })
	if index == len(c.values) || c.values[index] != value {
		return false
	}
	c.values = slices.Delete(c.values, index, index+1)
	c.count--
	return true
}

func (c *container) contains(value uint16) bool {
	if c.words != nil {
		return c.words[value>>6]&(uint64(1)<<(value&63)) != 0
	}
	index := sort.Search(len(c.values), func(index int) bool { return c.values[index] >= value })
	return index < len(c.values) && c.values[index] == value
}

func (c *container) clone() container {
	return container{key: c.key, values: slices.Clone(c.values), words: slices.Clone(c.words), count: c.count}
}

func (c *container) minimum() uint16 {
	if c.words == nil {
		return c.values[0]
	}
	for index, word := range c.words {
		if word != 0 {
			return uint16(index*64 + bits.TrailingZeros64(word))
		}
	}
	return 0
}

func (c *container) maximum() uint16 {
	if c.words == nil {
		return c.values[len(c.values)-1]
	}
	for index := len(c.words) - 1; index >= 0; index-- {
		if c.words[index] != 0 {
			return uint16(index*64 + 63 - bits.LeadingZeros64(c.words[index]))
		}
	}
	return 0
}

func (c *container) rank(value uint16) int {
	if c.words == nil {
		return sort.Search(len(c.values), func(index int) bool { return c.values[index] > value })
	}
	lastWord := int(value >> 6)
	result := 0
	for index := 0; index < lastWord; index++ {
		result += bits.OnesCount64(c.words[index])
	}
	mask := ^uint64(0) >> (63 - (value & 63))
	return result + bits.OnesCount64(c.words[lastWord]&mask)
}

func (c *container) selectValue(index int) (uint16, bool) {
	if c.words == nil {
		return c.values[index], true
	}
	for wordIndex, word := range c.words {
		count := bits.OnesCount64(word)
		if index >= count {
			index -= count
			continue
		}
		for ; index > 0; index-- {
			word &= word - 1
		}
		return uint16(wordIndex*64 + bits.TrailingZeros64(word)), true
	}
	return 0, false
}

func (c *container) appendValues(result *[]uint32, key uint16) {
	if c.words == nil {
		for _, value := range c.values {
			*result = append(*result, join(key, value))
		}
		return
	}
	for wordIndex, word := range c.words {
		for word != 0 {
			offset := bits.TrailingZeros64(word)
			*result = append(*result, join(key, uint16(wordIndex*64+offset)))
			word &= word - 1
		}
	}
}

func (c *container) toBitmap() {
	words := make([]uint64, bitmapWords)
	for _, value := range c.values {
		words[value>>6] |= uint64(1) << (value & 63)
	}
	c.values = nil
	c.words = words
}

func (c *container) toArray() {
	values := make([]uint16, 0, c.count)
	for wordIndex, word := range c.words {
		for word != 0 {
			values = append(values, uint16(wordIndex*64+bits.TrailingZeros64(word)))
			word &= word - 1
		}
	}
	c.words = nil
	c.values = values
}

func (c *container) normalize() {
	if c.words != nil && c.count <= arrayThreshold {
		c.toArray()
	} else if c.words == nil && c.count > arrayThreshold {
		c.toBitmap()
	}
}

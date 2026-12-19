/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package buddy_allocator manages power-of-two blocks at offsets into
// caller-owned byte storage.
package buddy_allocator

import (
	"errors"
	"fmt"
	"sort"
)

var (
	ErrUninitialized   = errors.New("buddy_allocator: uninitialized allocator")
	ErrInvalidCapacity = errors.New("buddy_allocator: capacity must be a positive power of two")
	ErrInvalidMinBlock = errors.New("buddy_allocator: minimum block must be a power of two no larger than capacity")
	ErrInvalidSize     = errors.New("buddy_allocator: allocation size must be positive")
	ErrOutOfMemory     = errors.New("buddy_allocator: no suitable free block")
	ErrInvalidFree     = errors.New("buddy_allocator: offset is not an allocated block start")
	ErrDoubleFree      = errors.New("buddy_allocator: block was already freed")
)

// Allocator is a buddy allocator over offsets in a caller-owned byte slice.
// It does not write to the storage. An Allocator is not safe for concurrent
// mutation; independent allocators can be used concurrently.
type Allocator struct {
	storage       []byte
	minBlock      int
	free          [][]int
	allocated     map[int]int
	freed         map[int]struct{}
	allocatedSize int
}

// New constructs an allocator over storage. Both len(storage) and minBlock
// must be powers of two, with 0 < minBlock <= len(storage). The storage is
// retained for ownership semantics but is never read, written, or resliced.
func New(storage []byte, minBlock int) (*Allocator, error) {
	capacity := len(storage)
	if capacity <= 0 || capacity&(capacity-1) != 0 {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidCapacity, capacity)
	}
	if minBlock <= 0 || minBlock > capacity || minBlock&(minBlock-1) != 0 {
		return nil, fmt.Errorf("%w: got %d", ErrInvalidMinBlock, minBlock)
	}
	levels := 0
	for size := minBlock; size <= capacity; size *= 2 {
		levels++
	}
	a := &Allocator{
		storage:   storage,
		minBlock:  minBlock,
		free:      make([][]int, levels),
		allocated: make(map[int]int),
		freed:     make(map[int]struct{}),
	}
	a.free[levels-1] = []int{0}
	return a, nil
}

func (a *Allocator) initialized() bool {
	return a != nil && len(a.storage) != 0 && len(a.free) != 0
}

// Capacity returns the total managed byte capacity.
func (a *Allocator) Capacity() int {
	if !a.initialized() {
		return 0
	}
	return len(a.storage)
}

// MinBlockSize returns the smallest allocation block size.
func (a *Allocator) MinBlockSize() int {
	if !a.initialized() {
		return 0
	}
	return a.minBlock
}

// Allocated returns the total block size of live allocations, including
// internal fragmentation.
func (a *Allocator) Allocated() int {
	if !a.initialized() {
		return 0
	}
	return a.allocatedSize
}

// Available returns unallocated bytes. This can exceed the largest allocatable
// block when free space is fragmented.
func (a *Allocator) Available() int {
	if !a.initialized() {
		return 0
	}
	return len(a.storage) - a.allocatedSize
}

// LargestAvailable returns the largest currently available block size, or zero
// when no blocks are free.
func (a *Allocator) LargestAvailable() int {
	if !a.initialized() {
		return 0
	}
	for level := len(a.free) - 1; level >= 0; level-- {
		if len(a.free[level]) != 0 {
			return a.minBlock << level
		}
	}
	return 0
}

// BlockSize returns the rounded block size for an allocated offset.
func (a *Allocator) BlockSize(offset int) (int, bool) {
	if !a.initialized() {
		return 0, false
	}
	size, ok := a.allocated[offset]
	return size, ok
}

// Allocate reserves at least size bytes and returns its storage offset. The
// actual block size is the smallest power of two no smaller than size and the
// minimum block size. Every offset is aligned to its actual block size. The
// lowest offset in the smallest suitable free-block class is selected.
func (a *Allocator) Allocate(size int) (int, error) {
	if !a.initialized() {
		return -1, ErrUninitialized
	}
	if size <= 0 {
		return -1, ErrInvalidSize
	}
	blockSize := a.minBlock
	targetLevel := 0
	for blockSize < size {
		if blockSize >= len(a.storage) {
			return -1, fmt.Errorf("%w: requested %d bytes", ErrOutOfMemory, size)
		}
		blockSize *= 2
		targetLevel++
	}
	level := targetLevel
	for level < len(a.free) && len(a.free[level]) == 0 {
		level++
	}
	if level == len(a.free) {
		return -1, fmt.Errorf("%w: requested %d bytes", ErrOutOfMemory, size)
	}
	offset := a.free[level][0]
	a.free[level] = a.free[level][1:]
	for level > targetLevel {
		level--
		buddy := offset + (a.minBlock << level)
		a.insertFree(level, buddy)
	}
	a.allocated[offset] = blockSize
	a.allocatedSize += blockSize
	return offset, nil
}

// Free releases an allocated block and recursively coalesces free buddies.
// Interior, out-of-range, and never-allocated offsets return ErrInvalidFree.
// A repeated free of a block that has not subsequently been reallocated returns
// ErrDoubleFree.
func (a *Allocator) Free(offset int) error {
	if !a.initialized() {
		return ErrUninitialized
	}
	blockSize, ok := a.allocated[offset]
	if !ok {
		for start, size := range a.allocated {
			if offset > start && offset < start+size {
				return fmt.Errorf("%w: offset %d is inside block [%d,%d)", ErrInvalidFree, offset, start, start+size)
			}
		}
		if _, exists := a.freed[offset]; exists {
			return fmt.Errorf("%w: offset %d", ErrDoubleFree, offset)
		}
		return fmt.Errorf("%w: offset %d", ErrInvalidFree, offset)
	}
	delete(a.allocated, offset)
	a.allocatedSize -= blockSize
	a.freed[offset] = struct{}{}

	level := 0
	for size := a.minBlock; size < blockSize; size *= 2 {
		level++
	}
	for level < len(a.free)-1 {
		size := a.minBlock << level
		buddy := offset ^ size
		index := sort.SearchInts(a.free[level], buddy)
		if index == len(a.free[level]) || a.free[level][index] != buddy {
			break
		}
		a.free[level] = append(a.free[level][:index], a.free[level][index+1:]...)
		if buddy < offset {
			offset = buddy
		}
		level++
	}
	a.insertFree(level, offset)
	return nil
}

func (a *Allocator) insertFree(level, offset int) {
	index := sort.SearchInts(a.free[level], offset)
	a.free[level] = append(a.free[level], 0)
	copy(a.free[level][index+1:], a.free[level][index:])
	a.free[level][index] = offset
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package counting_sort stably sorts generic values by bounded integer keys.
// It uses key-indexed counting rather than comparisons, and returns a new slice
// without modifying the input.
package counting_sort

import (
	"errors"
	"fmt"
)

// MaxKeyRange is the largest inclusive key range Sort accepts. It bounds bucket
// storage to 4,194,304 integers (32 MiB on 64-bit platforms) and includes the
// complete Unicode rune range.
const MaxKeyRange = 1 << 22

var (
	ErrInvalidRange  = errors.New("counting_sort: minimum key exceeds maximum key")
	ErrRangeTooLarge = errors.New("counting_sort: key range exceeds MaxKeyRange")
	ErrKeyOutOfRange = errors.New("counting_sort: record key outside requested range")
	ErrNilKeyFunc    = errors.New("counting_sort: nil key function")
)

// KeyError identifies the first record whose key is outside the requested
// inclusive range.
type KeyError struct {
	Index          int
	Key            int
	MinKey, MaxKey int
}

func (e *KeyError) Error() string {
	return fmt.Sprintf("counting_sort: record %d has key %d outside [%d, %d]", e.Index, e.Key, e.MinKey, e.MaxKey)
}

func (e *KeyError) Unwrap() error { return ErrKeyOutOfRange }

// Sort returns a stably sorted copy of data using the inclusive key range
// [minKey, maxKey]. Equal keys retain their input order, and data is never
// modified. keyFn is called exactly once per record. Empty input produces an
// empty, non-nil result.
//
// Sort returns ErrInvalidRange when minKey > maxKey, ErrRangeTooLarge when the
// range contains more than MaxKeyRange keys, and a *KeyError for the first key
// outside the range. It returns ErrNilKeyFunc when keyFn is nil. Errors return a
// nil result.
//
// Sorting n records over k keys takes O(n+k) time and O(n+k) auxiliary space.
func Sort[T any](data []T, minKey, maxKey int, keyFn func(T) int) ([]T, error) {
	if minKey > maxKey {
		return nil, ErrInvalidRange
	}
	span := uint64(maxKey) - uint64(minKey)
	if span >= MaxKeyRange {
		return nil, ErrRangeTooLarge
	}
	if keyFn == nil {
		return nil, ErrNilKeyFunc
	}
	if len(data) == 0 {
		return []T{}, nil
	}

	keys := make([]int, len(data))
	counts := make([]int, int(span)+1)
	for i, value := range data {
		key := keyFn(value)
		if key < minKey || key > maxKey {
			return nil, &KeyError{Index: i, Key: key, MinKey: minKey, MaxKey: maxKey}
		}
		offset := int(uint64(key) - uint64(minKey))
		keys[i] = offset
		counts[offset]++
	}

	total := 0
	for i, count := range counts {
		counts[i] = total
		total += count
	}
	result := make([]T, len(data))
	for i, value := range data {
		offset := keys[i]
		result[counts[offset]] = value
		counts[offset]++
	}
	return result, nil
}

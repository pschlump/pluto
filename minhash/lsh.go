/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package minhash

import (
	"errors"
	"sort"

	"github.com/pschlump/pluto/hashing"
)

var ErrInvalidConfiguration = errors.New("minhash: invalid LSH bands/rows or zero-value index")

// LSH is a mutable banded candidate index over comparable IDs. It is not safe
// for concurrent use. Candidates are approximate; call Signature.Jaccard or an
// exact set comparison to verify them.
type LSH[ID comparable] struct {
	bands   int
	rows    int
	size    int
	seed    uint64
	buckets []map[uint64][]ID
	entries map[ID]lshEntry
	next    int
}

type lshEntry struct {
	signature *Signature
	order     int
}

// NewLSH creates an index requiring signatures of size bands*rows and matching
// seed. Both dimensions must be positive and their product addressable.
func NewLSH[ID comparable](bands, rows int, seed uint64) (*LSH[ID], error) {
	maxInt := int(^uint(0) >> 1)
	if bands <= 0 || rows <= 0 || bands > maxInt/rows {
		return nil, ErrInvalidConfiguration
	}
	buckets := make([]map[uint64][]ID, bands)
	for index := range buckets {
		buckets[index] = make(map[uint64][]ID)
	}
	return &LSH[ID]{bands: bands, rows: rows, size: bands * rows, seed: seed, buckets: buckets, entries: make(map[ID]lshEntry)}, nil
}

// Len returns the number of indexed IDs.
func (i *LSH[ID]) Len() int {
	if i == nil {
		return 0
	}
	return len(i.entries)
}

// Add inserts or replaces an ID's immutable signature. Replacement retains the
// ID's original candidate ordering and removes old band entries.
func (i *LSH[ID]) Add(id ID, signature *Signature) error {
	if i == nil || len(i.buckets) == 0 {
		return ErrInvalidConfiguration
	}
	if signature == nil || signature.Len() != i.size || signature.Seed() != i.seed {
		return ErrIncompatible
	}
	if old, exists := i.entries[id]; exists {
		i.removeBands(id, old.signature)
		i.entries[id] = lshEntry{signature: signature, order: old.order}
	} else {
		i.entries[id] = lshEntry{signature: signature, order: i.next}
		i.next++
	}
	for band := 0; band < i.bands; band++ {
		hash := i.bandHash(signature, band)
		i.buckets[band][hash] = append(i.buckets[band][hash], id)
	}
	return nil
}

// Get returns an indexed immutable signature.
func (i *LSH[ID]) Get(id ID) (*Signature, bool) {
	if i == nil {
		return nil, false
	}
	entry, found := i.entries[id]
	return entry.signature, found
}

// Remove deletes an ID and all of its band entries.
func (i *LSH[ID]) Remove(id ID) bool {
	if i == nil {
		return false
	}
	entry, found := i.entries[id]
	if !found {
		return false
	}
	i.removeBands(id, entry.signature)
	delete(i.entries, id)
	return true
}

// Candidates returns IDs sharing at least one band hash, ordered by original ID
// insertion order. Hash collisions and LSH false candidates are permitted.
func (i *LSH[ID]) Candidates(signature *Signature) ([]ID, error) {
	if i == nil || len(i.buckets) == 0 {
		return nil, ErrInvalidConfiguration
	}
	if signature == nil || signature.Len() != i.size || signature.Seed() != i.seed {
		return nil, ErrIncompatible
	}
	type orderedID struct {
		id    ID
		order int
	}
	seen := make(map[ID]struct{})
	var result []orderedID
	for band := 0; band < i.bands; band++ {
		for _, id := range i.buckets[band][i.bandHash(signature, band)] {
			if _, duplicate := seen[id]; duplicate {
				continue
			}
			entry, exists := i.entries[id]
			if !exists {
				continue
			}
			seen[id] = struct{}{}
			result = append(result, orderedID{id: id, order: entry.order})
		}
	}
	sort.SliceStable(result, func(a, b int) bool { return result[a].order < result[b].order })
	ids := make([]ID, len(result))
	for index := range result {
		ids[index] = result[index].id
	}
	return ids, nil
}

func (i *LSH[ID]) removeBands(id ID, signature *Signature) {
	for band := 0; band < i.bands; band++ {
		hash := i.bandHash(signature, band)
		ids := i.buckets[band][hash]
		for position, candidate := range ids {
			if candidate == id {
				ids = append(ids[:position], ids[position+1:]...)
				break
			}
		}
		if len(ids) == 0 {
			delete(i.buckets[band], hash)
		} else {
			i.buckets[band][hash] = ids
		}
	}
}

func (i *LSH[ID]) bandHash(signature *Signature, band int) uint64 {
	hasher := hashing.Murmur3_128(uint32(i.seed) + uint32(band)).NewHasher()
	for _, value := range signature.values[band*i.rows : (band+1)*i.rows] {
		hasher.PutUint64(value)
	}
	return hasher.Hash().PadToUint64()
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hnsw

import (
	"fmt"
	"math"
	"slices"
)

// Snapshot is an immutable, caller-owned copy of an HNSW graph. Configuration,
// especially dimensions, distance, storage, and quantizers, is supplied to Restore.
type Snapshot[ID comparable] struct {
	Nodes    []SnapshotNode[ID]
	Entry    int
	MaxLevel int
	Live     int
}

// SnapshotNode contains one encoded vector and its graph links.
type SnapshotNode[ID comparable] struct {
	ID       ID
	Vector   []float64
	Float32s []float32
	Signed   []int8
	Unsigned []byte
	PQCode   []byte
	Scale    float64
	Level    int
	Links    [][]int
	Deleted  bool
}

// Snapshot returns a deep copy suitable for persistence. Distance functions and
// quantizer training state are not included.
func (i *Index[ID]) Snapshot() Snapshot[ID] {
	if i == nil {
		return Snapshot[ID]{Entry: -1, MaxLevel: -1}
	}
	result := Snapshot[ID]{Nodes: make([]SnapshotNode[ID], len(i.nodes)), Entry: i.entry, MaxLevel: i.maxLevel, Live: i.live}
	for position, source := range i.nodes {
		node := SnapshotNode[ID]{
			ID: source.id, Vector: slices.Clone(source.vector), Float32s: slices.Clone(source.float32s),
			Signed: slices.Clone(source.signed), Unsigned: slices.Clone(source.unsigned), PQCode: slices.Clone(source.pqCode),
			Scale: source.scale, Level: source.level, Links: make([][]int, len(source.links)), Deleted: source.deleted,
		}
		for level, links := range source.links {
			node.Links[level] = slices.Clone(links)
		}
		result.Nodes[position] = node
	}
	return result
}

// Restore validates and copies a snapshot using the supplied effective config.
func Restore[ID comparable](config Config, snapshot Snapshot[ID]) (*Index[ID], error) {
	index, err := New[ID](config)
	if err != nil {
		return nil, err
	}
	if len(snapshot.Nodes) == 0 {
		if snapshot.Entry != -1 && snapshot.Entry != 0 || snapshot.MaxLevel != -1 && snapshot.MaxLevel != 0 || snapshot.Live != 0 {
			return nil, fmt.Errorf("%w: invalid empty graph snapshot", ErrInvalidConfig)
		}
		return index, nil
	}
	if snapshot.Entry < 0 || snapshot.Entry >= len(snapshot.Nodes) || snapshot.Live <= 0 {
		return nil, fmt.Errorf("%w: invalid graph entry or live count", ErrInvalidConfig)
	}
	index.nodes = make([]*node[ID], len(snapshot.Nodes))
	live := 0
	maxLevel := -1
	for position, saved := range snapshot.Nodes {
		if saved.Level < 0 || len(saved.Links) != saved.Level+1 {
			return nil, fmt.Errorf("%w: invalid node levels", ErrInvalidConfig)
		}
		if _, exists := index.ids[saved.ID]; exists {
			return nil, fmt.Errorf("%w: duplicate snapshot ID", ErrDuplicateID)
		}
		if err := validateSnapshotVector(config, saved); err != nil {
			return nil, err
		}
		for _, links := range saved.Links {
			for _, linked := range links {
				if linked < 0 || linked >= len(snapshot.Nodes) {
					return nil, fmt.Errorf("%w: invalid graph link", ErrInvalidConfig)
				}
			}
		}
		current := &node[ID]{
			id: saved.ID, vector: slices.Clone(saved.Vector), float32s: slices.Clone(saved.Float32s),
			signed: slices.Clone(saved.Signed), unsigned: slices.Clone(saved.Unsigned), pqCode: slices.Clone(saved.PQCode),
			scale: saved.Scale, level: saved.Level, links: make([][]int, len(saved.Links)), deleted: saved.Deleted,
		}
		for level, links := range saved.Links {
			current.links[level] = slices.Clone(links)
		}
		index.nodes[position] = current
		index.ids[saved.ID] = position
		index.memoryBytes += snapshotNodeBytes(current, config.M)
		maxLevel = max(maxLevel, saved.Level)
		if !saved.Deleted {
			live++
		}
	}
	if live != snapshot.Live || maxLevel != snapshot.MaxLevel || index.nodes[snapshot.Entry].deleted {
		return nil, fmt.Errorf("%w: inconsistent graph snapshot", ErrInvalidConfig)
	}
	index.entry, index.maxLevel, index.live = snapshot.Entry, snapshot.MaxLevel, snapshot.Live
	return index, nil
}

func validateSnapshotVector[ID comparable](config Config, node SnapshotNode[ID]) error {
	valid := false
	switch config.Storage {
	case Float64Storage:
		valid = len(node.Vector) == config.Dim
		for _, value := range node.Vector {
			valid = valid && !math.IsNaN(value) && !math.IsInf(value, 0)
		}
	case Float32Storage:
		valid = len(node.Float32s) == config.Dim
	case Int8Storage:
		valid = len(node.Signed) == config.Dim && node.Scale > 0 && !math.IsInf(node.Scale, 0) && !math.IsNaN(node.Scale)
	case Uint8Storage:
		valid = len(node.Unsigned) == config.Dim
	case ProductQuantizedStorage:
		valid = len(node.PQCode) != 0
	}
	if !valid {
		return fmt.Errorf("%w: invalid encoded vector in snapshot", ErrInvalidConfig)
	}
	return nil
}

func snapshotNodeBytes[ID comparable](node *node[ID], m int) uint64 {
	vectorBytes := uint64(len(node.vector)*8 + len(node.float32s)*4 + len(node.signed) + len(node.unsigned) + len(node.pqCode) + 24)
	return uint64(256) + vectorBytes + uint64(len(node.links)*m*16)
}

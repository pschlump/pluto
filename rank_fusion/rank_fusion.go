/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package rank_fusion combines ranked IDs with reciprocal rank fusion (RRF).
// It uses positions rather than input scores, allowing lexical, vector, and
// other rankings with incompatible score scales to be combined.
package rank_fusion

import (
	"fmt"
	"math"
	"sort"
)

// WeightedList assigns a nonnegative weight to an ordered ID list. The zero
// weight contributes no score but still participates in first-appearance tie
// ordering.
type WeightedList[ID comparable] struct {
	IDs    []ID
	Weight float64
}

// Result is one fused ID and score.
type Result[ID comparable] struct {
	ID    ID
	Score float64
}

// Fuse applies conventional RRF with k=60 and unit weights. For one-based rank
// r, a list contributes 1/(60+r).
func Fuse[ID comparable](lists ...[]ID) []Result[ID] {
	weighted := make([]WeightedList[ID], len(lists))
	for index, list := range lists {
		weighted[index] = WeightedList[ID]{IDs: list, Weight: 1}
	}
	result, _ := FuseWeighted(60, weighted...)
	return result
}

// FuseWeighted applies weighted RRF. k must be finite and nonnegative; weights
// must be finite and nonnegative. Within each list, only an ID's earliest (best)
// rank contributes. Results are ordered by descending score, then first
// appearance across the supplied lists. Input scores are neither needed nor
// inspected.
func FuseWeighted[ID comparable](k float64, lists ...WeightedList[ID]) ([]Result[ID], error) {
	if math.IsNaN(k) || math.IsInf(k, 0) || k < 0 {
		return nil, fmt.Errorf("rank_fusion: k must be finite and nonnegative, got %g", k)
	}
	byID := make(map[ID]int)
	results := make([]Result[ID], 0)
	for listIndex, list := range lists {
		if math.IsNaN(list.Weight) || math.IsInf(list.Weight, 0) || list.Weight < 0 {
			return nil, fmt.Errorf("rank_fusion: list %d weight must be finite and nonnegative, got %g", listIndex, list.Weight)
		}
		seen := make(map[ID]struct{}, len(list.IDs))
		for position, id := range list.IDs {
			index, exists := byID[id]
			if !exists {
				index = len(results)
				byID[id] = index
				results = append(results, Result[ID]{ID: id})
			}
			if _, duplicate := seen[id]; duplicate {
				continue
			}
			seen[id] = struct{}{}
			results[index].Score += list.Weight / (k + float64(position) + 1)
		}
	}
	sort.SliceStable(results, func(a, b int) bool { return results[a].Score > results[b].Score })
	return results, nil
}

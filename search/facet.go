/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"slices"
	"strconv"
)

// FacetRequest counts indexed values for matching documents. Text fields count
// analyzed terms; keyword fields count exact values; float64 fields use their
// shortest decimal representation. Size zero defaults to 10.
type FacetRequest struct {
	Field string
	Size  int
}

// FacetResult is one value and its distinct matching-document count.
type FacetResult struct {
	Value string
	Count int
}

func (i *Index[ID]) computeFacets(hits []Hit[ID], requests []FacetRequest) (map[string][]FacetResult, error) {
	if len(requests) == 0 {
		return nil, nil
	}
	matched := make(map[int]struct{}, len(hits))
	for _, hit := range hits {
		matched[i.ids[hit.ID]] = struct{}{}
	}
	results := make(map[string][]FacetResult, len(requests))
	for _, request := range requests {
		if request.Field == "" || request.Size < 0 {
			return nil, fmt.Errorf("%w: invalid facet request", ErrInvalidConfig)
		}
		if _, exists := results[request.Field]; exists {
			return nil, fmt.Errorf("%w: duplicate facet field %q", ErrInvalidConfig, request.Field)
		}
		field := i.fields[request.Field]
		if field == nil {
			results[request.Field] = nil
			continue
		}
		if isVectorKind(field.kind) || isSpatialKind(field.kind) {
			return nil, fmt.Errorf("%w: cannot facet vector field %q", ErrInvalidField, request.Field)
		}
		var facets []FacetResult
		if field.kind == Float64Kind {
			seen := make(map[numberEntry]struct{})
			for _, entry := range field.numbers {
				if _, exists := matched[entry.document]; exists {
					seen[entry] = struct{}{}
				}
			}
			counts := make(map[string]int)
			for entry := range seen {
				counts[strconv.FormatFloat(entry.value, 'g', -1, 64)]++
			}
			for value, count := range counts {
				facets = append(facets, FacetResult{Value: value, Count: count})
			}
		} else {
			for _, term := range field.dictionary {
				count := 0
				for _, posting := range field.postings[term] {
					if _, exists := matched[posting.document]; exists {
						count++
					}
				}
				if count != 0 {
					facets = append(facets, FacetResult{Value: term, Count: count})
				}
			}
		}
		slices.SortStableFunc(facets, func(a, b FacetResult) int {
			if a.Count > b.Count {
				return -1
			}
			if a.Count < b.Count {
				return 1
			}
			if a.Value < b.Value {
				return -1
			}
			if a.Value > b.Value {
				return 1
			}
			return 0
		})
		size := request.Size
		if size == 0 {
			size = 10
		}
		results[request.Field] = facets[:min(size, len(facets))]
	}
	return results, nil
}

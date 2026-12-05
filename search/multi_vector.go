/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/pschlump/pluto/vector_search"
)

// LateInteractionSearch performs exact multi-vector retrieval. Each query vector
// contributes the minimum distance to any vector in the document; those minima are
// summed (Chamfer distance). Lower distances rank first, with indexing-order ties.
func (i *Index[ID]) LateInteractionSearch(fieldName string, queries [][]float64, k int) ([]VectorHit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownField, fieldName)
	}
	if field.kind != MultiVectorKind {
		return nil, fmt.Errorf("%w: LateInteractionSearch requires multi-vector field %q", ErrInvalidQuery, fieldName)
	}
	return i.scoreLateInteractions(field, queries, slices.Sorted(maps.Keys(field.multiVectors)), k)
}

// LateInteractionApprox uses HNSW nearest vectors to generate candidate documents,
// then computes exact Chamfer scores for those candidates. Candidates defaults to
// max(10,k) nearest vectors per query. Approximate candidate recall is not exact.
func (i *Index[ID]) LateInteractionApprox(fieldName string, queries [][]float64, k, candidates, efSearch int) ([]VectorHit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownField, fieldName)
	}
	if field.kind != MultiVectorKind {
		return nil, fmt.Errorf("%w: LateInteractionApprox requires multi-vector field %q", ErrInvalidQuery, fieldName)
	}
	if candidates == 0 {
		candidates = max(10, k)
	}
	candidateDocuments := make(map[int]struct{})
	for _, query := range queries {
		if field.multiANN != nil {
			hits, err := field.multiANN.Search(query, candidates, efSearch)
			if err != nil {
				return nil, err
			}
			for _, hit := range hits {
				candidateDocuments[field.multiANNDocs[hit.ID]] = struct{}{}
			}
		}
		for _, segment := range field.multiANNSegments {
			hits, err := segment.index.Search(query, candidates, efSearch)
			if err != nil {
				return nil, err
			}
			for _, hit := range hits {
				oldDocument := segment.ordDocs[hit.ID]
				if oldDocument >= 0 {
					if document := segment.documents[oldDocument]; document >= 0 {
						candidateDocuments[document] = struct{}{}
					}
				}
			}
		}
	}
	return i.scoreLateInteractions(field, queries, slices.Sorted(maps.Keys(candidateDocuments)), k)
}

func (i *Index[ID]) scoreLateInteractions(field *fieldData, queries [][]float64, documents []int, k int) ([]VectorHit[ID], error) {
	if len(queries) == 0 {
		return nil, fmt.Errorf("%w: no query vectors", ErrInvalidQuery)
	}
	for _, query := range queries {
		if len(query) != field.vectorDim {
			return nil, fmt.Errorf("%w: got %d, want %d", vector_search.ErrDimension, len(query), field.vectorDim)
		}
		for _, value := range query {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return nil, vector_search.ErrInvalid
			}
		}
	}
	distance := field.config.Distance
	if distance == nil {
		distance = vector_search.EuclideanDistance
	}
	hits := make([]VectorHit[ID], 0, len(documents))
	for _, document := range documents {
		total := 0.0
		for _, query := range queries {
			nearest := math.Inf(1)
			for _, vector := range field.multiVectors[document] {
				value, err := distance(query, vector)
				if err != nil {
					return nil, err
				}
				if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
					return nil, vector_search.ErrInvalid
				}
				nearest = min(nearest, value)
			}
			total += nearest
		}
		hits = append(hits, VectorHit[ID]{ID: i.documents[document].id, Distance: total})
	}
	slices.SortStableFunc(hits, func(a, b VectorHit[ID]) int {
		if a.Distance < b.Distance {
			return -1
		}
		if a.Distance > b.Distance {
			return 1
		}
		return i.ids[a.ID] - i.ids[b.ID]
	})
	return hits[:min(k, len(hits))], nil
}

// LateInteractionSearch executes against the current immutable snapshot.
func (s *Searcher[ID]) LateInteractionSearch(field string, queries [][]float64, k int) ([]VectorHit[ID], error) {
	return s.Index().LateInteractionSearch(field, queries, k)
}

// LateInteractionApprox executes against the current immutable snapshot.
func (s *Searcher[ID]) LateInteractionApprox(field string, queries [][]float64, k, candidates, ef int) ([]VectorHit[ID], error) {
	return s.Index().LateInteractionApprox(field, queries, k, candidates, ef)
}

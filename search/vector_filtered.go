/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"

	"github.com/pschlump/pluto/vector_search"
)

// FilteredVectorSearch performs k-NN subject to filter. Filters with at most k
// documents use exact search immediately. Approximate results that cannot fill k
// trigger exact fallback, preserving result completeness rather than returning a
// short approximate page. Context is checked before exact fallback.
func (i *Index[ID]) FilteredVectorSearch(ctx context.Context, fieldName string, query []float64, filter Query, k, efSearch int) ([]VectorHit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, ErrUnknownField
	}
	if field.kind != VectorKind {
		return nil, ErrInvalidQuery
	}
	iterator, err := i.compile(filter)
	if err != nil {
		return nil, err
	}
	allowed := make([]bool, len(i.documents))
	count := 0
	for iterator.next() {
		allowed[iterator.current] = true
		count++
	}
	if count <= k {
		return i.exactVectorSearch(field, query, k, allowed)
	}
	hits, err := i.VectorSearch(fieldName, query, k, efSearch)
	if err != nil {
		return nil, err
	}
	filtered := hits[:0]
	for _, hit := range hits {
		if allowed[i.ids[hit.ID]] {
			filtered = append(filtered, hit)
		}
	}
	if len(filtered) == k {
		return filtered, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return i.exactVectorSearch(field, query, k, allowed)
}

func (i *Index[ID]) exactVectorSearch(field *fieldData, query []float64, k int, allowed []bool) ([]VectorHit[ID], error) {
	documents := make([]vector_search.Document[int], 0)
	if field.vectors != nil {
		for document := range field.vectors.All() {
			if allowed != nil && !allowed[document] {
				continue
			}
			vector, err := field.vectors.Vector(document)
			if err != nil {
				return nil, err
			}
			documents = append(documents, vector_search.Document[int]{ID: document, Vector: vector})
		}
	}
	for _, segment := range field.vectorSegments {
		for oldDocument := range segment.index.All() {
			document := segment.documents[oldDocument]
			if document < 0 || allowed != nil && !allowed[document] {
				continue
			}
			vector, err := segment.index.Vector(oldDocument)
			if err != nil {
				return nil, err
			}
			documents = append(documents, vector_search.Document[int]{ID: document, Vector: vector})
		}
	}
	distance := field.config.Distance
	if distance == nil {
		distance = vector_search.EuclideanDistance
	}
	hits, err := vector_search.Search(documents, query, k, distance)
	if err != nil {
		return nil, err
	}
	result := make([]VectorHit[ID], len(hits))
	for position, hit := range hits {
		result[position] = VectorHit[ID]{ID: i.documents[hit.ID].id, Distance: hit.Distance}
	}
	return result, nil
}

// VectorRecall returns mean recall@k over queries, using exact search as the
// oracle. An empty query slice returns zero. Queries with fewer than k indexed
// documents use the available document count.
func (i *Index[ID]) VectorRecall(fieldName string, queries [][]float64, k, efSearch int) (float64, error) {
	if i == nil || len(queries) == 0 || k <= 0 {
		return 0, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return 0, ErrUnknownField
	}
	if field.kind != VectorKind {
		return 0, ErrInvalidQuery
	}
	total := 0.0
	for _, query := range queries {
		exact, err := i.exactVectorSearch(field, query, k, nil)
		if err != nil {
			return 0, err
		}
		approximate, err := i.VectorSearch(fieldName, query, k, efSearch)
		if err != nil {
			return 0, err
		}
		found := make(map[ID]struct{}, len(approximate))
		for _, hit := range approximate {
			found[hit.ID] = struct{}{}
		}
		matched := 0
		for _, hit := range exact {
			if _, exists := found[hit.ID]; exists {
				matched++
			}
		}
		if len(exact) != 0 {
			total += float64(matched) / float64(len(exact))
		}
	}
	return total / float64(len(queries)), nil
}

// FilteredVectorSearch executes against the current immutable snapshot.
func (s *Searcher[ID]) FilteredVectorSearch(ctx context.Context, field string, query []float64, filter Query, k, ef int) ([]VectorHit[ID], error) {
	return s.Index().FilteredVectorSearch(ctx, field, query, filter, k, ef)
}

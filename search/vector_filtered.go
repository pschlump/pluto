/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"
	"slices"

	"github.com/pschlump/pluto/hnsw"
	"github.com/pschlump/pluto/vector_search"
)

// FilteredVectorSearch performs k-NN subject to filter. Filters with at most k
// documents use exact search immediately. High-breadth requests may select exact
// search when graph exploration is unlikely to be cheaper. Approximate results that
// cannot fill k trigger exact fallback, preserving result completeness rather than
// returning a short approximate page. Context is checked before exact fallback.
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
	if err := validateQuery(filter); err != nil {
		return nil, err
	}
	allowed := make([]bool, len(i.documents))
	count := 0
	if filter.kind == termQuery {
		filterField := i.fields[filter.field]
		if filterField != nil {
			if filterField.kind != TextKind && filterField.kind != KeywordKind {
				return nil, ErrInvalidQuery
			}
			postings := filterField.postings[filter.text]
			for _, entry := range postings {
				allowed[entry.document] = true
			}
			count = len(postings)
		}
	} else {
		iterator, err := i.compile(filter)
		if err != nil {
			return nil, err
		}
		iterator.setScoreNeeded(false)
		for iterator.next() {
			allowed[iterator.current] = true
			count++
		}
	}
	if count <= k || efSearch >= 100 && efSearch >= (count+4)/5 {
		return i.exactVectorSearch(field, query, k, allowed)
	}
	filtered, err := i.approximateFilteredVectorSearch(field, query, k, efSearch, allowed)
	if err != nil {
		return nil, err
	}
	if len(filtered) == k {
		return filtered, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return i.exactVectorSearch(field, query, k, allowed)
}

func (i *Index[ID]) approximateFilteredVectorSearch(field *fieldData, query []float64, k, efSearch int, allowed []bool) ([]VectorHit[ID], error) {
	var internal []hnsw.Hit[int]
	if field.vectors != nil {
		var err error
		internal, err = field.vectors.SearchFiltered(query, k, efSearch, func(document int) bool {
			return allowed[document]
		})
		if err != nil {
			return nil, err
		}
	} else {
		for _, segment := range field.vectorSegments {
			candidates, err := segment.index.SearchFiltered(query, k, efSearch, func(oldDocument int) bool {
				document := segment.documents[oldDocument]
				return document >= 0 && allowed[document]
			})
			if err != nil {
				return nil, err
			}
			for _, hit := range candidates {
				internal = append(internal, hnsw.Hit[int]{ID: segment.documents[hit.ID], Distance: hit.Distance})
			}
		}
		slices.SortStableFunc(internal, func(a, b hnsw.Hit[int]) int {
			if a.Distance < b.Distance {
				return -1
			}
			if a.Distance > b.Distance {
				return 1
			}
			return a.ID - b.ID
		})
		internal = internal[:min(k, len(internal))]
	}
	hits := make([]VectorHit[ID], len(internal))
	for position, hit := range internal {
		hits[position] = VectorHit[ID]{ID: i.documents[hit.ID].id, Distance: hit.Distance}
	}
	return hits, nil
}

func (i *Index[ID]) exactVectorSearch(field *fieldData, query []float64, k int, allowed []bool) ([]VectorHit[ID], error) {
	if field.vectors == nil && len(field.vectorSegments) == 0 {
		distance := field.config.Distance
		if distance == nil {
			distance = vector_search.EuclideanDistance
		}
		_, err := vector_search.Search([]vector_search.Document[int]{}, query, k, distance)
		return nil, err
	}
	if field.vectors != nil {
		var accept func(int) bool
		if allowed != nil {
			accept = func(document int) bool { return allowed[document] }
		}
		internal, err := field.vectors.ExactSearch(query, k, accept)
		if err != nil {
			return nil, err
		}
		result := make([]VectorHit[ID], len(internal))
		for position, hit := range internal {
			result[position] = VectorHit[ID]{ID: i.documents[hit.ID].id, Distance: hit.Distance}
		}
		return result, nil
	}
	queue := make(exactVectorQueue, 0, k)
	for _, segment := range field.vectorSegments {
		internal, err := segment.index.ExactSearch(query, k, func(oldDocument int) bool {
			document := segment.documents[oldDocument]
			return document >= 0 && (allowed == nil || allowed[document])
		})
		if err != nil {
			return nil, err
		}
		for _, hit := range internal {
			queue.add(exactVectorCandidate{document: segment.documents[hit.ID], distance: hit.Distance}, k)
		}
	}
	slices.SortStableFunc(queue, func(a, b exactVectorCandidate) int {
		if a.distance < b.distance {
			return -1
		}
		if a.distance > b.distance {
			return 1
		}
		return a.document - b.document
	})
	result := make([]VectorHit[ID], len(queue))
	for position, hit := range queue {
		result[position] = VectorHit[ID]{ID: i.documents[hit.document].id, Distance: hit.distance}
	}
	return result, nil
}

type exactVectorCandidate struct {
	document int
	distance float64
}

// exactVectorQueue keeps the best candidates with the worst candidate at root.
type exactVectorQueue []exactVectorCandidate

func worseExactVector(a, b exactVectorCandidate) bool {
	if a.distance != b.distance {
		return a.distance > b.distance
	}
	return a.document > b.document
}

func (q *exactVectorQueue) add(candidate exactVectorCandidate, limit int) {
	if len(*q) < limit {
		*q = append(*q, candidate)
		position := len(*q) - 1
		for position > 0 {
			parent := (position - 1) / 2
			if !worseExactVector((*q)[position], (*q)[parent]) {
				break
			}
			(*q)[position], (*q)[parent] = (*q)[parent], (*q)[position]
			position = parent
		}
		return
	}
	if !worseExactVector((*q)[0], candidate) {
		return
	}
	(*q)[0] = candidate
	position := 0
	for {
		left := position*2 + 1
		if left >= len(*q) {
			return
		}
		worst := left
		right := left + 1
		if right < len(*q) && worseExactVector((*q)[right], (*q)[left]) {
			worst = right
		}
		if !worseExactVector((*q)[worst], (*q)[position]) {
			return
		}
		(*q)[position], (*q)[worst] = (*q)[worst], (*q)[position]
		position = worst
	}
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

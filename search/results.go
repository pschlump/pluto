/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"
	"fmt"
	"slices"
)

var ErrCursorMismatch = fmt.Errorf("search: cursor belongs to a different index snapshot")

// Collector receives every query match before top-k, reranking, and pagination.
type Collector[ID comparable] interface {
	Collect(ctx context.Context, id ID, score float64) error
}

// Rescorer reranks or eliminates a bounded first-pass candidate prefix. Its result
// replaces that prefix; noncandidate hits retain their relative order afterward.
type Rescorer[ID comparable] func(ctx context.Context, hits []Hit[ID]) ([]Hit[ID], error)

// Cursor is an offset into one immutable, deterministically ordered snapshot.
// Reusing it after Searcher.Refresh returns ErrCursorMismatch.
type Cursor struct {
	Position   int
	Generation uint64
}

// KeyCursor resumes after a unique document ID in one snapshot and sort order.
type KeyCursor[ID comparable] struct {
	ID              ID
	Generation      uint64
	SortFingerprint uint64
}

// SearchOptions controls application-facing retrieval. K zero defaults to 10.
// Fields nil returns all stored fields; non-nil empty selects none. MaxMatches zero
// defaults to 100,000. Candidates bounds reranking and defaults to at least 100 or
// the requested page end. Sort uses stored fields. Facets count all query matches.
type SearchOptions[ID comparable] struct {
	Query      Query
	K          int
	Fields     []string
	Sort       []SortField
	After      *Cursor
	AfterKey   *KeyCursor[ID]
	MaxMatches int
	Candidates int
	Collector  Collector[ID]
	Rerank     Rescorer[ID]
	Facets     []FacetRequest
	Highlights []HighlightRequest
}

// ResultHit combines score, projected stored fields, and highlighted fragments.
type ResultHit[ID comparable] struct {
	Hit[ID]
	Document   Document[ID]
	Highlights map[string][]string
}

// SearchResults contains one page, original query total, optional next cursor, and
// facet counts. Reranking does not change Total.
type SearchResults[ID comparable] struct {
	Hits    []ResultHit[ID]
	Total   int
	Next    *Cursor
	NextKey *KeyCursor[ID]
	Facets  map[string][]FacetResult
}

// SearchWith executes an application-facing search over an immutable index.
// Context is checked periodically during collection and before result processing.
func (i *Index[ID]) SearchWith(ctx context.Context, options SearchOptions[ID]) (*SearchResults[ID], error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if i == nil || len(i.documents) == 0 {
		return &SearchResults[ID]{}, nil
	}
	if options.K < 0 || options.MaxMatches < 0 || options.Candidates < 0 {
		return nil, fmt.Errorf("%w: negative search option", ErrInvalidConfig)
	}
	if err := validateQuery(options.Query); err != nil {
		return nil, err
	}
	if options.K == 0 {
		options.K = 10
	}
	if options.MaxMatches == 0 {
		options.MaxMatches = 100000
	}
	if options.After != nil && options.AfterKey != nil {
		return nil, fmt.Errorf("%w: both cursor forms supplied", ErrInvalidQuery)
	}
	if options.After != nil && (options.After.Generation != i.generation || options.After.Position < 0) {
		return nil, ErrCursorMismatch
	}
	fingerprint := sortFingerprint(options.Sort)
	if options.AfterKey != nil && (options.AfterKey.Generation != i.generation || options.AfterKey.SortFingerprint != fingerprint) {
		return nil, ErrCursorMismatch
	}
	iterator, err := i.compile(options.Query)
	if err != nil {
		return nil, err
	}
	hits := make([]Hit[ID], 0)
	for iterator.next() {
		if len(hits)%128 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if len(hits) >= options.MaxMatches {
			return nil, fmt.Errorf("%w: more than %d matches", ErrResourceLimit, options.MaxMatches)
		}
		hit := Hit[ID]{ID: i.documents[iterator.current].id, Score: iterator.score}
		if options.Collector != nil {
			if err := options.Collector.Collect(ctx, hit.ID, hit.Score); err != nil {
				return nil, err
			}
		}
		hits = append(hits, hit)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	total := len(hits)
	matches := slices.Clone(hits)
	start := 0
	if options.After != nil {
		start = options.After.Position
	}
	candidateCount := options.Candidates
	if candidateCount == 0 {
		candidateCount = max(100, start+options.K)
	}
	candidateCount = min(candidateCount, len(hits))
	if err := sortSearchHits(i, hits, options.Sort); err != nil {
		return nil, err
	}
	if options.Rerank != nil && candidateCount != 0 {
		reranked, err := options.Rerank(ctx, slices.Clone(hits[:candidateCount]))
		if err != nil {
			return nil, err
		}
		hits = append(reranked, hits[candidateCount:]...)
	}
	if options.AfterKey != nil {
		start = -1
		for position, hit := range hits {
			if hit.ID == options.AfterKey.ID {
				start = position + 1
				break
			}
		}
		if start < 0 {
			return nil, ErrCursorMismatch
		}
	}
	if start > len(hits) {
		start = len(hits)
	}
	end := min(len(hits), start+options.K)
	page := hits[start:end]
	results := &SearchResults[ID]{Total: total, Hits: make([]ResultHit[ID], len(page))}
	for position, hit := range page {
		document, err := i.projectDocument(hit.ID, options.Fields)
		if err != nil {
			return nil, err
		}
		highlights, err := i.highlightDocument(document, options.Query, options.Highlights)
		if err != nil {
			return nil, err
		}
		results.Hits[position] = ResultHit[ID]{Hit: hit, Document: document, Highlights: highlights}
	}
	if end < len(hits) {
		results.Next = &Cursor{Position: end, Generation: i.generation}
		results.NextKey = &KeyCursor[ID]{ID: hits[end-1].ID, Generation: i.generation, SortFingerprint: fingerprint}
	}
	results.Facets, err = i.computeFacets(matches, options.Facets)
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (i *Index[ID]) projectDocument(id ID, fields []string) (Document[ID], error) {
	document, _ := i.Document(id)
	if fields == nil {
		return document, nil
	}
	selected := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		selected[field] = struct{}{}
	}
	projected := Document[ID]{ID: id, Fields: make([]Field, 0, len(fields))}
	for _, field := range document.Fields {
		if _, exists := selected[field.Name]; exists {
			projected.Fields = append(projected.Fields, cloneField(field))
		}
	}
	return projected, nil
}

// SearchWith executes against the searcher's current immutable snapshot.
func (s *Searcher[ID]) SearchWith(ctx context.Context, options SearchOptions[ID]) (*SearchResults[ID], error) {
	return s.Index().SearchWith(ctx, options)
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"math"
	"slices"

	"github.com/pschlump/pluto/hnsw"
	"github.com/pschlump/pluto/rank_fusion"
)

// VectorHit is one approximate nearest neighbor. Equal distances use indexing
// order through the HNSW index's internal integer IDs.
type VectorHit[ID comparable] struct {
	ID       ID
	Distance float64
}

// ExactVectorSearch exhaustively scores every live vector and returns recall-1.0
// top-k results with indexing-order distance ties.
func (i *Index[ID]) ExactVectorSearch(fieldName string, query []float64, k int) ([]VectorHit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownField, fieldName)
	}
	if field.kind != VectorKind {
		return nil, fmt.Errorf("%w: ExactVectorSearch requires vector field %q", ErrInvalidQuery, fieldName)
	}
	return i.exactVectorSearch(field, query, k, nil)
}

// VectorSearch returns approximate top-k nearest neighbors for a vector field.
// efSearch controls HNSW breadth; zero selects the field's default. k<=0 returns
// no hits. Unknown fields and invalid dimensions return errors.
func (i *Index[ID]) VectorSearch(fieldName string, query []float64, k, efSearch int) ([]VectorHit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	field := i.fields[fieldName]
	if field == nil {
		return nil, fmt.Errorf("%w: %q", ErrUnknownField, fieldName)
	}
	if field.kind != VectorKind {
		return nil, fmt.Errorf("%w: VectorSearch requires vector field %q", ErrInvalidQuery, fieldName)
	}
	var internal []hnsw.Hit[int]
	var err error
	if field.vectors != nil {
		internal, err = field.vectors.Search(query, k, efSearch)
	} else {
		for _, segment := range field.vectorSegments {
			candidates, searchErr := segment.index.Search(query, segment.index.Len(), efSearch)
			if searchErr != nil {
				return nil, searchErr
			}
			for _, hit := range candidates {
				if document := segment.documents[hit.ID]; document >= 0 {
					internal = append(internal, hnsw.Hit[int]{ID: document, Distance: hit.Distance})
				}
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
	if err != nil {
		return nil, err
	}
	hits := make([]VectorHit[ID], len(internal))
	for position, hit := range internal {
		hits[position] = VectorHit[ID]{ID: i.documents[hit.ID].id, Distance: hit.Distance}
	}
	return hits, nil
}

// HybridConfig controls reciprocal-rank fusion of lexical and vector retrieval.
// Candidates defaults to max(100,k), RankConstant to 60, and both weights to 1.
// Weights must be positive and finite. Candidates applies independently to each
// retrieval path; final hybrid results contain at most k IDs.
type HybridConfig struct {
	Lexical       Query
	VectorField   string
	Vector        []float64
	Candidates    int
	EfSearch      int
	RankConstant  float64
	LexicalWeight float64
	VectorWeight  float64
}

// Hybrid executes lexical and vector retrieval, then combines their ranks with
// weighted reciprocal rank fusion. Vector scores and BM25 scores are never added
// directly. The vector path is approximate; exact recall is not guaranteed.
func (i *Index[ID]) Hybrid(config HybridConfig, k int) ([]Hit[ID], error) {
	if k <= 0 || i == nil {
		return nil, nil
	}
	if config.Candidates < 0 || math.IsNaN(config.RankConstant) || math.IsInf(config.RankConstant, 0) || config.RankConstant < 0 {
		return nil, fmt.Errorf("%w: invalid hybrid candidates or rank constant", ErrInvalidConfig)
	}
	if config.Candidates == 0 {
		config.Candidates = max(100, k)
	}
	if config.RankConstant == 0 {
		config.RankConstant = 60
	}
	if config.LexicalWeight == 0 {
		config.LexicalWeight = 1
	}
	if config.VectorWeight == 0 {
		config.VectorWeight = 1
	}
	if math.IsNaN(config.LexicalWeight) || math.IsInf(config.LexicalWeight, 0) || config.LexicalWeight <= 0 || math.IsNaN(config.VectorWeight) || math.IsInf(config.VectorWeight, 0) || config.VectorWeight <= 0 {
		return nil, fmt.Errorf("%w: hybrid weights must be positive and finite", ErrInvalidConfig)
	}
	lexical, err := i.Search(config.Lexical, config.Candidates)
	if err != nil {
		return nil, err
	}
	vectors, err := i.VectorSearch(config.VectorField, config.Vector, config.Candidates, config.EfSearch)
	if err != nil {
		return nil, err
	}
	lexicalIDs := make([]ID, len(lexical))
	for position, hit := range lexical {
		lexicalIDs[position] = hit.ID
	}
	vectorIDs := make([]ID, len(vectors))
	for position, hit := range vectors {
		vectorIDs[position] = hit.ID
	}
	fused, err := rank_fusion.FuseWeighted(config.RankConstant,
		rank_fusion.WeightedList[ID]{IDs: lexicalIDs, Weight: config.LexicalWeight},
		rank_fusion.WeightedList[ID]{IDs: vectorIDs, Weight: config.VectorWeight},
	)
	if err != nil {
		return nil, err
	}
	fused = fused[:min(k, len(fused))]
	hits := make([]Hit[ID], len(fused))
	for position, result := range fused {
		hits[position] = Hit[ID]{ID: result.ID, Score: result.Score}
	}
	return hits, nil
}

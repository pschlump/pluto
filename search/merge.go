/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"slices"
)

type indexSegment[ID comparable] struct {
	index   *Index[ID]
	deleted map[ID]struct{}
}

// mergeIndexes merges immutable segments without reanalysis or HNSW rebuilding.
// Lexical postings and stored fields are reused; vector hits use composed document
// maps so deletions remain correct across repeated merges.
func mergeIndexes[ID comparable](config Config, segments ...indexSegment[ID]) (*Index[ID], error) {
	result := &Index[ID]{
		generation: indexGeneration.Add(1),
		ids:        make(map[ID]int), fields: make(map[string]*fieldData),
		k1: config.K1, b: config.B, maxExpansions: config.MaxExpansions,
	}
	mappings := make([][]int, len(segments))
	for segmentIndex, segment := range segments {
		if segment.index == nil {
			continue
		}
		mapping := make([]int, len(segment.index.documents))
		for oldDocument, document := range segment.index.documents {
			mapping[oldDocument] = -1
			if _, removed := segment.deleted[document.id]; removed {
				continue
			}
			if _, exists := result.ids[document.id]; exists {
				return nil, fmt.Errorf("%w during segment merge: %v", ErrDuplicateID, document.id)
			}
			mapping[oldDocument] = len(result.documents)
			result.ids[document.id] = len(result.documents)
			result.documents = append(result.documents, document)
		}
		mappings[segmentIndex] = mapping
	}
	for segmentIndex, segment := range segments {
		if segment.index == nil {
			continue
		}
		mapping := mappings[segmentIndex]
		for name, source := range segment.index.fields {
			target := result.fields[name]
			if target == nil {
				target = &fieldData{
					name: name, kind: source.kind, analyze: source.analyze, analyzeTokens: source.analyzeTokens,
					boost: source.boost, lengths: make([]int, len(result.documents)),
					present: make([]bool, len(result.documents)), nextPosition: make([]int, len(result.documents)),
					config: source.config, defaultAnalysis: source.defaultAnalysis,
				}
				if source.kind == TextKind || source.kind == KeywordKind {
					target.postings = make(map[string][]posting)
				}
				result.fields[name] = target
			}
			if !compatibleFieldKinds(target.kind, source.kind) {
				return nil, fmt.Errorf("%w: field %q changes kind during merge", ErrInvalidField, name)
			}
			for oldDocument, newDocument := range mapping {
				if newDocument < 0 {
					continue
				}
				target.lengths[newDocument] = source.lengths[oldDocument]
				target.present[newDocument] = source.present[oldDocument]
				target.totalLength += source.lengths[oldDocument]
				if source.present[oldDocument] {
					target.docCount++
				}
			}
			for term, postings := range source.postings {
				for _, entry := range postings {
					newDocument := mapping[entry.document]
					if newDocument < 0 {
						continue
					}
					target.postings[term] = append(target.postings[term], posting{
						document: newDocument, frequency: entry.frequency, positions: entry.positions,
					})
				}
			}
			for _, entry := range source.numbers {
				if newDocument := mapping[entry.document]; newDocument >= 0 {
					target.numbers = append(target.numbers, numberEntry{value: entry.value, document: newDocument})
				}
			}
			if source.vectors != nil {
				target.vectorSegments = append(target.vectorSegments, vectorSegment{index: source.vectors, documents: mapping})
			}
			if source.multiVectors != nil {
				if target.multiVectors == nil {
					target.multiVectors = make(map[int][][]float64)
					target.vectorDim = source.vectorDim
				}
				for oldDocument, newDocument := range mapping {
					if newDocument >= 0 && source.multiVectors[oldDocument] != nil {
						target.multiVectors[newDocument] = source.multiVectors[oldDocument]
					}
				}
			}
			if source.multiANN != nil {
				target.multiANNSegments = append(target.multiANNSegments, multiANNSegment{
					index: source.multiANN, ordDocs: source.multiANNDocs, documents: mapping,
				})
			}
			for _, annPart := range source.multiANNSegments {
				composed := make([]int, len(annPart.documents))
				for oldDocument, sourceDocument := range annPart.documents {
					composed[oldDocument] = -1
					if sourceDocument >= 0 {
						composed[oldDocument] = mapping[sourceDocument]
					}
				}
				target.multiANNSegments = append(target.multiANNSegments, multiANNSegment{index: annPart.index, ordDocs: annPart.ordDocs, documents: composed})
			}
			if source.spatial != nil {
				target.spatialSegments = append(target.spatialSegments, spatialSegment{tree: source.spatial, documents: mapping})
			}
			for _, spatialPart := range source.spatialSegments {
				composed := make([]int, len(spatialPart.documents))
				for index, oldDocument := range spatialPart.documents {
					composed[index] = -1
					if oldDocument >= 0 {
						composed[index] = mapping[oldDocument]
					}
				}
				target.spatialSegments = append(target.spatialSegments, spatialSegment{tree: spatialPart.tree, documents: composed})
			}
			if source.spatialShapes != nil {
				if target.spatialShapes == nil {
					target.spatialShapes = make(map[int][]Field)
				}
				for oldDocument, newDocument := range mapping {
					if newDocument >= 0 && source.spatialShapes[oldDocument] != nil {
						target.spatialShapes[newDocument] = source.spatialShapes[oldDocument]
					}
				}
			}
			for _, vectorPart := range source.vectorSegments {
				composed := make([]int, len(vectorPart.documents))
				for index, oldDocument := range vectorPart.documents {
					composed[index] = -1
					if oldDocument >= 0 {
						composed[index] = mapping[oldDocument]
					}
				}
				target.vectorSegments = append(target.vectorSegments, vectorSegment{index: vectorPart.index, documents: composed})
			}
		}
	}
	for _, field := range result.fields {
		if field.docCount != 0 {
			field.averageLen = float64(field.totalLength) / float64(field.docCount)
		}
		field.precomputeScores(config.K1, config.B)
		slices.SortStableFunc(field.numbers, func(a, b numberEntry) int {
			if a.value < b.value {
				return -1
			}
			if a.value > b.value {
				return 1
			}
			return a.document - b.document
		})
		if field.postings != nil {
			field.dictionary = make([]string, 0, len(field.postings))
			for term := range field.postings {
				field.dictionary = append(field.dictionary, term)
			}
			slices.Sort(field.dictionary)
		}
	}
	return result, nil
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"maps"
	"slices"
	"unicode/utf8"
)

func tryAppendIndexes[ID comparable](config Config, segments []indexSegment[ID]) (*Index[ID], bool) {
	if len(segments) != 2 || segments[0].index == nil || segments[1].index == nil || len(segments[1].deleted) != 0 {
		return nil, false
	}
	base, pending := segments[0].index, segments[1].index
	for id := range segments[0].deleted {
		if _, exists := base.ids[id]; exists {
			return nil, false
		}
	}
	for _, document := range pending.documents {
		if _, exists := base.ids[document.id]; exists {
			return nil, false
		}
	}
	offset := len(base.documents)
	result := &Index[ID]{
		generation: indexGeneration.Add(1),
		documents:  make([]storedDocument[ID], 0, offset+len(pending.documents)),
		ids:        make(map[ID]int, offset+len(pending.documents)),
		fields:     make(map[string]*fieldData, len(base.fields)+len(pending.fields)),
		k1:         config.K1, b: config.B, maxExpansions: config.MaxExpansions,
	}
	result.documents = append(result.documents, base.documents...)
	result.documents = append(result.documents, pending.documents...)
	for document, entry := range base.documents {
		result.ids[entry.id] = document
	}
	for document, entry := range pending.documents {
		result.ids[entry.id] = offset + document
	}
	for name, source := range base.fields {
		result.fields[name] = cloneAppendField(source, len(pending.documents), config)
	}
	for name, source := range pending.fields {
		target := result.fields[name]
		existing := target != nil
		if target == nil {
			target = newAppendField(source, len(result.documents), config)
			result.fields[name] = target
		}
		if !compatibleFieldKinds(target.kind, source.kind) {
			return nil, false
		}
		newTerms := appendPendingField(target, source, offset)
		if existing {
			extendAppendDictionary(target, newTerms)
		}
	}
	for _, field := range result.fields {
		if field.docCount != 0 {
			field.averageLen = float64(field.totalLength) / float64(field.docCount)
		}
		slices.SortStableFunc(field.numbers, compareNumberEntries)
		if field.postings != nil && field.dictionary == nil {
			field.buildDictionary()
		}
	}
	return result, true
}

func cloneAppendField(source *fieldData, extra int, config Config) *fieldData {
	cloned := *source
	target := &cloned
	total := len(source.lengths) + extra
	target.lengths = append(slices.Clone(source.lengths), make([]int, extra)...)
	target.present = append(slices.Clone(source.present), make([]bool, extra)...)
	target.nextPosition = append(slices.Clone(source.nextPosition), make([]int, extra)...)
	target.postings = maps.Clone(source.postings)
	target.numbers = slices.Clone(source.numbers)
	target.multiVectors = maps.Clone(source.multiVectors)
	target.spatialShapes = maps.Clone(source.spatialShapes)
	target.dictionary = slices.Clone(source.dictionary)
	target.dictionaryRunes = slices.Clone(source.dictionaryRunes)
	target.dictionaryASCII = slices.Clone(source.dictionaryASCII)
	target.dictionaryAlphabet = slices.Clone(source.dictionaryAlphabet)
	target.topPostings = nil
	target.scoreCache = newPostingScoreCache(config)
	target.vectors = nil
	target.vectorSegments = nil
	if source.vectors != nil {
		target.vectorSegments = append(target.vectorSegments, vectorSegment{index: source.vectors, documents: offsetMapping(len(source.lengths), 0)})
	}
	target.vectorSegments = append(target.vectorSegments, source.vectorSegments...)
	target.multiANN = nil
	target.multiANNDocs = nil
	target.multiANNSegments = nil
	if source.multiANN != nil {
		target.multiANNSegments = append(target.multiANNSegments, multiANNSegment{
			index: source.multiANN, ordDocs: source.multiANNDocs, documents: offsetMapping(len(source.lengths), 0),
		})
	}
	target.multiANNSegments = append(target.multiANNSegments, source.multiANNSegments...)
	target.spatial = nil
	target.spatialSegments = nil
	if source.spatial != nil {
		target.spatialSegments = append(target.spatialSegments, spatialSegment{tree: source.spatial, documents: offsetMapping(len(source.lengths), 0)})
	}
	target.spatialSegments = append(target.spatialSegments, source.spatialSegments...)
	if total == 0 {
		target.lengths, target.present, target.nextPosition = nil, nil, nil
	}
	return target
}

func newAppendField(source *fieldData, documents int, config Config) *fieldData {
	target := &fieldData{
		name: source.name, kind: source.kind, analyze: source.analyze, analyzeTokens: source.analyzeTokens,
		boost: source.boost, lengths: make([]int, documents), present: make([]bool, documents),
		nextPosition: make([]int, documents), vectorDim: source.vectorDim, config: source.config,
		defaultAnalysis: source.defaultAnalysis, scoreCache: newPostingScoreCache(config),
	}
	if source.kind == TextKind || source.kind == KeywordKind {
		target.postings = make(map[string][]posting)
	}
	return target
}

func newPostingScoreCache(config Config) *postingScoreCache {
	return &postingScoreCache{k1: config.K1, b: config.B, entries: make(map[string]cachedPostingScores)}
}

func appendPendingField(target, source *fieldData, offset int) []string {
	for oldDocument, newDocument := range offsetMapping(len(source.lengths), offset) {
		target.lengths[newDocument] = source.lengths[oldDocument]
		target.present[newDocument] = source.present[oldDocument]
		target.nextPosition[newDocument] = source.nextPosition[oldDocument]
		target.totalLength += source.lengths[oldDocument]
		if source.present[oldDocument] {
			target.docCount++
		}
	}
	newTerms := make([]string, 0)
	for term, postings := range source.postings {
		if len(target.postings[term]) == 0 {
			newTerms = append(newTerms, term)
		}
		combined := make([]posting, len(target.postings[term]), len(target.postings[term])+len(postings))
		copy(combined, target.postings[term])
		for _, entry := range postings {
			entry.document += offset
			entry.score = 0
			combined = append(combined, entry)
		}
		target.postings[term] = combined
	}
	for _, entry := range source.numbers {
		entry.document += offset
		target.numbers = append(target.numbers, entry)
	}
	if source.vectors != nil {
		target.vectorSegments = append(target.vectorSegments, vectorSegment{index: source.vectors, documents: offsetMapping(len(source.lengths), offset)})
	}
	for _, part := range source.vectorSegments {
		target.vectorSegments = append(target.vectorSegments, vectorSegment{index: part.index, documents: offsetComposedMapping(part.documents, offset)})
	}
	if source.multiVectors != nil {
		if target.multiVectors == nil {
			target.multiVectors = make(map[int][][]float64)
			target.vectorDim = source.vectorDim
		}
		for oldDocument, vectors := range source.multiVectors {
			target.multiVectors[offset+oldDocument] = vectors
		}
	}
	if source.multiANN != nil {
		target.multiANNSegments = append(target.multiANNSegments, multiANNSegment{
			index: source.multiANN, ordDocs: source.multiANNDocs, documents: offsetMapping(len(source.lengths), offset),
		})
	}
	for _, part := range source.multiANNSegments {
		target.multiANNSegments = append(target.multiANNSegments, multiANNSegment{
			index: part.index, ordDocs: part.ordDocs, documents: offsetComposedMapping(part.documents, offset),
		})
	}
	if source.spatial != nil {
		target.spatialSegments = append(target.spatialSegments, spatialSegment{tree: source.spatial, documents: offsetMapping(len(source.lengths), offset)})
	}
	for _, part := range source.spatialSegments {
		target.spatialSegments = append(target.spatialSegments, spatialSegment{tree: part.tree, documents: offsetComposedMapping(part.documents, offset)})
	}
	if source.spatialShapes != nil {
		if target.spatialShapes == nil {
			target.spatialShapes = make(map[int][]Field)
		}
		for oldDocument, shapes := range source.spatialShapes {
			target.spatialShapes[offset+oldDocument] = shapes
		}
	}
	slices.Sort(newTerms)
	return newTerms
}

func extendAppendDictionary(field *fieldData, terms []string) {
	for _, term := range terms {
		position, _ := slices.BinarySearch(field.dictionary, term)
		field.dictionary = slices.Insert(field.dictionary, position, term)
		field.dictionaryRunes = slices.Insert(field.dictionaryRunes, position, utf8.RuneCountInString(term))
		ascii := asciiString(term)
		field.dictionaryASCII = slices.Insert(field.dictionaryASCII, position, ascii)
		field.dictionaryAllASCII = field.dictionaryAllASCII && ascii
		if ascii && field.dictionaryAllASCII {
			for index := range len(term) {
				value := term[index]
				position, exists := slices.BinarySearch(field.dictionaryAlphabet, value)
				if !exists {
					field.dictionaryAlphabet = slices.Insert(field.dictionaryAlphabet, position, value)
				}
			}
		}
	}
	if !field.dictionaryAllASCII {
		field.dictionaryAlphabet = nil
	}
}

func offsetMapping(count, offset int) []int {
	mapping := make([]int, count)
	for position := range mapping {
		mapping[position] = position + offset
	}
	return mapping
}

func offsetComposedMapping(source []int, offset int) []int {
	mapping := make([]int, len(source))
	for position, document := range source {
		mapping[position] = -1
		if document >= 0 {
			mapping[position] = document + offset
		}
	}
	return mapping
}

func compareNumberEntries(a, b numberEntry) int {
	if a.value < b.value {
		return -1
	}
	if a.value > b.value {
		return 1
	}
	return a.document - b.document
}

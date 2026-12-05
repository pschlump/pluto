/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package bm25 implements an immutable, in-memory inverted index with BM25
// ranking. It indexes one text field per document and returns caller-supplied
// document IDs; original document text is not retained.
//
// An Index is built from a batch with New. Search treats query terms as a
// disjunction (OR), counts each distinct analyzed query term once, and returns
// at most k hits in descending score order. Equal scores retain input document
// order. Explain reports the contribution of each query term for one document.
//
// The default analyzer splits at Unicode letter/number boundaries and lowercases
// letters. It is not UAX #29 word segmentation, stemming, or locale-sensitive
// folding. Supply Config.Analyze for domain-specific tokenization.
//
// Index construction is O(total tokens) expected time. A query costs O(sum of
// selected postings lengths + matches log k) time and O(matches + k) space.
// Empty documents count toward collection size but have no postings. The index
// is immutable after construction and safe for concurrent queries; an analyzer
// shared between queries must itself support that use.
package bm25

import (
	"container/heap"
	"fmt"
	"iter"
	"math"
)

// Analyzer converts document or query text into index terms.
type Analyzer func(text string) []string

// Document is one input document. IDs must be unique within an index.
type Document[ID comparable] struct {
	ID   ID
	Text string
}

// Config controls BM25 ranking and text analysis. Use New without a Config for
// K1=1.2, B=0.75, and UnicodeWords. When a Config is supplied, K1 must be
// positive and finite, B must be finite and in [0,1], and a nil Analyze selects
// UnicodeWords. B=0 disables document-length normalization; B=1 applies it fully.
type Config struct {
	K1      float64
	B       float64
	Analyze Analyzer
}

// Hit is one ranked search result.
type Hit[ID comparable] struct {
	ID    ID
	Score float64
}

// TermExplanation describes one analyzed query term's contribution.
type TermExplanation struct {
	Term                     string
	TermFrequency            int
	DocumentFrequency        int
	InverseDocumentFrequency float64
	Score                    float64
}

// Explanation is the complete BM25 score breakdown for one document and query.
// Terms follows first occurrence order in the analyzed query, with duplicates
// removed. Terms absent from the document are included with a zero score.
type Explanation[ID comparable] struct {
	ID    ID
	Score float64
	Terms []TermExplanation
}

type document[ID comparable] struct {
	id     ID
	length int
}

type posting struct {
	document  int
	frequency int
}

// Index is an immutable BM25 index. A nil *Index behaves as an empty index.
type Index[ID comparable] struct {
	documents  []document[ID]
	ids        map[ID]int
	postings   map[string][]posting
	analyze    Analyzer
	k1         float64
	b          float64
	averageLen float64
}

// DefaultConfig returns the conventional BM25 parameters and default analyzer.
func DefaultConfig() Config {
	return Config{K1: 1.2, B: 0.75, Analyze: UnicodeWords}
}

// New builds an immutable index from documents. It accepts zero or one Config;
// omitted configuration uses DefaultConfig. Duplicate IDs and invalid or
// multiple configurations return an error. Input slices and analyzer results
// are not retained.
func New[ID comparable](documents []Document[ID], options ...Config) (*Index[ID], error) {
	if len(options) > 1 {
		return nil, fmt.Errorf("bm25: New accepts at most one Config, got %d", len(options))
	}
	config := DefaultConfig()
	if len(options) == 1 {
		config = options[0]
		if config.Analyze == nil {
			config.Analyze = UnicodeWords
		}
	}
	if math.IsNaN(config.K1) || math.IsInf(config.K1, 0) || config.K1 <= 0 {
		return nil, fmt.Errorf("bm25: K1 must be positive and finite, got %g", config.K1)
	}
	if math.IsNaN(config.B) || math.IsInf(config.B, 0) || config.B < 0 || config.B > 1 {
		return nil, fmt.Errorf("bm25: B must be finite and in [0,1], got %g", config.B)
	}

	index := &Index[ID]{
		documents: make([]document[ID], len(documents)),
		ids:       make(map[ID]int, len(documents)),
		postings:  make(map[string][]posting),
		analyze:   config.Analyze,
		k1:        config.K1,
		b:         config.B,
	}
	totalLength := 0
	for number, input := range documents {
		if previous, exists := index.ids[input.ID]; exists {
			return nil, fmt.Errorf("bm25: duplicate document ID %v at positions %d and %d", input.ID, previous, number)
		}
		index.ids[input.ID] = number
		counts := termFrequencies(config.Analyze(input.Text))
		index.documents[number] = document[ID]{id: input.ID, length: counts.total}
		totalLength += counts.total
		for term, frequency := range counts.values {
			index.postings[term] = append(index.postings[term], posting{document: number, frequency: frequency})
		}
	}
	if len(documents) != 0 {
		index.averageLen = float64(totalLength) / float64(len(documents))
	}
	return index, nil
}

// Len returns the number of indexed documents, including empty documents.
func (i *Index[ID]) Len() int {
	if i == nil {
		return 0
	}
	return len(i.documents)
}

// VocabularySize returns the number of distinct indexed terms.
func (i *Index[ID]) VocabularySize() int {
	if i == nil {
		return 0
	}
	return len(i.postings)
}

// AverageDocumentLength returns the mean analyzed document length. Empty
// documents are included in the mean; an empty index returns zero.
func (i *Index[ID]) AverageDocumentLength() float64 {
	if i == nil {
		return 0
	}
	return i.averageLen
}

// Search analyzes query and returns its highest-scoring documents. Terms are
// ORed and duplicate analyzed query terms are counted once. k<=0, an empty or
// nil index, and a query with no known terms return no hits. The returned slice
// is newly allocated.
func (i *Index[ID]) Search(query string, k int) []Hit[ID] {
	if i == nil || k <= 0 || len(i.documents) == 0 {
		return nil
	}
	terms := uniqueTerms(i.analyze(query))
	if len(terms) == 0 {
		return nil
	}
	scores := make(map[int]float64)
	for _, term := range terms {
		postings := i.postings[term]
		if len(postings) == 0 {
			continue
		}
		idf := inverseDocumentFrequency(len(i.documents), len(postings))
		for _, posting := range postings {
			scores[posting.document] += i.score(posting.frequency, indexDocumentLength(i, posting.document), idf)
		}
	}
	if len(scores) == 0 {
		return nil
	}

	results := make(hitHeap[ID], 0, min(k, len(scores)))
	for number, score := range scores {
		hit := scoredHit[ID]{Hit: Hit[ID]{ID: i.documents[number].id, Score: score}, document: number}
		if results.Len() < k {
			heap.Push(&results, hit)
		} else if betterHit(hit, results[0]) {
			results[0] = hit
			heap.Fix(&results, 0)
		}
	}
	heap.Init(&results)
	hits := make([]Hit[ID], len(results))
	for n := len(results) - 1; n >= 0; n-- {
		hits[n] = heap.Pop(&results).(scoredHit[ID]).Hit
	}
	return hits
}

// Explain returns a term-by-term score breakdown for id and query. The second
// result reports whether id exists. Unknown query terms and terms absent from
// the document have zero inverse document frequency and score. Query duplicate
// handling matches Search.
func (i *Index[ID]) Explain(id ID, query string) (Explanation[ID], bool) {
	if i == nil {
		return Explanation[ID]{}, false
	}
	number, exists := i.ids[id]
	if !exists {
		return Explanation[ID]{}, false
	}
	result := Explanation[ID]{ID: id}
	for _, term := range uniqueTerms(i.analyze(query)) {
		entry := TermExplanation{Term: term, DocumentFrequency: len(i.postings[term])}
		for _, posting := range i.postings[term] {
			if posting.document == number {
				entry.TermFrequency = posting.frequency
				break
			}
		}
		if entry.TermFrequency != 0 {
			entry.InverseDocumentFrequency = inverseDocumentFrequency(len(i.documents), entry.DocumentFrequency)
			entry.Score = i.score(entry.TermFrequency, indexDocumentLength(i, number), entry.InverseDocumentFrequency)
			result.Score += entry.Score
		}
		result.Terms = append(result.Terms, entry)
	}
	return result, true
}

// All returns document IDs in input order as a lazy sequence. The sequence
// captures an immutable index and may be consumed concurrently with queries.
func (i *Index[ID]) All() iter.Seq[ID] {
	return func(yield func(ID) bool) {
		if i == nil {
			return
		}
		for _, document := range i.documents {
			if !yield(document.id) {
				return
			}
		}
	}
}

func indexDocumentLength[ID comparable](i *Index[ID], number int) int {
	return i.documents[number].length
}

func inverseDocumentFrequency(documents, documentFrequency int) float64 {
	return math.Log1p((float64(documents-documentFrequency) + 0.5) / (float64(documentFrequency) + 0.5))
}

func (i *Index[ID]) score(frequency, length int, idf float64) float64 {
	normalization := 1 - i.b
	if i.averageLen != 0 {
		normalization += i.b * float64(length) / i.averageLen
	}
	return idf * float64(frequency) * (i.k1 + 1) / (float64(frequency) + i.k1*normalization)
}

type frequencies struct {
	values map[string]int
	total  int
}

func termFrequencies(tokens []string) frequencies {
	result := frequencies{values: make(map[string]int)}
	for _, term := range tokens {
		if term == "" {
			continue
		}
		result.values[term]++
		result.total++
	}
	return result
}

func uniqueTerms(tokens []string) []string {
	seen := make(map[string]struct{}, len(tokens))
	result := make([]string, 0, len(tokens))
	for _, term := range tokens {
		if term == "" {
			continue
		}
		if _, exists := seen[term]; exists {
			continue
		}
		seen[term] = struct{}{}
		result = append(result, term)
	}
	return result
}

type scoredHit[ID comparable] struct {
	Hit[ID]
	document int
}

// hitHeap keeps the worst retained hit at the root.
type hitHeap[ID comparable] []scoredHit[ID]

func (h hitHeap[ID]) Len() int { return len(h) }
func (h hitHeap[ID]) Less(a, b int) bool {
	return betterHit(h[b], h[a])
}
func (h hitHeap[ID]) Swap(a, b int) { h[a], h[b] = h[b], h[a] }
func (h *hitHeap[ID]) Push(value any) {
	*h = append(*h, value.(scoredHit[ID]))
}
func (h *hitHeap[ID]) Pop() any {
	old := *h
	last := len(old) - 1
	value := old[last]
	old[last] = scoredHit[ID]{}
	*h = old[:last]
	return value
}

func betterHit[ID comparable](a, b scoredHit[ID]) bool {
	if a.Score != b.Score {
		return a.Score > b.Score
	}
	return a.document < b.document
}

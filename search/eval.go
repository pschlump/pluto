/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"math"
	"math/bits"
	"slices"
	"sort"
	"sync"
)

// Hit is one lexical or hybrid result. Equal scores use indexing order.
type Hit[ID comparable] struct {
	ID    ID
	Score float64
}

// TermExplanation describes one term's BM25 contribution to a document score.
type TermExplanation struct {
	Field                    string
	Term                     string
	TermFrequency            int
	DocumentFrequency        int
	InverseDocumentFrequency float64
	Boost                    float64
	Score                    float64
}

// Explanation describes a document's match and score. Boolean child scores are
// the children's independent scores; filters and excluded clauses do not add to
// the parent score. Terms follows analyzed query order, including phrase repeats.
type Explanation[ID comparable] struct {
	ID       ID
	Matched  bool
	Score    float64
	Occur    Occur
	Terms    []TermExplanation
	Children []Explanation[ID]
}

// Search returns at most k hits in descending score order, with indexing-order
// ties. k<=0 returns no hits without evaluating query. Unknown fields return no
// hits; using a query with the wrong known field kind returns an error.
func (i *Index[ID]) Search(query Query, k int) ([]Hit[ID], error) {
	if k <= 0 || i == nil || len(i.documents) == 0 {
		return nil, nil
	}
	if err := validateQuery(query); err != nil {
		return nil, err
	}
	iterator, err := i.compile(query)
	if err != nil {
		return nil, err
	}
	if hits, ok := i.precomputedTermHits(query, iterator, k); ok {
		return hits, nil
	}
	queue := make(hitQueue[ID], 0, min(k, len(i.documents)))
	switch query.kind {
	case termQuery:
		i.collectTerm(iterator, &queue, k)
	case matchQuery, prefixQuery, wildcardQuery, regexpQuery, fuzzyQuery, termRangeQuery:
		i.collectMatch(iterator, &queue, k)
	case phraseQuery:
		i.collectPhrase(iterator, &queue, k)
	default:
		for iterator.next() {
			document := iterator.current
			queue.add(scoredHit[ID]{
				hit: Hit[ID]{ID: i.documents[document].id, Score: iterator.score}, document: document,
			}, k)
		}
	}
	slices.SortStableFunc(queue, func(a, b scoredHit[ID]) int {
		if a.hit.Score > b.hit.Score {
			return -1
		}
		if a.hit.Score < b.hit.Score {
			return 1
		}
		return a.document - b.document
	})
	hits := make([]Hit[ID], len(queue))
	for position, candidate := range queue {
		hits[position] = candidate.hit
	}
	return hits, nil
}

func (i *Index[ID]) precomputedTermHits(query Query, iterator *queryIterator, k int) ([]Hit[ID], bool) {
	if k > precomputedTopK || len(iterator.cursors) != 1 || query.kind != termQuery && query.kind != matchQuery && !expandedQuery(query.kind) {
		return nil, false
	}
	field := i.fields[query.field]
	if field == nil {
		return nil, false
	}
	term := query.text
	if query.kind != termQuery {
		if len(iterator.terms) != 1 {
			return nil, false
		}
		term = iterator.terms[0]
	}
	postings, ranked, exists := field.rankedPostings(term)
	if !exists {
		return nil, false
	}
	count := min(k, len(ranked))
	hits := make([]Hit[ID], count)
	for position, postingIndex := range ranked[:count] {
		entry := postings[postingIndex]
		hits[position] = Hit[ID]{ID: i.documents[entry.document].id, Score: entry.score}
	}
	return hits, true
}

func (i *Index[ID]) collectPhrase(iterator *queryIterator, queue *hitQueue[ID], k int) {
	if iterator.kind != phraseQuery {
		for iterator.next() {
			document := iterator.current
			queue.add(scoredHit[ID]{
				hit: Hit[ID]{ID: i.documents[document].id, Score: iterator.score}, document: document,
			}, k)
		}
		return
	}
	if len(iterator.cursors) == 2 {
		for iterator.advanceTwoTermPhrase(iterator.current + 1) {
			document := iterator.current
			queue.add(scoredHit[ID]{
				hit: Hit[ID]{ID: i.documents[document].id, Score: iterator.score}, document: document,
			}, k)
		}
		return
	}
	for iterator.advancePhrase(iterator.current + 1) {
		document := iterator.current
		queue.add(scoredHit[ID]{
			hit: Hit[ID]{ID: i.documents[document].id, Score: iterator.score}, document: document,
		}, k)
	}
}

func (i *Index[ID]) collectTerm(iterator *queryIterator, queue *hitQueue[ID], k int) {
	for _, posting := range iterator.cursors[0].postings {
		queue.add(scoredHit[ID]{
			hit: Hit[ID]{
				ID:    i.documents[posting.document].id,
				Score: posting.score,
			},
			document: posting.document,
		}, k)
	}
}

func (i *Index[ID]) collectMatch(iterator *queryIterator, queue *hitQueue[ID], k int) {
	if len(iterator.cursors) == 1 {
		i.collectTerm(iterator, queue, k)
		return
	}
	if len(iterator.cursors) == 2 {
		i.collectTwoTerms(iterator, queue, k)
		return
	}
	for {
		nearest := iterator.documents
		score := 0.0
		for position := range iterator.cursors {
			cursor := &iterator.cursors[position]
			if cursor.position >= len(cursor.postings) {
				continue
			}
			posting := cursor.current()
			if posting.document < nearest {
				nearest = posting.document
				score = posting.score
			} else if posting.document == nearest {
				score += posting.score
			}
		}
		if nearest == iterator.documents {
			return
		}
		queue.add(scoredHit[ID]{
			hit: Hit[ID]{ID: i.documents[nearest].id, Score: score}, document: nearest,
		}, k)
		for position := range iterator.cursors {
			cursor := &iterator.cursors[position]
			if cursor.position < len(cursor.postings) && cursor.current().document == nearest {
				cursor.position++
			}
		}
	}
}

func (i *Index[ID]) collectTwoTerms(iterator *queryIterator, queue *hitQueue[ID], k int) {
	left := iterator.cursors[0].postings
	right := iterator.cursors[1].postings
	leftPosition, rightPosition := 0, 0
	for leftPosition < len(left) || rightPosition < len(right) {
		leftDocument, rightDocument := iterator.documents, iterator.documents
		if leftPosition < len(left) {
			leftDocument = left[leftPosition].document
		}
		if rightPosition < len(right) {
			rightDocument = right[rightPosition].document
		}
		document := min(leftDocument, rightDocument)
		score := 0.0
		if leftDocument == document {
			score += left[leftPosition].score
			leftPosition++
		}
		if rightDocument == document {
			score += right[rightPosition].score
			rightPosition++
		}
		queue.add(scoredHit[ID]{
			hit: Hit[ID]{ID: i.documents[document].id, Score: score}, document: document,
		}, k)
	}
}

// Count returns the number of documents matching query without allocating a
// document-wide score array or a top-k result collection.
func (i *Index[ID]) Count(query Query) (int, error) {
	if i == nil || len(i.documents) == 0 {
		return 0, nil
	}
	if err := validateQuery(query); err != nil {
		return 0, err
	}
	iterator, err := i.compile(query)
	if err != nil {
		return 0, err
	}
	iterator.setScoreNeeded(false)
	if query.kind == termQuery {
		return len(iterator.cursors[0].postings), nil
	}
	count := 0
	for iterator.next() {
		count++
	}
	return count, nil
}

// Explain returns a document's match and detailed lexical score. The second
// result reports whether id exists, independently of whether it matches query.
func (i *Index[ID]) Explain(id ID, query Query) (Explanation[ID], bool, error) {
	if i == nil {
		return Explanation[ID]{}, false, nil
	}
	number, exists := i.ids[id]
	if !exists {
		return Explanation[ID]{}, false, nil
	}
	if err := validateQuery(query); err != nil {
		return Explanation[ID]{}, true, err
	}
	explanation, err := i.explain(number, query)
	return explanation, true, err
}

type postingCursor struct {
	postings []posting
	position int
}

func (c *postingCursor) advance(target int) bool {
	if c.position >= len(c.postings) {
		return false
	}
	if c.postings[c.position].document >= target {
		return true
	}
	if c.position+1 < len(c.postings) && c.postings[c.position+1].document >= target {
		c.position++
		return true
	}
	start := c.position + 1
	step := 1
	for start+step < len(c.postings) && c.postings[start+step].document < target {
		start += step
		step *= 2
	}
	end := min(len(c.postings), start+step+1)
	start++
	offset := sort.Search(end-start, func(position int) bool {
		return c.postings[start+position].document >= target
	})
	c.position = start + offset
	return c.position < len(c.postings)
}

func (c *postingCursor) advanceFrom(target, previous int) bool {
	if target == previous+1 {
		if previous >= 0 && c.position < len(c.postings) && c.postings[c.position].document == previous {
			c.position++
		}
		return c.position < len(c.postings)
	}
	return c.advance(target)
}

func (c *postingCursor) current() posting {
	return c.postings[c.position]
}

type booleanChild struct {
	occur    Occur
	iterator *queryIterator
	bitmap   []uint64
}

// queryIterator produces internal document IDs in strictly increasing order.
// Every iterator is per-search mutable state; indexes and postings stay immutable.
type queryIterator struct {
	kind            queryKind
	documents       int
	terms           []string
	cursors         []postingCursor
	docs            []int
	position        int
	children        []booleanChild
	minimumShould   int
	simpleBoolean   bool
	booleanLead     int
	current         int
	score           float64
	done            bool
	scoreNeeded     bool
	phrasePostings  []posting
	phraseOffsets   []int
	phraseBase      int
	phrasePositions []int
	factor          float64
	tieBreak        float64
}

func newQueryIterator(documents int, kind queryKind) *queryIterator {
	return &queryIterator{kind: kind, documents: documents, current: -1, scoreNeeded: true}
}

func (q *queryIterator) setScoreNeeded(needed bool) {
	q.scoreNeeded = needed
	if !needed {
		for _, child := range q.children {
			child.iterator.setScoreNeeded(false)
		}
	}
}

func (q *queryIterator) setDisjunction(field *fieldData, terms []string) {
	q.kind = matchQuery
	q.terms = terms
	q.cursors = make([]postingCursor, len(terms))
	for position, term := range terms {
		q.cursors[position].postings = field.scoredPostings(term)
	}
}

func (i *Index[ID]) compile(query Query) (*queryIterator, error) {
	result := newQueryIterator(len(i.documents), query.kind)
	switch query.kind {
	case termQuery:
		field := i.fields[query.field]
		if field == nil {
			result.cursors = []postingCursor{{}}
			return result, nil
		}
		if field.kind != TextKind && field.kind != KeywordKind {
			return nil, fmt.Errorf("%w: Term requires text or keyword field %q", ErrInvalidQuery, query.field)
		}
		postings := field.scoredPostings(query.text)
		result.cursors = []postingCursor{{postings: postings}}
	case matchQuery:
		field := i.fields[query.field]
		if field == nil {
			return result, nil
		}
		if field.kind != TextKind && field.kind != KeywordKind {
			return nil, fmt.Errorf("%w: Match requires text or keyword field %q", ErrInvalidQuery, query.field)
		}
		if field.kind == KeywordKind {
			result.setDisjunction(field, []string{query.text})
		} else {
			result.setDisjunction(field, uniqueTerms(field.terms(query.text)))
		}
	case phraseQuery:
		var levels []PhrasePosition
		if field := i.fields[query.field]; field != nil {
			var err error
			levels, err = field.positionedPhrase(query.text)
			if err != nil {
				return nil, err
			}
		}
		return i.compilePhraseLevels(query.field, levels)
	case multiPhraseQuery:
		return i.compilePhraseLevels(query.field, query.phrase)
	case prefixQuery, wildcardQuery, regexpQuery, fuzzyQuery, termRangeQuery:
		return i.compileExpanded(query)
	case matchAllQuery:
		return result, nil
	case numberRangeQuery:
		field := i.fields[query.field]
		if field == nil {
			return result, nil
		}
		if field.kind != Float64Kind {
			return nil, fmt.Errorf("%w: NumberRange requires float64 field %q", ErrInvalidQuery, query.field)
		}
		lower := sort.Search(len(field.numbers), func(index int) bool {
			if query.includeLower {
				return field.numbers[index].value >= query.lower
			}
			return field.numbers[index].value > query.lower
		})
		upper := sort.Search(len(field.numbers), func(index int) bool {
			if query.includeUpper {
				return field.numbers[index].value > query.upper
			}
			return field.numbers[index].value >= query.upper
		})
		result.docs = make([]int, 0, upper-lower)
		for _, entry := range field.numbers[lower:upper] {
			result.docs = append(result.docs, entry.document)
		}
		slices.Sort(result.docs)
		result.docs = slices.Compact(result.docs)
	case disMaxQuery:
		result.tieBreak = query.tieBreak
		result.children = make([]booleanChild, len(query.queries))
		for position, childQuery := range query.queries {
			child, err := i.compile(childQuery)
			if err != nil {
				return nil, err
			}
			result.children[position] = booleanChild{occur: Should, iterator: child}
		}
	case constantScoreQuery, boostQuery:
		result.factor = query.factor
		child, err := i.compile(query.queries[0])
		if err != nil {
			return nil, err
		}
		if query.kind == constantScoreQuery {
			child.setScoreNeeded(false)
		}
		result.children = []booleanChild{{occur: Must, iterator: child}}
	case booleanQuery:
		required, shouldCount := false, 0
		result.children = make([]booleanChild, len(query.clauses))
		result.minimumShould = query.minimumShould
		for position, clause := range query.clauses {
			child, err := i.compile(clause.Query)
			if err != nil {
				return nil, err
			}
			if clause.Occur == Filter || clause.Occur == MustNot {
				child.setScoreNeeded(false)
			}
			compiledChild := booleanChild{occur: clause.Occur, iterator: child}
			if (clause.Occur == Filter || clause.Occur == MustNot) && child.kind == termQuery {
				compiledChild.bitmap = termBitmap(child.cursors[0].postings, len(i.documents))
			}
			result.children[position] = compiledChild
			if clause.Occur == Should {
				shouldCount++
			}
			if clause.Occur == Must || clause.Occur == Filter {
				required = true
			}
		}
		if !required && result.minimumShould == 0 {
			result.minimumShould = 1
		}
		if !required && shouldCount == 0 {
			result.minimumShould = 1
		}
		if result.minimumShould > shouldCount {
			result.done = true
		}
		if required && shouldCount == 0 && result.minimumShould == 0 {
			lead := -1
			simple := true
			for position, child := range result.children {
				if child.occur == Must {
					if lead >= 0 || child.iterator.kind != termQuery {
						simple = false
						break
					}
					lead = position
				} else if child.bitmap == nil {
					simple = false
					break
				}
			}
			result.simpleBoolean = simple && lead >= 0
			result.booleanLead = lead
		}
	default:
		return nil, ErrInvalidQuery
	}
	return result, nil
}

func termBitmap(postings []posting, documents int) []uint64 {
	bitmap := make([]uint64, (documents+63)/64)
	for _, posting := range postings {
		bitmap[posting.document/64] |= uint64(1) << uint(posting.document%64)
	}
	return bitmap
}

func bitmapHas(bitmap []uint64, document int) bool {
	return bitmap[document/64]&(uint64(1)<<uint(document%64)) != 0
}

func nextBitmapDocument(bitmap []uint64, document int) int {
	word := document / 64
	if word >= len(bitmap) {
		return -1
	}
	value := bitmap[word] & (^uint64(0) << uint(document%64))
	for {
		if value != 0 {
			return word*64 + bits.TrailingZeros64(value)
		}
		word++
		if word == len(bitmap) {
			return -1
		}
		value = bitmap[word]
	}
}

func (q *queryIterator) next() bool {
	if q.done {
		return false
	}
	target := q.current + 1
	if target >= q.documents {
		return q.finish()
	}
	switch q.kind {
	case termQuery:
		return q.advanceTerm(target)
	case matchQuery:
		return q.advanceMatch(target)
	case phraseQuery:
		return q.advancePhrase(target)
	case matchAllQuery:
		q.current, q.score = target, 1
		return true
	case numberRangeQuery:
		return q.advanceRange(target)
	case booleanQuery:
		return q.advanceBoolean(target)
	case disMaxQuery:
		return q.advanceDisMax(target)
	case constantScoreQuery, boostQuery:
		return q.advanceScoreWrapper(target)
	default:
		return q.finish()
	}
}

func (q *queryIterator) advance(target int) bool {
	if q.done {
		return false
	}
	if target <= q.current {
		return true
	}
	if target >= q.documents {
		return q.finish()
	}
	if target == q.current+1 {
		return q.next()
	}
	return q.advanceSlow(target)
}

func (q *queryIterator) advanceSlow(target int) bool {
	switch q.kind {
	case termQuery:
		return q.advanceTerm(target)
	case matchQuery:
		return q.advanceMatch(target)
	case phraseQuery:
		return q.advancePhrase(target)
	case matchAllQuery:
		q.current, q.score = target, 1
		return true
	case numberRangeQuery:
		return q.advanceRange(target)
	case booleanQuery:
		return q.advanceBoolean(target)
	case disMaxQuery:
		return q.advanceDisMax(target)
	case constantScoreQuery, boostQuery:
		return q.advanceScoreWrapper(target)
	default:
		return q.finish()
	}
}

func (q *queryIterator) finish() bool {
	q.done = true
	q.current = q.documents
	q.score = 0
	return false
}

func (q *queryIterator) advanceTerm(target int) bool {
	cursor := &q.cursors[0]
	if !cursor.advanceFrom(target, q.current) {
		return q.finish()
	}
	posting := cursor.current()
	q.current = posting.document
	q.score = 0
	if q.scoreNeeded {
		q.score = posting.score
	}
	return true
}

func (q *queryIterator) advanceMatch(target int) bool {
	nearest := q.documents
	score := 0.0
	for position := range q.cursors {
		cursor := &q.cursors[position]
		if !cursor.advanceFrom(target, q.current) {
			continue
		}
		posting := cursor.current()
		if posting.document < nearest {
			nearest = posting.document
			score = 0
			if q.scoreNeeded {
				score = posting.score
			}
		} else if posting.document == nearest && q.scoreNeeded {
			score += posting.score
		}
	}
	if nearest == q.documents {
		return q.finish()
	}
	q.current, q.score = nearest, score
	return true
}

func (q *queryIterator) advancePhrase(target int) bool {
	if len(q.terms) == 0 {
		return q.finish()
	}
	if len(q.cursors) == 2 {
		return q.advanceTwoTermPhrase(target)
	}
	for {
		base := &q.cursors[q.phraseBase]
		if !base.advance(target) {
			return q.finish()
		}
		document := base.current().document
		aligned := true
		for position := range q.cursors {
			if position == q.phraseBase {
				continue
			}
			cursor := &q.cursors[position]
			if !cursor.advance(document) {
				return q.finish()
			}
			if cursor.current().document > document {
				target = cursor.current().document
				aligned = false
				break
			}
		}
		if !aligned {
			continue
		}
		if q.phraseDocument() {
			q.current = document
			q.score = 0
			if q.scoreNeeded {
				for position := range q.terms {
					q.score += q.phrasePostings[position].score
				}
			}
			return true
		}
		target = document + 1
	}
}

func (q *queryIterator) advanceTwoTermPhrase(target int) bool {
	otherIndex := 1 - q.phraseBase
	for {
		base := &q.cursors[q.phraseBase]
		if !base.advance(target) {
			return q.finish()
		}
		document := base.current().document
		other := &q.cursors[otherIndex]
		if !other.advance(document) {
			return q.finish()
		}
		if other.current().document > document {
			target = other.current().document
			continue
		}
		basePosting := base.current()
		otherPosting := other.current()
		if twoTermPhraseMatch(basePosting, otherPosting, q.phrasePositions[otherIndex]-q.phrasePositions[q.phraseBase]) {
			q.current = document
			q.score = 0
			if q.scoreNeeded {
				q.score = basePosting.score + otherPosting.score
			}
			return true
		}
		target = document + 1
	}
}

func twoTermPhraseMatch(base, other posting, offset int) bool {
	position := 0
	for _, basePosition := range base.positions {
		target := basePosition + offset
		for position < len(other.positions) && other.positions[position] < target {
			position++
		}
		if position == len(other.positions) {
			return false
		}
		if other.positions[position] == target {
			return true
		}
	}
	return false
}

func (q *queryIterator) phraseDocument() bool {
	for position := range q.cursors {
		q.phrasePostings[position] = q.cursors[position].current()
	}
	clear(q.phraseOffsets)
	for _, position := range q.phrasePostings[q.phraseBase].positions {
		matched := true
		for offset := range q.phrasePostings {
			if offset == q.phraseBase {
				continue
			}
			positions := q.phrasePostings[offset].positions
			positionIndex := q.phraseOffsets[offset]
			target := position + q.phrasePositions[offset] - q.phrasePositions[q.phraseBase]
			for positionIndex < len(positions) && positions[positionIndex] < target {
				positionIndex++
			}
			q.phraseOffsets[offset] = positionIndex
			if positionIndex == len(positions) || positions[positionIndex] != target {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func (q *queryIterator) advanceRange(target int) bool {
	if q.position >= len(q.docs) {
		return q.finish()
	}
	if q.docs[q.position] < target {
		if q.position+1 < len(q.docs) && q.docs[q.position+1] >= target {
			q.position++
		} else {
			start := q.position + 1
			offset := sort.SearchInts(q.docs[start:], target)
			q.position = start + offset
		}
	}
	if q.position >= len(q.docs) {
		return q.finish()
	}
	q.current, q.score = q.docs[q.position], 1
	return true
}

func (q *queryIterator) advanceDisMax(target int) bool {
	nearest := q.documents
	maximum, total := 0.0, 0.0
	for _, child := range q.children {
		if !child.iterator.advance(target) {
			continue
		}
		document := child.iterator.current
		if document < nearest {
			nearest = document
			maximum, total = child.iterator.score, child.iterator.score
		} else if document == nearest {
			total += child.iterator.score
			maximum = max(maximum, child.iterator.score)
		}
	}
	if nearest == q.documents {
		return q.finish()
	}
	q.current = nearest
	q.score = maximum + q.tieBreak*(total-maximum)
	return true
}

func (q *queryIterator) advanceScoreWrapper(target int) bool {
	child := q.children[0].iterator
	if !child.advance(target) {
		return q.finish()
	}
	q.current = child.current
	q.score = q.factor
	if q.kind == boostQuery {
		q.score *= child.score
	}
	return true
}

func (q *queryIterator) advanceSimpleBoolean(target int) bool {
	lead := q.children[q.booleanLead].iterator
	for lead.advance(target) {
		document := lead.current
		matched := true
		for position, child := range q.children {
			if position == q.booleanLead {
				continue
			}
			present := bitmapHas(child.bitmap, document)
			if child.occur == Filter && !present || child.occur == MustNot && present {
				matched = false
				break
			}
		}
		if matched {
			q.current, q.score = document, lead.score
			return true
		}
		target = document + 1
	}
	return q.finish()
}

func (q *queryIterator) advanceBoolean(target int) bool {
	if q.simpleBoolean {
		return q.advanceSimpleBoolean(target)
	}
	candidate := target
	for candidate < q.documents {
		advanced := false
		for _, child := range q.children {
			if child.occur != Must && child.occur != Filter {
				continue
			}
			if child.bitmap != nil {
				next := nextBitmapDocument(child.bitmap, candidate)
				if next < 0 {
					return q.finish()
				}
				if next > candidate {
					candidate = next
					advanced = true
					break
				}
				continue
			}
			if !child.iterator.advance(candidate) {
				return q.finish()
			}
			if child.iterator.current > candidate {
				candidate = child.iterator.current
				advanced = true
				break
			}
		}
		if advanced {
			continue
		}
		matchedShould := 0
		score := 0.0
		excluded := false
		for _, child := range q.children {
			if child.occur == Must || child.occur == Filter {
				if child.occur == Must && q.scoreNeeded {
					score += child.iterator.score
				}
				continue
			}
			if child.occur == MustNot && child.bitmap != nil {
				if bitmapHas(child.bitmap, candidate) {
					excluded = true
				}
				continue
			}
			if !child.iterator.advance(candidate) || child.iterator.current != candidate {
				continue
			}
			switch child.occur {
			case Should:
				matchedShould++
				if q.scoreNeeded {
					score += child.iterator.score
				}
			case MustNot:
				excluded = true
			}
		}
		if excluded || matchedShould < q.minimumShould {
			candidate++
			continue
		}
		q.current, q.score = candidate, score
		return true
	}
	return q.finish()
}

func inverseDocumentFrequency(documents, documentFrequency int) float64 {
	return math.Log1p((float64(documents-documentFrequency) + 0.5) / (float64(documentFrequency) + 0.5))
}

const precomputedTopK = 10

type postingScoreCache struct {
	mu      sync.Mutex
	k1      float64
	b       float64
	entries map[string]cachedPostingScores
}

type cachedPostingScores struct {
	postings []posting
	ranked   []int
}

func (f *fieldData) scoredPostings(term string) []posting {
	if f.scoreCache == nil {
		return f.postings[term]
	}
	return f.cachedScores(term).postings
}

func (f *fieldData) rankedPostings(term string) ([]posting, []int, bool) {
	if f.scoreCache == nil {
		ranked, exists := f.topPostings[term]
		return f.postings[term], ranked, exists
	}
	entry := f.cachedScores(term)
	return entry.postings, entry.ranked, len(entry.postings) != 0
}

func (f *fieldData) cachedScores(term string) cachedPostingScores {
	cache := f.scoreCache
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if entry, exists := cache.entries[term]; exists {
		return entry
	}
	postings := slices.Clone(f.postings[term])
	ranked := f.scorePostings(postings, cache.k1, cache.b)
	entry := cachedPostingScores{postings: postings, ranked: ranked}
	cache.entries[term] = entry
	return entry
}

func (f *fieldData) precomputeScores(k1, b float64) {
	f.scoreCache = nil
	if f.postings != nil {
		f.topPostings = make(map[string][]int, len(f.postings))
	}
	for term, postings := range f.postings {
		f.topPostings[term] = f.scorePostings(postings, k1, b)
	}
}

func (f *fieldData) scorePostings(postings []posting, k1, b float64) []int {
	idf := inverseDocumentFrequency(f.docCount, len(postings))
	for position := range postings {
		entry := &postings[position]
		normalization := 1 - b
		if f.averageLen != 0 {
			normalization += b * float64(f.lengths[entry.document]) / f.averageLen
		}
		entry.score = f.boost * idf * float64(entry.frequency) * (k1 + 1) / (float64(entry.frequency) + k1*normalization)
	}
	return topPostingIndexes(postings, precomputedTopK)
}

func betterPosting(a, b posting) bool {
	return a.score > b.score || a.score == b.score && a.document < b.document
}

func topPostingIndexes(postings []posting, limit int) []int {
	ranked := make([]int, 0, min(limit, len(postings)))
	for index, entry := range postings {
		if len(ranked) == limit && !betterPosting(entry, postings[ranked[len(ranked)-1]]) {
			continue
		}
		if len(ranked) < limit {
			ranked = append(ranked, index)
		}
		position := len(ranked) - 1
		for position > 0 && betterPosting(entry, postings[ranked[position-1]]) {
			if position < limit {
				ranked[position] = ranked[position-1]
			}
			position--
		}
		ranked[position] = index
	}
	return ranked
}

func nonemptyTerms(terms []string) []string {
	result := make([]string, 0, len(terms))
	for _, term := range terms {
		if term != "" {
			result = append(result, term)
		}
	}
	return result
}

func uniqueTerms(terms []string) []string {
	seen := make(map[string]struct{}, len(terms))
	result := make([]string, 0, len(terms))
	for _, term := range terms {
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

func (i *Index[ID]) explain(document int, query Query) (Explanation[ID], error) {
	iterator, err := i.compile(query)
	if err != nil {
		return Explanation[ID]{}, err
	}
	matched := iterator.advance(document) && iterator.current == document
	result := Explanation[ID]{ID: i.documents[document].id, Matched: matched}
	if matched {
		result.Score = iterator.score
	}
	switch query.kind {
	case termQuery, matchQuery, phraseQuery, multiPhraseQuery, prefixQuery, wildcardQuery, regexpQuery, fuzzyQuery, termRangeQuery:
		field := i.fields[query.field]
		if field == nil {
			return result, nil
		}
		terms := []string{query.text}
		if expandedQuery(query.kind) {
			terms = iterator.terms
		} else if query.kind == matchQuery {
			if field.kind == KeywordKind {
				terms = []string{query.text}
			} else {
				terms = uniqueTerms(field.terms(query.text))
			}
		} else if query.kind == multiPhraseQuery {
			terms = nil
			for _, level := range query.phrase {
				terms = append(terms, level.Terms...)
			}
		} else if query.kind == phraseQuery {
			terms = nonemptyTerms(field.terms(query.text))
		}
		for _, term := range terms {
			entry := TermExplanation{Field: query.field, Term: term, Boost: field.boost}
			postings := field.scoredPostings(term)
			entry.DocumentFrequency = len(postings)
			posting := findPosting(postings, document)
			entry.TermFrequency = posting.frequency
			if posting.frequency != 0 {
				entry.InverseDocumentFrequency = inverseDocumentFrequency(field.docCount, len(postings))
				entry.Score = posting.score
			}
			result.Terms = append(result.Terms, entry)
		}
	case booleanQuery:
		for _, clause := range query.clauses {
			child, err := i.explain(document, clause.Query)
			if err != nil {
				return Explanation[ID]{}, err
			}
			child.Occur = clause.Occur
			result.Children = append(result.Children, child)
		}
	case disMaxQuery, constantScoreQuery, boostQuery:
		for _, childQuery := range query.queries {
			child, err := i.explain(document, childQuery)
			if err != nil {
				return Explanation[ID]{}, err
			}
			child.Occur = Must
			if query.kind == disMaxQuery {
				child.Occur = Should
			}
			result.Children = append(result.Children, child)
		}
	}
	return result, nil
}

func findPosting(postings []posting, document int) posting {
	position := sort.Search(len(postings), func(index int) bool { return postings[index].document >= document })
	if position == len(postings) || postings[position].document != document {
		return posting{}
	}
	return postings[position]
}

type scoredHit[ID comparable] struct {
	hit      Hit[ID]
	document int
}

// hitQueue is a binary heap whose root is the worst retained hit.
type hitQueue[ID comparable] []scoredHit[ID]

func worseHit[ID comparable](a, b scoredHit[ID]) bool {
	if a.hit.Score != b.hit.Score {
		return a.hit.Score < b.hit.Score
	}
	return a.document > b.document
}

func (q *hitQueue[ID]) add(candidate scoredHit[ID], limit int) {
	if len(*q) < limit {
		*q = append(*q, candidate)
		position := len(*q) - 1
		for position > 0 {
			parent := (position - 1) / 2
			if !worseHit((*q)[position], (*q)[parent]) {
				break
			}
			(*q)[position], (*q)[parent] = (*q)[parent], (*q)[position]
			position = parent
		}
		return
	}
	if !worseHit((*q)[0], candidate) {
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
		if right < len(*q) && worseHit((*q)[right], (*q)[left]) {
			worst = right
		}
		if !worseHit((*q)[worst], (*q)[position]) {
			return
		}
		(*q)[position], (*q)[worst] = (*q)[worst], (*q)[position]
		position = worst
	}
}

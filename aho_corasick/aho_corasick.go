/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package aho_corasick implements Aho-Corasick multi-pattern search over
// arbitrary bytes. Compile builds a trie and failure links once; the resulting
// immutable Matcher scans each input byte once, independent of pattern count.
//
// FindAll and FindAllString report every occurrence, including overlapping,
// nested, and duplicate-pattern matches. Offsets are half-open byte offsets,
// not rune positions. Matches are ordered by increasing End; matches with the
// same End have longer patterns first, then increasing pattern index. Empty
// patterns are rejected because they would match at every position. An empty
// pattern set is valid and matches nothing.
//
// Construction takes O(total pattern bytes) expected time. Matching takes
// O(text bytes + reported matches) time. Sparse transitions keep memory
// proportional to the automaton rather than multiplying every state by 256.
// Matchers are safe for concurrent searches and need no _ts twin.
package aho_corasick

import (
	"fmt"
	"iter"
	"slices"
)

// Match identifies one occurrence of the pattern supplied at Pattern to Compile.
// Start and End are half-open byte offsets. Stream.Write offsets are absolute
// across all chunks since construction or Reset.
type Match struct {
	Pattern    int
	Start, End int
}

type node struct {
	next       map[byte]int
	failure    int
	outputs    []int
	outputLink int
}

// Matcher is an immutable compiled automaton. The zero value and nil *Matcher
// match nothing. Use Pattern or Patterns to map Match.Pattern back to text.
type Matcher struct {
	nodes    []node
	patterns []string
}

// Compile constructs a matcher. Duplicate patterns are retained as distinct
// pattern indexes. It returns an error identifying any empty pattern.
func Compile(patterns []string) (*Matcher, error) {
	matcher := &Matcher{
		nodes:    []node{{next: make(map[byte]int), outputLink: -1}},
		patterns: slices.Clone(patterns),
	}
	for patternIndex, pattern := range patterns {
		if pattern == "" {
			return nil, fmt.Errorf("aho_corasick: pattern %d is empty", patternIndex)
		}
		state := 0
		for offset := 0; offset < len(pattern); offset++ {
			b := pattern[offset]
			next, exists := matcher.nodes[state].next[b]
			if !exists {
				next = len(matcher.nodes)
				matcher.nodes[state].next[b] = next
				matcher.nodes = append(matcher.nodes, node{next: make(map[byte]int), outputLink: -1})
			}
			state = next
		}
		matcher.nodes[state].outputs = append(matcher.nodes[state].outputs, patternIndex)
	}

	queue := make([]int, 0, len(matcher.nodes))
	for _, child := range matcher.nodes[0].next {
		queue = append(queue, child)
	}
	for head := 0; head < len(queue); head++ {
		state := queue[head]
		for b, child := range matcher.nodes[state].next {
			queue = append(queue, child)
			failure := matcher.nodes[state].failure
			for failure != 0 {
				if next, exists := matcher.nodes[failure].next[b]; exists {
					failure = next
					break
				}
				failure = matcher.nodes[failure].failure
			}
			if failure == 0 {
				if next, exists := matcher.nodes[0].next[b]; exists && next != child {
					failure = next
				}
			}
			matcher.nodes[child].failure = failure
			if len(matcher.nodes[failure].outputs) != 0 {
				matcher.nodes[child].outputLink = failure
			} else {
				matcher.nodes[child].outputLink = matcher.nodes[failure].outputLink
			}
		}
	}
	return matcher, nil
}

// Len returns the number of compiled patterns, including duplicates.
func (m *Matcher) Len() int {
	if m == nil {
		return 0
	}
	return len(m.patterns)
}

// Pattern returns a compiled pattern by index.
func (m *Matcher) Pattern(index int) (string, bool) {
	if m == nil || index < 0 || index >= len(m.patterns) {
		return "", false
	}
	return m.patterns[index], true
}

// Patterns returns a caller-owned copy of the compiled pattern slice.
func (m *Matcher) Patterns() []string {
	if m == nil {
		return nil
	}
	return slices.Clone(m.patterns)
}

// FindAll lazily scans text. Stopping the range loop stops the scan. The
// returned sequence does not retain mutable search state between iterations.
func (m *Matcher) FindAll(text []byte) iter.Seq[Match] {
	return func(yield func(Match) bool) {
		if m == nil || len(m.nodes) == 0 {
			return
		}
		state := 0
		for offset, b := range text {
			state = m.advance(state, b)
			if !m.emit(state, offset+1, yield) {
				return
			}
		}
	}
}

// FindAllString is FindAll for string input. It performs no UTF-8 decoding or
// text copy; offsets are byte offsets in text.
func (m *Matcher) FindAllString(text string) iter.Seq[Match] {
	return func(yield func(Match) bool) {
		if m == nil || len(m.nodes) == 0 {
			return
		}
		state := 0
		for offset := 0; offset < len(text); offset++ {
			state = m.advance(state, text[offset])
			if !m.emit(state, offset+1, yield) {
				return
			}
		}
	}
}

// Find returns the first match in FindAllString order.
func (m *Matcher) Find(text string) (Match, bool) {
	for match := range m.FindAllString(text) {
		return match, true
	}
	return Match{}, false
}

// Contains reports whether any compiled pattern occurs in text.
func (m *Matcher) Contains(text string) bool {
	_, found := m.Find(text)
	return found
}

func (m *Matcher) advance(state int, b byte) int {
	for state != 0 {
		if next, exists := m.nodes[state].next[b]; exists {
			return next
		}
		state = m.nodes[state].failure
	}
	if next, exists := m.nodes[0].next[b]; exists {
		return next
	}
	return 0
}

func (m *Matcher) emit(state, end int, yield func(Match) bool) bool {
	for current := state; current >= 0; {
		outputs := m.nodes[current].outputs
		for _, pattern := range outputs {
			if !yield(Match{Pattern: pattern, Start: end - len(m.patterns[pattern]), End: end}) {
				return false
			}
		}
		if current == 0 {
			break
		}
		current = m.nodes[current].outputLink
	}
	return true
}

// Stream carries automaton state and absolute position across input chunks.
// Its zero value is a matcher that finds nothing. A Stream is stateful and not
// safe for concurrent use.
type Stream struct {
	matcher *Matcher
	state   int
	offset  int
}

// NewStream returns a stateful chunk scanner. Matches may span chunk boundaries.
func (m *Matcher) NewStream() *Stream {
	return &Stream{matcher: m}
}

// Write scans all of chunk and returns newly found matches as a caller-owned
// slice. Start and End are absolute offsets since the last Reset. A nil stream
// returns nil. Writing an empty chunk is valid.
func (s *Stream) Write(chunk []byte) []Match {
	if s == nil {
		return nil
	}
	var matches []Match
	if s.matcher == nil || len(s.matcher.nodes) == 0 {
		s.offset += len(chunk)
		return nil
	}
	for _, b := range chunk {
		s.offset++
		s.state = s.matcher.advance(s.state, b)
		s.matcher.emit(s.state, s.offset, func(match Match) bool {
			matches = append(matches, match)
			return true
		})
	}
	return matches
}

// Reset discards the current partial match and restarts offsets at zero.
func (s *Stream) Reset() {
	if s != nil {
		s.state = 0
		s.offset = 0
	}
}

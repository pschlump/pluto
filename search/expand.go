/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

func (i *Index[ID]) compileExpanded(query Query) (*queryIterator, error) {
	result := newQueryIterator(len(i.documents), matchQuery)
	field := i.fields[query.field]
	if field == nil {
		return result, nil
	}
	if field.kind != TextKind && field.kind != KeywordKind {
		return nil, fmt.Errorf("%w: expanded term query requires text or keyword field %q", ErrInvalidQuery, query.field)
	}
	var terms []string
	switch query.kind {
	case prefixQuery:
		start := sort.SearchStrings(field.dictionary, query.text)
		for _, term := range field.dictionary[start:] {
			if !strings.HasPrefix(term, query.text) {
				break
			}
			terms = append(terms, term)
		}
	case wildcardQuery:
		matcher := compileWildcard(query.text)
		start := sort.SearchStrings(field.dictionary, matcher.prefix)
		for _, term := range field.dictionary[start:] {
			if !strings.HasPrefix(term, matcher.prefix) {
				break
			}
			if matcher.match(term) {
				terms = append(terms, term)
			}
		}
	case regexpQuery:
		pattern, err := regexp.Compile("^(?:" + query.text + ")$")
		if err != nil {
			return nil, fmt.Errorf("%w: invalid regexp: %v", ErrInvalidQuery, err)
		}
		for _, term := range field.dictionary {
			if pattern.MatchString(term) {
				terms = append(terms, term)
			}
		}
	case fuzzyQuery:
		matcher := newFuzzyMatcher(query.text)
		queryLength := len(matcher.query)
		if query.maxEdits == 1 && len(query.text) <= 1024 && matcher.ascii && field.dictionaryAllASCII && (2*len(query.text)+1)*(len(field.dictionaryAlphabet)+1) < len(field.dictionary) {
			terms = expandOneEditASCII(field, query.text)
			break
		}
		for index, term := range field.dictionary {
			length := field.dictionaryRunes[index]
			if length-queryLength > query.maxEdits || queryLength-length > query.maxEdits {
				continue
			}
			if matcher.withinKnown(term, length, query.maxEdits, field.dictionaryASCII[index]) {
				terms = append(terms, term)
			}
		}
	case termRangeQuery:
		lower := sort.Search(len(field.dictionary), func(index int) bool {
			if query.includeLower {
				return field.dictionary[index] >= query.text
			}
			return field.dictionary[index] > query.text
		})
		upper := sort.Search(len(field.dictionary), func(index int) bool {
			if query.includeUpper {
				return field.dictionary[index] > query.upperText
			}
			return field.dictionary[index] >= query.upperText
		})
		terms = field.dictionary[lower:upper]
	default:
		return nil, ErrInvalidQuery
	}
	if len(terms) > i.maxExpansions {
		return nil, fmt.Errorf("%w: %d expansions exceed limit %d", ErrInvalidQuery, len(terms), i.maxExpansions)
	}
	result.setDisjunction(field, terms)
	return result, nil
}

type wildcardTokenKind uint8

const (
	wildcardLiteral wildcardTokenKind = iota
	wildcardAny
	wildcardStar
)

type wildcardToken struct {
	kind    wildcardTokenKind
	literal rune
}

type wildcardMatcher struct {
	tokens   []wildcardToken
	prefix   string
	compiled *regexp.Regexp
	ascii    bool
}

func compileWildcard(pattern string) wildcardMatcher {
	matcher := wildcardMatcher{ascii: true}
	var prefix strings.Builder
	literalPrefix := true
	escaped := false
	stars := 0
	for _, r := range pattern {
		if escaped {
			matcher.tokens = append(matcher.tokens, wildcardToken{kind: wildcardLiteral, literal: r})
			if literalPrefix {
				prefix.WriteRune(r)
			}
			matcher.ascii = matcher.ascii && r < utf8.RuneSelf
			escaped = false
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case '*':
			matcher.tokens = append(matcher.tokens, wildcardToken{kind: wildcardStar})
			stars++
			literalPrefix = false
		case '?':
			matcher.tokens = append(matcher.tokens, wildcardToken{kind: wildcardAny})
			literalPrefix = false
		default:
			matcher.tokens = append(matcher.tokens, wildcardToken{kind: wildcardLiteral, literal: r})
			if literalPrefix {
				prefix.WriteRune(r)
			}
			matcher.ascii = matcher.ascii && r < utf8.RuneSelf
		}
	}
	if escaped {
		matcher.tokens = append(matcher.tokens, wildcardToken{kind: wildcardLiteral, literal: '\\'})
		if literalPrefix {
			prefix.WriteByte('\\')
		}
	}
	matcher.prefix = prefix.String()
	if stars > 0 && (stars != 1 || matcher.tokens[len(matcher.tokens)-1].kind != wildcardStar) {
		matcher.compiled, _ = wildcardRegexp(pattern)
	}
	return matcher
}

func (m wildcardMatcher) match(input string) bool {
	if m.compiled != nil {
		return m.compiled.MatchString(input)
	}
	if m.ascii && asciiString(input) {
		return m.matchBytes(input)
	}
	return m.matchRunes([]rune(input))
}

func asciiString(input string) bool {
	for index := range len(input) {
		if input[index] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func (m wildcardMatcher) matchBytes(input string) bool {
	pattern, position, star, starInput := 0, 0, -1, 0
	for position < len(input) {
		if pattern < len(m.tokens) && (m.tokens[pattern].kind == wildcardAny || m.tokens[pattern].kind == wildcardLiteral && m.tokens[pattern].literal == rune(input[position])) {
			pattern++
			position++
		} else if pattern < len(m.tokens) && m.tokens[pattern].kind == wildcardStar {
			star, starInput = pattern, position
			pattern++
		} else if star >= 0 {
			pattern = star + 1
			starInput++
			position = starInput
		} else {
			return false
		}
	}
	for pattern < len(m.tokens) && m.tokens[pattern].kind == wildcardStar {
		pattern++
	}
	return pattern == len(m.tokens)
}

func (m wildcardMatcher) matchRunes(input []rune) bool {
	pattern, position, star, starInput := 0, 0, -1, 0
	for position < len(input) {
		if pattern < len(m.tokens) && (m.tokens[pattern].kind == wildcardAny || m.tokens[pattern].kind == wildcardLiteral && m.tokens[pattern].literal == input[position]) {
			pattern++
			position++
		} else if pattern < len(m.tokens) && m.tokens[pattern].kind == wildcardStar {
			star, starInput = pattern, position
			pattern++
		} else if star >= 0 {
			pattern = star + 1
			starInput++
			position = starInput
		} else {
			return false
		}
	}
	for pattern < len(m.tokens) && m.tokens[pattern].kind == wildcardStar {
		pattern++
	}
	return pattern == len(m.tokens)
}

type fuzzyMatcher struct {
	text              string
	query             []rune
	matches           map[rune]uint64
	asciiMatches      [utf8.RuneSelf]uint64
	high              uint64
	bit               bool
	ascii             bool
	previous, current []int
}

func newFuzzyMatcher(query string) fuzzyMatcher {
	matcher := fuzzyMatcher{text: query, query: []rune(query), ascii: asciiString(query)}
	if len(matcher.query) > 0 && len(matcher.query) <= 64 {
		matcher.bit = true
		for position, r := range matcher.query {
			mask := uint64(1) << uint(position)
			if r < utf8.RuneSelf {
				matcher.asciiMatches[r] |= mask
			} else {
				if matcher.matches == nil {
					matcher.matches = make(map[rune]uint64)
				}
				matcher.matches[r] |= mask
			}
		}
		matcher.high = uint64(1) << uint(len(matcher.query)-1)
	} else {
		matcher.previous = make([]int, len(matcher.query)+1)
		matcher.current = make([]int, len(matcher.query)+1)
	}
	return matcher
}

func (m *fuzzyMatcher) within(term string, termLength, limit int) bool {
	return m.withinKnown(term, termLength, limit, asciiString(term))
}

func (m *fuzzyMatcher) withinKnown(term string, termLength, limit int, termASCII bool) bool {
	if limit == 0 && utf8.ValidString(m.text) && utf8.ValidString(term) {
		return m.text == term
	}
	if limit == 1 && m.ascii && termASCII {
		return oneEditASCII(m.text, term)
	}
	if limit == 1 && utf8.ValidString(m.text) && utf8.ValidString(term) {
		return oneEditWithin(m.text, len(m.query), term, termLength)
	}
	if !m.bit {
		return fuzzyWithin(m.query, term, limit, m.previous, m.current)
	}
	positives := ^uint64(0)
	negatives := uint64(0)
	score := len(m.query)
	for _, r := range term {
		var equal uint64
		if r < utf8.RuneSelf {
			equal = m.asciiMatches[r]
		} else {
			equal = m.matches[r]
		}
		xv := equal | negatives
		xh := (((equal & positives) + positives) ^ positives) | equal
		ph := negatives | ^(xh | positives)
		mh := positives & xh
		if ph&m.high != 0 {
			score++
		}
		if mh&m.high != 0 {
			score--
		}
		ph = ph<<1 | 1
		mh <<= 1
		positives = mh | ^(xv | ph)
		negatives = ph & xv
	}
	return score <= limit
}

func expandOneEditASCII(field *fieldData, query string) []string {
	var terms []string
	seen := make(map[string]struct{})
	add := func(candidate []byte) {
		key := string(candidate)
		if _, exists := field.postings[key]; !exists {
			return
		}
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		terms = append(terms, key)
	}
	add([]byte(query))
	buffer := make([]byte, 0, len(query)+1)
	for position := range len(query) {
		buffer = append(buffer[:0], query[:position]...)
		buffer = append(buffer, query[position+1:]...)
		add(buffer)
	}
	for position := range len(query) {
		for _, replacement := range field.dictionaryAlphabet {
			if replacement == query[position] {
				continue
			}
			buffer = append(buffer[:0], query...)
			buffer[position] = replacement
			add(buffer)
		}
	}
	for position := 0; position <= len(query); position++ {
		for _, inserted := range field.dictionaryAlphabet {
			buffer = append(buffer[:0], query[:position]...)
			buffer = append(buffer, inserted)
			buffer = append(buffer, query[position:]...)
			add(buffer)
		}
	}
	slices.Sort(terms)
	return terms
}

func oneEditASCII(query, term string) bool {
	if query == term {
		return true
	}
	if len(query) == len(term) {
		for position := range len(query) {
			if query[position] != term[position] {
				return query[position+1:] == term[position+1:]
			}
		}
		return false
	}
	if len(query)-len(term) != 1 && len(term)-len(query) != 1 {
		return false
	}
	longer, shorter := query, term
	if len(term) > len(query) {
		longer, shorter = term, query
	}
	for position := range len(shorter) {
		if longer[position] != shorter[position] {
			return longer[position+1:] == shorter[position:]
		}
	}
	return true
}

func oneEditWithin(query string, queryLength int, term string, termLength int) bool {
	if query == term {
		return true
	}
	if queryLength == termLength {
		for len(query) != 0 && len(term) != 0 {
			left, leftSize := utf8.DecodeRuneInString(query)
			right, rightSize := utf8.DecodeRuneInString(term)
			if left != right {
				return query[leftSize:] == term[rightSize:]
			}
			query = query[leftSize:]
			term = term[rightSize:]
		}
		return query == term
	}
	if queryLength-termLength != 1 && termLength-queryLength != 1 {
		return false
	}
	longer, shorter := query, term
	if termLength > queryLength {
		longer, shorter = term, query
	}
	for len(shorter) != 0 {
		left, leftSize := utf8.DecodeRuneInString(longer)
		right, rightSize := utf8.DecodeRuneInString(shorter)
		if left != right {
			return longer[leftSize:] == shorter
		}
		longer = longer[leftSize:]
		shorter = shorter[rightSize:]
	}
	_, size := utf8.DecodeRuneInString(longer)
	return longer[size:] == shorter
}

func fuzzyWithin(query []rune, term string, limit int, previous, current []int) bool {
	for column := range previous {
		previous[column] = column
	}
	row := 0
	for _, right := range term {
		current[0] = row + 1
		best := current[0]
		for column, left := range query {
			cost := 0
			if left != right {
				cost = 1
			}
			current[column+1] = min(previous[column]+cost, previous[column+1]+1, current[column]+1)
			best = min(best, current[column+1])
		}
		if best > limit {
			return false
		}
		row++
		previous, current = current, previous
	}
	return previous[len(query)] <= limit
}

func wildcardRegexp(pattern string) (*regexp.Regexp, error) {
	var expression strings.Builder
	expression.WriteByte('^')
	escaped := false
	for _, r := range pattern {
		if escaped {
			expression.WriteString(regexp.QuoteMeta(string(r)))
			escaped = false
			continue
		}
		switch r {
		case '\\':
			escaped = true
		case '*':
			expression.WriteString(".*")
		case '?':
			expression.WriteByte('.')
		default:
			expression.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	if escaped {
		expression.WriteString(`\\`)
	}
	expression.WriteByte('$')
	compiled, err := regexp.Compile(expression.String())
	if err != nil {
		return nil, fmt.Errorf("%w: invalid wildcard: %v", ErrInvalidQuery, err)
	}
	return compiled, nil
}

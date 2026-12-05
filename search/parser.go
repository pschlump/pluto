/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxParserDepth   = 64
	maxParserClauses = 1024
)

type tokenKind uint8

const (
	tokenEOF tokenKind = iota
	tokenWord
	tokenPhrase
	tokenLeftParen
	tokenRightParen
	tokenPlus
	tokenMinus
	tokenColon
	tokenTilde
	tokenCaret
	tokenLeftBracket
	tokenRightBracket
	tokenLeftBrace
	tokenRightBrace
)

type parserToken struct {
	kind        tokenKind
	text        string
	offset      int
	hasWildcard bool
}

type queryLexer struct {
	input string
	at    int
}

func (l *queryLexer) next() (parserToken, error) {
	for l.at < len(l.input) {
		r, size := utf8.DecodeRuneInString(l.input[l.at:])
		if !unicode.IsSpace(r) {
			break
		}
		l.at += size
	}
	if l.at == len(l.input) {
		return parserToken{kind: tokenEOF, offset: l.at}, nil
	}
	start := l.at
	single := map[byte]tokenKind{
		'(': tokenLeftParen, ')': tokenRightParen, '+': tokenPlus, '-': tokenMinus,
		':': tokenColon, '~': tokenTilde, '^': tokenCaret, '[': tokenLeftBracket,
		']': tokenRightBracket, '{': tokenLeftBrace, '}': tokenRightBrace,
	}
	if kind, exists := single[l.input[l.at]]; exists {
		l.at++
		return parserToken{kind: kind, text: l.input[start:l.at], offset: start}, nil
	}
	if l.input[l.at] == '"' {
		l.at++
		var value strings.Builder
		for l.at < len(l.input) {
			r, size := utf8.DecodeRuneInString(l.input[l.at:])
			l.at += size
			if r == '"' {
				return parserToken{kind: tokenPhrase, text: value.String(), offset: start}, nil
			}
			if r == '\\' {
				if l.at == len(l.input) {
					return parserToken{}, fmt.Errorf("%w: trailing escape at byte %d", ErrInvalidQuery, start)
				}
				r, size = utf8.DecodeRuneInString(l.input[l.at:])
				l.at += size
			}
			value.WriteRune(r)
		}
		return parserToken{}, fmt.Errorf("%w: unterminated phrase at byte %d", ErrInvalidQuery, start)
	}
	var value strings.Builder
	hasWildcard := false
	for l.at < len(l.input) {
		r, size := utf8.DecodeRuneInString(l.input[l.at:])
		if unicode.IsSpace(r) || strings.ContainsRune("()\":+-[]{}~^", r) {
			break
		}
		l.at += size
		if r == '\\' {
			if l.at == len(l.input) {
				return parserToken{}, fmt.Errorf("%w: trailing escape at byte %d", ErrInvalidQuery, start)
			}
			r, size = utf8.DecodeRuneInString(l.input[l.at:])
			l.at += size
			value.WriteRune(r)
			continue
		}
		if r == '*' || r == '?' {
			hasWildcard = true
		}
		value.WriteRune(r)
	}
	if value.Len() == 0 {
		return parserToken{}, fmt.Errorf("%w: unexpected character at byte %d", ErrInvalidQuery, start)
	}
	return parserToken{kind: tokenWord, text: value.String(), offset: start, hasWildcard: hasWildcard}, nil
}

type queryParser struct {
	lexer        queryLexer
	peeked       *parserToken
	defaultField string
	depth        int
	clauses      int
}

// ParseQuery parses a bounded Lucene-inspired query string. Adjacent clauses are
// ORed; AND binds more tightly than OR. It supports field:value, quoted analyzed
// phrases, parentheses, +, -, NOT, wildcards, fuzzy term~0..2 suffixes, ^boost,
// and field:[lower TO upper] or brace-exclusive numeric/lexical ranges. Numeric
// bounds may use * for infinity. The parser does not implement Lucene's complete
// query-parser grammar.
func ParseQuery(defaultField, input string) (Query, error) {
	if defaultField == "" {
		return Query{}, fmt.Errorf("%w: empty default field", ErrInvalidQuery)
	}
	parser := queryParser{lexer: queryLexer{input: input}, defaultField: defaultField}
	clause, err := parser.parseOr()
	if err != nil {
		return Query{}, err
	}
	token, err := parser.peek()
	if err != nil {
		return Query{}, err
	}
	if token.kind != tokenEOF {
		return Query{}, fmt.Errorf("%w: unexpected %q at byte %d", ErrInvalidQuery, token.text, token.offset)
	}
	if parser.clauses == 0 {
		return Query{}, fmt.Errorf("%w: empty query", ErrInvalidQuery)
	}
	if len(clause) == 1 && clause[0].Occur == Should {
		return clause[0].Query, nil
	}
	return Boolean(clause...), nil
}

func (p *queryParser) peek() (parserToken, error) {
	if p.peeked != nil {
		return *p.peeked, nil
	}
	token, err := p.lexer.next()
	if err != nil {
		return parserToken{}, err
	}
	p.peeked = &token
	return token, nil
}

func (p *queryParser) take() (parserToken, error) {
	token, err := p.peek()
	p.peeked = nil
	return token, err
}

func (p *queryParser) accept(kind tokenKind) (bool, error) {
	token, err := p.peek()
	if err != nil {
		return false, err
	}
	if token.kind != kind {
		return false, nil
	}
	p.peeked = nil
	return true, nil
}

func (p *queryParser) acceptWord(word string) (bool, error) {
	token, err := p.peek()
	if err != nil {
		return false, err
	}
	if token.kind != tokenWord || token.text != word {
		return false, nil
	}
	p.peeked = nil
	return true, nil
}

func (p *queryParser) parseOr() ([]Clause, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for {
		operator, err := p.acceptWord("OR")
		if err != nil {
			return nil, err
		}
		if !operator {
			token, err := p.peek()
			if err != nil || !startsClause(token) {
				return left, err
			}
		}
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = append(left, right...)
	}
}

func (p *queryParser) parseAnd() ([]Clause, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		operator, err := p.acceptWord("AND")
		if err != nil {
			return nil, err
		}
		if !operator {
			return left, nil
		}
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = combineAnd(left, right)
	}
}

func combineAnd(left, right []Clause) []Clause {
	for _, clauses := range [][]Clause{left, right} {
		for position := range clauses {
			if clauses[position].Occur == Should {
				clauses[position].Occur = Must
			}
		}
	}
	return append(left, right...)
}

func (p *queryParser) parseUnary() ([]Clause, error) {
	occur := Should
	token, err := p.peek()
	if err != nil {
		return nil, err
	}
	if token.kind == tokenWord && (token.text == "AND" || token.text == "OR") {
		return nil, fmt.Errorf("%w: misplaced %s at byte %d", ErrInvalidQuery, token.text, token.offset)
	}
	if token.kind == tokenPlus || token.kind == tokenMinus || token.kind == tokenWord && token.text == "NOT" {
		p.peeked = nil
		switch {
		case token.kind == tokenPlus:
			occur = Must
		case token.kind == tokenMinus, token.text == "NOT":
			occur = MustNot
		}
	}
	query, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	return []Clause{{Occur: occur, Query: query}}, nil
}

func (p *queryParser) parsePrimary() (Query, error) {
	token, err := p.take()
	if err != nil {
		return Query{}, err
	}
	if token.kind == tokenLeftParen {
		p.depth++
		if p.depth > maxParserDepth {
			return Query{}, fmt.Errorf("%w: parentheses exceed depth %d", ErrInvalidQuery, maxParserDepth)
		}
		clauses, err := p.parseOr()
		if err != nil {
			return Query{}, err
		}
		closed, err := p.accept(tokenRightParen)
		p.depth--
		if err != nil || !closed {
			return Query{}, fmt.Errorf("%w: expected closing parenthesis", ErrInvalidQuery)
		}
		if len(clauses) == 1 && clauses[0].Occur == Should {
			return clauses[0].Query, nil
		}
		return Boolean(clauses...), nil
	}
	if token.kind != tokenWord && token.kind != tokenPhrase {
		return Query{}, fmt.Errorf("%w: expected term at byte %d", ErrInvalidQuery, token.offset)
	}
	field := p.defaultField
	if token.kind == tokenWord {
		colon, err := p.accept(tokenColon)
		if err != nil {
			return Query{}, err
		}
		if colon {
			field = token.text
			token, err = p.take()
			if err != nil {
				return Query{}, err
			}
		}
	}
	if token.kind == tokenLeftBracket || token.kind == tokenLeftBrace {
		return p.parseRange(field, token.kind == tokenLeftBracket)
	}
	if token.kind != tokenWord && token.kind != tokenPhrase {
		return Query{}, fmt.Errorf("%w: missing value for field %q", ErrInvalidQuery, field)
	}
	p.clauses++
	if p.clauses > maxParserClauses {
		return Query{}, fmt.Errorf("%w: query exceeds %d clauses", ErrInvalidQuery, maxParserClauses)
	}
	var query Query
	if token.kind == tokenPhrase {
		query = Phrase(field, token.text)
	} else if token.hasWildcard {
		query = Wildcard(field, token.text)
	} else {
		query = Match(field, token.text)
	}
	fuzzy, err := p.accept(tokenTilde)
	if err != nil {
		return Query{}, err
	}
	if fuzzy {
		if token.kind != tokenWord || token.hasWildcard {
			return Query{}, fmt.Errorf("%w: fuzzy suffix applies only to non-wildcard terms", ErrInvalidQuery)
		}
		edits := 1
		number, err := p.peek()
		if err != nil {
			return Query{}, err
		}
		if number.kind == tokenWord {
			parsed, err := strconv.Atoi(number.text)
			if err != nil {
				return Query{}, fmt.Errorf("%w: invalid fuzzy edit count %q", ErrInvalidQuery, number.text)
			}
			p.peeked = nil
			edits = parsed
		}
		query = Fuzzy(field, token.text, edits)
	}
	boost, err := p.accept(tokenCaret)
	if err != nil {
		return Query{}, err
	}
	if boost {
		factorToken, err := p.take()
		if err != nil || factorToken.kind != tokenWord {
			return Query{}, fmt.Errorf("%w: missing boost", ErrInvalidQuery)
		}
		factor, err := strconv.ParseFloat(factorToken.text, 64)
		if err != nil {
			return Query{}, fmt.Errorf("%w: invalid boost %q", ErrInvalidQuery, factorToken.text)
		}
		query = Boost(query, factor)
	}
	return query, nil
}

func (p *queryParser) parseRange(field string, includeLower bool) (Query, error) {
	p.clauses++
	if p.clauses > maxParserClauses {
		return Query{}, fmt.Errorf("%w: query exceeds %d clauses", ErrInvalidQuery, maxParserClauses)
	}
	lower, err := p.rangeBound()
	if err != nil {
		return Query{}, err
	}
	to, err := p.acceptWord("TO")
	if err != nil || !to {
		return Query{}, fmt.Errorf("%w: expected TO in range", ErrInvalidQuery)
	}
	upper, err := p.rangeBound()
	if err != nil {
		return Query{}, err
	}
	close, err := p.take()
	if err != nil || close.kind != tokenRightBracket && close.kind != tokenRightBrace {
		return Query{}, fmt.Errorf("%w: missing range close", ErrInvalidQuery)
	}
	includeUpper := close.kind == tokenRightBracket
	lowerNumber, lowerErr := strconv.ParseFloat(lower.text, 64)
	upperNumber, upperErr := strconv.ParseFloat(upper.text, 64)
	if lower.text == "*" {
		lowerNumber, lowerErr = math.Inf(-1), nil
	}
	if upper.text == "*" {
		upperNumber, upperErr = math.Inf(1), nil
	}
	if lowerErr == nil && upperErr == nil {
		return NumberRange(field, lowerNumber, upperNumber, includeLower, includeUpper), nil
	}
	if lower.text == "*" || upper.text == "*" {
		return Query{}, fmt.Errorf("%w: unbounded lexical ranges are not supported", ErrInvalidQuery)
	}
	return TermRange(field, lower.text, upper.text, includeLower, includeUpper), nil
}

func (p *queryParser) rangeBound() (parserToken, error) {
	token, err := p.take()
	if err != nil {
		return parserToken{}, err
	}
	sign := ""
	if token.kind == tokenMinus || token.kind == tokenPlus {
		sign = token.text
		token, err = p.take()
		if err != nil {
			return parserToken{}, err
		}
	}
	if token.kind != tokenWord {
		return parserToken{}, fmt.Errorf("%w: missing range bound", ErrInvalidQuery)
	}
	token.text = sign + token.text
	return token, nil
}

func startsClause(token parserToken) bool {
	if token.kind == tokenWord && (token.text == "AND" || token.text == "OR") {
		return false
	}
	return token.kind == tokenWord || token.kind == tokenPhrase || token.kind == tokenLeftParen || token.kind == tokenPlus || token.kind == tokenMinus
}

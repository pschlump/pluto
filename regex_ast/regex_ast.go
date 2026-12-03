/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package regex_ast defines the regular-expression syntax tree that
// feeds the nfa package, and a parser for a small lexer-oriented
// pattern dialect.
//
// Matching is byte-oriented: a character in a pattern is one byte
// 0-255. The Lexie dialect parsed by Parse supports literal bytes, '.'
// (any byte except newline), character classes [abc] [^abc] [a-z],
// r* r+ r?, concatenation, alternation r1|r2, grouping (r), and
// backslash escapes. Unquoted whitespace in a pattern is an error.
//
// Every Node records the source position (file, line, column) of the
// pattern text that produced it, and every parse failure is a
// *srcpos.Error located in the original source file, not merely at an
// offset within the pattern. That lets later stages (NFA, DFA, and
// ultimately user-facing diagnostics) point back at the exact spot in
// the user's input file.
//
// Other front ends (a grep BRE/ERE parser, for instance) build the
// same Node tree with the exported constructors and share the whole
// back end. Trees are immutable once built and safe to share between
// goroutines.
package regex_ast

import (
	"fmt"
	"strings"

	"github.com/pschlump/pluto/srcpos"
)

// Kind identifies a regex AST node kind.
type Kind int

const (
	Lit   Kind = iota // a single literal byte
	Class             // a character class: Ranges, negated if Negated
	Any               // '.' — any byte except '\n'
	Cat               // concatenation of Kids
	Alt               // alternation of Kids
	Star              // zero or more of Kids[0]
	Plus              // one or more of Kids[0]
	Quest             // optional Kids[0]
	Empty             // matches the empty string
	Bol               // zero-width: at the beginning of the input (^)
	Eol               // consumes the distinguished end-of-input symbol ($)
)

// Node is one regex AST node.
type Node struct {
	Kind    Kind
	Lit     byte       // Lit: the byte
	Ranges  [][2]byte  // Class: inclusive byte ranges
	Negated bool       // Class: negated
	Kids    []*Node    // Cat/Alt: operands; Star/Plus/Quest: single operand
	Pos     srcpos.Pos // source position of the pattern text for this node
}

// Parse parses pattern text into a regex AST. origin is the source
// position of the pattern's first byte (use the zero Pos when the
// pattern has no file). Nodes and errors carry positions computed from
// origin, so a failure is reported as file:line:col of the offending
// byte in the original source. The returned error is a *srcpos.Error.
func Parse(pattern string, origin srcpos.Pos) (*Node, error) {
	p := &parser{src: pattern, origin: origin}
	n, err := p.parseAlt()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.src) {
		return nil, p.errf("unexpected %q", string(p.src[p.pos]))
	}
	return n, nil
}

// MustParse is Parse (with no origin) that panics on error; for tests
// and static patterns.
func MustParse(pattern string) *Node {
	n, err := Parse(pattern, srcpos.Pos{})
	if err != nil {
		panic(err)
	}
	return n
}

type parser struct {
	src    string
	pos    int
	origin srcpos.Pos
}

// at returns the source position of pattern offset off.
func (p *parser) at(off int) srcpos.Pos { return p.origin.Within(p.src, off) }

func (p *parser) errf(format string, args ...any) error {
	return &srcpos.Error{Pos: p.at(p.pos), Err: fmt.Errorf(format, args...)}
}

// parseAlt parses alternation: cat ('|' cat)*.
func (p *parser) parseAlt() (*Node, error) {
	left, err := p.parseCat()
	if err != nil {
		return nil, err
	}
	if p.pos >= len(p.src) || p.src[p.pos] != '|' {
		return left, nil
	}
	kids := []*Node{left}
	for p.pos < len(p.src) && p.src[p.pos] == '|' {
		p.pos++
		right, err := p.parseCat()
		if err != nil {
			return nil, err
		}
		kids = append(kids, right)
	}
	return &Node{Kind: Alt, Kids: kids, Pos: left.Pos}, nil
}

// parseCat parses concatenation: postfix*. An empty concatenation (e.g.
// between '|' and ')') is an error — there is no empty-string pattern.
func (p *parser) parseCat() (*Node, error) {
	var kids []*Node
	for p.pos < len(p.src) && p.src[p.pos] != '|' && p.src[p.pos] != ')' {
		n, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		kids = append(kids, n)
	}
	switch len(kids) {
	case 0:
		return nil, p.errf("empty pattern")
	case 1:
		return kids[0], nil
	}
	return &Node{Kind: Cat, Kids: kids, Pos: kids[0].Pos}, nil
}

// parsePostfix parses an atom with optional * + ? suffixes.
func (p *parser) parsePostfix() (*Node, error) {
	n, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case '*':
			n = &Node{Kind: Star, Kids: []*Node{n}, Pos: n.Pos}
		case '+':
			n = &Node{Kind: Plus, Kids: []*Node{n}, Pos: n.Pos}
		case '?':
			n = &Node{Kind: Quest, Kids: []*Node{n}, Pos: n.Pos}
		default:
			return n, nil
		}
		p.pos++
	}
	return n, nil
}

// parseAtom parses a single-match element: literal, escape, class, '.',
// or parenthesized group.
func (p *parser) parseAtom() (*Node, error) {
	start := p.pos
	c := p.src[p.pos]
	switch c {
	case '(':
		p.pos++
		n, err := p.parseAlt()
		if err != nil {
			return nil, err
		}
		if p.pos >= len(p.src) || p.src[p.pos] != ')' {
			return nil, p.errf("missing ')'")
		}
		p.pos++
		return n, nil
	case ')':
		return nil, p.errf("unmatched ')'")
	case '*', '+', '?':
		return nil, p.errf("%q with nothing to repeat", string(c))
	case '|':
		return nil, p.errf("empty alternative")
	case '.':
		p.pos++
		return &Node{Kind: Any, Pos: p.at(start)}, nil
	case '[':
		return p.parseClass()
	case '\\':
		p.pos++
		b, err := p.parseEscape()
		if err != nil {
			return nil, err
		}
		return &Node{Kind: Lit, Lit: b, Pos: p.at(start)}, nil
	case ' ', '\t', '\r', '\n':
		return nil, p.errf("unquoted whitespace in pattern (quote it or use a class)")
	default:
		p.pos++
		return &Node{Kind: Lit, Lit: c, Pos: p.at(start)}, nil
	}
}

// parseEscape consumes the character after a backslash and returns the
// byte it denotes. Unknown escapes denote the escaped character itself
// (e.g. \: is a literal colon).
func (p *parser) parseEscape() (byte, error) {
	if p.pos >= len(p.src) {
		return 0, p.errf("trailing backslash")
	}
	c := p.src[p.pos]
	p.pos++
	switch c {
	case 'n':
		return '\n', nil
	case 't':
		return '\t', nil
	case 'r':
		return '\r', nil
	case '0':
		return 0, nil
	}
	return c, nil
}

// parseClass parses [...] starting at '[': optional '^', then items
// (single bytes or lo-hi ranges) up to ']'. A ']' in first position is a
// literal. Escapes work inside classes.
func (p *parser) parseClass() (*Node, error) {
	p.pos++ // past '['
	n := &Node{Kind: Class, Pos: p.at(p.pos - 1)}
	if p.pos < len(p.src) && p.src[p.pos] == '^' {
		n.Negated = true
		p.pos++
	}
	first := true
	for {
		if p.pos >= len(p.src) {
			return nil, p.errf("unterminated character class")
		}
		if p.src[p.pos] == ']' && !first {
			p.pos++
			if len(n.Ranges) == 0 {
				return nil, p.errf("empty character class")
			}
			return n, nil
		}
		lo, err := p.classByte()
		if err != nil {
			return nil, err
		}
		first = false
		// Range? '-' followed by something other than ']'.
		if p.pos < len(p.src) && p.src[p.pos] == '-' && p.pos+1 < len(p.src) && p.src[p.pos+1] != ']' {
			p.pos++
			hi, err := p.classByte()
			if err != nil {
				return nil, err
			}
			if hi < lo {
				return nil, p.errf("reversed range %q-%q", string(lo), string(hi))
			}
			n.Ranges = append(n.Ranges, [2]byte{lo, hi})
			continue
		}
		n.Ranges = append(n.Ranges, [2]byte{lo, lo})
	}
}

// classByte consumes one class item (a byte or escape).
func (p *parser) classByte() (byte, error) {
	if p.src[p.pos] == '\\' {
		p.pos++
		return p.parseEscape()
	}
	c := p.src[p.pos]
	p.pos++
	return c, nil
}

// String renders the AST back as pattern text (for dumps and tests).
func (n *Node) String() string {
	var b strings.Builder
	n.write(&b, 0)
	return b.String()
}

// write renders n with parenthesization for the enclosing precedence
// level (0 = top/alternation, 1 = concatenation, 2 = postfix/atom).
func (n *Node) write(b *strings.Builder, prec int) {
	switch n.Kind {
	case Lit:
		writeLit(b, n.Lit)
	case Any:
		b.WriteByte('.')
	case Empty:
		b.WriteString("()")
	case Bol:
		b.WriteByte('^')
	case Eol:
		b.WriteByte('$')
	case Class:
		b.WriteByte('[')
		if n.Negated {
			b.WriteByte('^')
		}
		for _, r := range n.Ranges {
			writeClassByte(b, r[0])
			if r[0] != r[1] {
				b.WriteByte('-')
				writeClassByte(b, r[1])
			}
		}
		b.WriteByte(']')
	case Cat:
		if prec > 1 {
			b.WriteByte('(')
		}
		for _, k := range n.Kids {
			k.write(b, 1)
		}
		if prec > 1 {
			b.WriteByte(')')
		}
	case Alt:
		if prec > 0 {
			b.WriteByte('(')
		}
		for i, k := range n.Kids {
			if i > 0 {
				b.WriteByte('|')
			}
			k.write(b, 0)
		}
		if prec > 0 {
			b.WriteByte(')')
		}
	case Star, Plus, Quest:
		n.Kids[0].write(b, 2)
		b.WriteByte(map[Kind]byte{Star: '*', Plus: '+', Quest: '?'}[n.Kind])
	}
}

// writeLit writes a literal byte, escaping regex metacharacters.
func writeLit(b *strings.Builder, c byte) {
	if c == '\n' {
		b.WriteString(`\n`)
		return
	}
	if c == '\t' {
		b.WriteString(`\t`)
		return
	}
	if strings.ContainsRune(`\.[]()*+?|-^$`, rune(c)) || c < 0x20 || c > 0x7e {
		fmt.Fprintf(b, `\%c`, c) // simple escaping for dump readability
		return
	}
	b.WriteByte(c)
}

// writeClassByte writes a byte inside a class.
func writeClassByte(b *strings.Builder, c byte) {
	if c == '\n' {
		b.WriteString(`\n`)
		return
	}
	if strings.ContainsRune(`\]^-`, rune(c)) {
		b.WriteByte('\\')
	}
	b.WriteByte(c)
}

// Clone returns a deep copy of n.
func Clone(n *Node) *Node {
	if n == nil {
		return nil
	}
	c := *n
	if n.Ranges != nil {
		c.Ranges = append([][2]byte(nil), n.Ranges...)
	}
	if n.Kids != nil {
		c.Kids = make([]*Node, len(n.Kids))
		for i, k := range n.Kids {
			c.Kids[i] = Clone(k)
		}
	}
	return &c
}

// Repeat builds the expansion of n{min,max}: min copies followed by
// either (max-min) nested optional copies or, when max < 0, a star. It
// lets front ends with counted repetition (ERE's {n,m}) reuse the same
// back end. min == max == 0 yields Empty.
func Repeat(n *Node, min, max int) *Node {
	var kids []*Node
	for i := 0; i < min; i++ {
		kids = append(kids, Clone(n))
	}
	switch {
	case max < 0:
		kids = append(kids, &Node{Kind: Star, Kids: []*Node{Clone(n)}, Pos: n.Pos})
	case max > min:
		// a{0,2} == (a(a)?)? : nested so the NFA stays small.
		var tail *Node
		for i := 0; i < max-min; i++ {
			inner := Clone(n)
			if tail != nil {
				inner = &Node{Kind: Cat, Kids: []*Node{inner, tail}, Pos: n.Pos}
			}
			tail = &Node{Kind: Quest, Kids: []*Node{inner}, Pos: n.Pos}
		}
		kids = append(kids, tail)
	}
	switch len(kids) {
	case 0:
		return &Node{Kind: Empty, Pos: n.Pos}
	case 1:
		return kids[0]
	}
	return &Node{Kind: Cat, Kids: kids, Pos: n.Pos}
}

// Unanchored returns n prefixed by "any byte, zero or more times", so a
// whole-input automaton for it accepts as soon as n matches anywhere.
// This is how grep-style "contains" searching is done with a plain
// automaton (no restart loop in the matcher).
func Unanchored(n *Node) *Node {
	all := &Node{Kind: Class, Ranges: [][2]byte{{0, 255}}, Pos: n.Pos}
	return &Node{Kind: Cat, Pos: n.Pos, Kids: []*Node{
		{Kind: Star, Kids: []*Node{all}, Pos: n.Pos}, n}}
}

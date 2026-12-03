/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package greplib is a complete grep/egrep/fgrep implementation built on
// pluto's regex_ast, nfa and dfa packages. It exists as a worked
// example of the whole pipeline:
//
//	pattern text --parser--> regex_ast.Node --nfa.Build--> NFA
//	                                             \--dfa.Build--> DFA
//
// syntax.go is the parser: it turns grep's pattern dialects (basic
// regular expressions, extended regular expressions and fixed strings)
// into regex_ast trees. Because every Node carries the position of the
// pattern text it came from, an error in a pattern read from a -f file
// is reported as "patterns.txt:3:7: missing ')'", the same way a
// compiler reports an error in a source file.
package greplib

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// Dialect selects the pattern syntax.
type Dialect int

const (
	// BRE is POSIX basic syntax with the GNU extensions \+ \? \|.
	BRE Dialect = iota
	// ERE is POSIX extended syntax (egrep, grep -E).
	ERE
	// Fixed treats the pattern as a literal string (fgrep, grep -F).
	Fixed
)

// ParsePattern parses one pattern. origin is the position of the first
// byte of pattern in its source (a -f file line, or the command line);
// nodes and errors are located relative to it.
func ParsePattern(pattern string, d Dialect, origin srcpos.Pos) (*regex_ast.Node, error) {
	if d == Fixed {
		return parseFixed(pattern, origin), nil
	}
	p := &gparser{src: pattern, ere: d == ERE, origin: origin}
	n, err := p.parseAlt(0)
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.src) { // only an unmatched close paren stops parseAlt early
		return nil, p.errf("unmatched )")
	}
	return n, nil
}

// parseFixed builds a concatenation of literal bytes (Empty for "").
func parseFixed(s string, origin srcpos.Pos) *regex_ast.Node {
	if s == "" {
		return &regex_ast.Node{Kind: regex_ast.Empty, Pos: origin}
	}
	kids := make([]*regex_ast.Node, len(s))
	for i := 0; i < len(s); i++ {
		kids[i] = &regex_ast.Node{Kind: regex_ast.Lit, Lit: s[i], Pos: origin.Within(s, i)}
	}
	if len(kids) == 1 {
		return kids[0]
	}
	return &regex_ast.Node{Kind: regex_ast.Cat, Kids: kids, Pos: origin}
}

type gparser struct {
	src    string
	pos    int
	ere    bool
	origin srcpos.Pos
}

func (p *gparser) at(off int) srcpos.Pos { return p.origin.Within(p.src, off) }

func (p *gparser) errf(format string, args ...any) error {
	return &srcpos.Error{Pos: p.at(p.pos), Err: fmt.Errorf(format, args...)}
}

func (p *gparser) node(k regex_ast.Kind, start int) *regex_ast.Node {
	return &regex_ast.Node{Kind: k, Pos: p.at(start)}
}

// --- token helpers: BRE spells operators with a leading backslash ---

// peekOp returns the operator at the cursor ("|", "(", ")", "*", "+",
// "?", "{") and its byte length, or "" for an ordinary character.
func (p *gparser) peekOp() (op string, n int) {
	if p.pos >= len(p.src) {
		return "", 0
	}
	c := p.src[p.pos]
	if p.ere {
		switch c {
		case '|', '(', ')', '*', '+', '?', '{':
			return string(c), 1
		}
		return "", 0
	}
	if c == '*' {
		return "*", 1
	}
	if c == '\\' && p.pos+1 < len(p.src) {
		switch d := p.src[p.pos+1]; d {
		case '|', '(', ')', '+', '?', '{':
			return string(d), 2
		}
	}
	return "", 0
}

// parseAlt parses alternatives separated by "|" until ")" or the end.
func (p *gparser) parseAlt(depth int) (*regex_ast.Node, error) {
	start := p.pos
	first, err := p.parseCat(depth)
	if err != nil {
		return nil, err
	}
	kids := []*regex_ast.Node{first}
	for {
		op, n := p.peekOp()
		if op != "|" {
			break
		}
		p.pos += n
		k, err := p.parseCat(depth)
		if err != nil {
			return nil, err
		}
		kids = append(kids, k)
	}
	if len(kids) == 1 {
		return first, nil
	}
	return &regex_ast.Node{Kind: regex_ast.Alt, Kids: kids, Pos: p.at(start)}, nil
}

// parseCat parses a concatenation; an empty one is the empty string
// (grep accepts "a||b" and "()").
func (p *gparser) parseCat(depth int) (*regex_ast.Node, error) {
	start := p.pos
	var kids []*regex_ast.Node
	for p.pos < len(p.src) {
		op, _ := p.peekOp()
		if op == "|" || (op == ")" && depth > 0) {
			break
		}
		if op == ")" && p.ere && depth == 0 {
			break // reported by ParsePattern as unmatched )
		}
		atom, err := p.parsePostfix(depth, len(kids) == 0)
		if err != nil {
			return nil, err
		}
		kids = append(kids, atom)
	}
	switch len(kids) {
	case 0:
		return p.node(regex_ast.Empty, start), nil
	case 1:
		return kids[0], nil
	}
	return &regex_ast.Node{Kind: regex_ast.Cat, Kids: kids, Pos: kids[0].Pos}, nil
}

// parsePostfix parses an atom followed by repetition operators.
func (p *gparser) parsePostfix(depth int, atStart bool) (*regex_ast.Node, error) {
	n, err := p.parseAtom(depth, atStart)
	if err != nil {
		return nil, err
	}
	for {
		op, l := p.peekOp()
		switch op {
		case "*":
			n = &regex_ast.Node{Kind: regex_ast.Star, Kids: []*regex_ast.Node{n}, Pos: n.Pos}
			p.pos += l
		case "+":
			n = &regex_ast.Node{Kind: regex_ast.Plus, Kids: []*regex_ast.Node{n}, Pos: n.Pos}
			p.pos += l
		case "?":
			n = &regex_ast.Node{Kind: regex_ast.Quest, Kids: []*regex_ast.Node{n}, Pos: n.Pos}
			p.pos += l
		case "{":
			p.pos += l
			lo, hi, err := p.parseBounds()
			if err != nil {
				return nil, err
			}
			n = regex_ast.Repeat(n, lo, hi)
		default:
			return n, nil
		}
	}
}

// parseBounds parses "m}", "m,}", "m,n}" ("\}" in BRE) after the open brace.
func (p *gparser) parseBounds() (lo, hi int, err error) {
	num := func() (int, bool) {
		s := p.pos
		for p.pos < len(p.src) && p.src[p.pos] >= '0' && p.src[p.pos] <= '9' {
			p.pos++
		}
		if s == p.pos {
			return 0, false
		}
		v, e := strconv.Atoi(p.src[s:p.pos])
		if e != nil || v > 1000 {
			return 1001, true
		}
		return v, true
	}
	lo, ok := num()
	if !ok {
		return 0, 0, p.errf("invalid content of \\{\\}")
	}
	hi = lo
	if p.pos < len(p.src) && p.src[p.pos] == ',' {
		p.pos++
		if h, ok := num(); ok {
			hi = h
		} else {
			hi = -1
		}
	}
	closeLen := 1
	if !p.ere {
		closeLen = 2
	}
	want := "}"
	if !p.ere {
		want = `\}`
	}
	if !strings.HasPrefix(p.src[p.pos:], want) {
		return 0, 0, p.errf("unmatched {")
	}
	p.pos += closeLen
	if lo > 1000 || hi > 1000 {
		return 0, 0, p.errf("regular expression too big")
	}
	if hi >= 0 && hi < lo {
		return 0, 0, p.errf("invalid content of \\{\\}")
	}
	return lo, hi, nil
}

// parseAtom parses one atom: group, class, dot, anchor, escape or literal.
func (p *gparser) parseAtom(depth int, atStart bool) (*regex_ast.Node, error) {
	start := p.pos
	if op, l := p.peekOp(); op != "" {
		switch op {
		case "(":
			p.pos += l
			inner, err := p.parseAlt(depth + 1)
			if err != nil {
				return nil, err
			}
			if op2, l2 := p.peekOp(); op2 != ")" {
				p.pos = start
				return nil, p.errf("unmatched (")
			} else {
				p.pos += l2
			}
			return inner, nil
		case "*":
			if atStart { // leading * is literal in BRE and in GNU ERE
				p.pos += l
				return &regex_ast.Node{Kind: regex_ast.Lit, Lit: '*', Pos: p.at(start)}, nil
			}
		case "+", "?", "{":
			if !p.ere || atStart {
				if p.ere && op == "{" {
					p.pos += l
					return &regex_ast.Node{Kind: regex_ast.Lit, Lit: '{', Pos: p.at(start)}, nil
				}
				if p.ere {
					p.pos += l
					return &regex_ast.Node{Kind: regex_ast.Lit, Lit: op[0], Pos: p.at(start)}, nil
				}
			}
		}
		if !p.ere {
			return nil, p.errf("invalid preceding regular expression")
		}
		return nil, p.errf("invalid preceding regular expression")
	}
	c := p.src[p.pos]
	switch c {
	case '.':
		p.pos++
		return p.node(regex_ast.Any, start), nil
	case '[':
		return p.parseBracket()
	case '^':
		if p.ere || atStart || p.afterOpen(start) {
			p.pos++
			return p.node(regex_ast.Bol, start), nil
		}
	case '$':
		if p.ere || p.atEnd(start+1) {
			p.pos++
			return p.node(regex_ast.Eol, start), nil
		}
	case '\\':
		return p.parseEscape()
	}
	p.pos++
	return &regex_ast.Node{Kind: regex_ast.Lit, Lit: c, Pos: p.at(start)}, nil
}

// afterOpen reports whether a BRE '^' at off follows "\(" or "\|".
func (p *gparser) afterOpen(off int) bool {
	return off >= 2 && p.src[off-2] == '\\' && (p.src[off-1] == '(' || p.src[off-1] == '|')
}

// atEnd reports whether a BRE '$' ending at off ends the pattern or
// precedes "\)" or "\|".
func (p *gparser) atEnd(off int) bool {
	rest := p.src[off:]
	return rest == "" || strings.HasPrefix(rest, `\)`) || strings.HasPrefix(rest, `\|`)
}

var classEscapes = map[byte]struct {
	ranges  [][2]byte
	negated bool
}{
	'w': {[][2]byte{{'a', 'z'}, {'A', 'Z'}, {'0', '9'}, {'_', '_'}}, false},
	'W': {[][2]byte{{'a', 'z'}, {'A', 'Z'}, {'0', '9'}, {'_', '_'}}, true},
	's': {[][2]byte{{' ', ' '}, {'\t', '\r'}}, false},
	'S': {[][2]byte{{' ', ' '}, {'\t', '\r'}}, true},
}

// parseEscape handles a backslash in either dialect (BRE operator
// escapes were consumed by peekOp already).
func (p *gparser) parseEscape() (*regex_ast.Node, error) {
	start := p.pos
	p.pos++ // backslash
	if p.pos >= len(p.src) {
		return nil, p.errf("trailing backslash (\\)")
	}
	c := p.src[p.pos]
	p.pos++
	if ce, ok := classEscapes[c]; ok {
		return &regex_ast.Node{Kind: regex_ast.Class, Ranges: ce.ranges, Negated: ce.negated, Pos: p.at(start)}, nil
	}
	switch {
	case c >= '1' && c <= '9':
		p.pos = start
		return nil, p.errf("back-references are not supported: they cannot be matched by a finite automaton")
	case c == 'b' || c == 'B' || c == '<' || c == '>' || c == '`' || c == '\'':
		p.pos = start
		return nil, p.errf("\\%c (word-boundary assertion) is not supported", c)
	case c == 'n':
		c = '\n'
	case c == 't':
		c = '\t'
	}
	return &regex_ast.Node{Kind: regex_ast.Lit, Lit: c, Pos: p.at(start)}, nil
}

var posixClasses = map[string][][2]byte{
	"alpha":  {{'a', 'z'}, {'A', 'Z'}},
	"digit":  {{'0', '9'}},
	"alnum":  {{'a', 'z'}, {'A', 'Z'}, {'0', '9'}},
	"upper":  {{'A', 'Z'}},
	"lower":  {{'a', 'z'}},
	"space":  {{' ', ' '}, {'\t', '\r'}},
	"blank":  {{' ', ' '}, {'\t', '\t'}},
	"punct":  {{'!', '/'}, {':', '@'}, {'[', '`'}, {'{', '~'}},
	"print":  {{' ', '~'}},
	"graph":  {{'!', '~'}},
	"cntrl":  {{0, 31}, {127, 127}},
	"xdigit": {{'0', '9'}, {'a', 'f'}, {'A', 'F'}},
}

// parseBracket parses [...] including [^...], ranges and [:class:].
func (p *gparser) parseBracket() (*regex_ast.Node, error) {
	start := p.pos
	p.pos++ // [
	n := &regex_ast.Node{Kind: regex_ast.Class, Pos: p.at(start)}
	if p.pos < len(p.src) && p.src[p.pos] == '^' {
		n.Negated = true
		p.pos++
	}
	first := true
	for {
		if p.pos >= len(p.src) {
			p.pos = start
			return nil, p.errf("unmatched [")
		}
		c := p.src[p.pos]
		if c == ']' && !first {
			p.pos++
			return n, nil
		}
		first = false
		if c == '[' && p.pos+1 < len(p.src) && p.src[p.pos+1] == ':' {
			end := strings.Index(p.src[p.pos+2:], ":]")
			if end < 0 {
				p.pos = start
				return nil, p.errf("unmatched [")
			}
			name := p.src[p.pos+2 : p.pos+2+end]
			rs, ok := posixClasses[name]
			if !ok {
				return nil, p.errf("invalid character class [:%s:]", name)
			}
			n.Ranges = append(n.Ranges, rs...)
			p.pos += end + 4
			continue
		}
		p.pos++
		lo := c
		if p.pos+1 < len(p.src) && p.src[p.pos] == '-' && p.src[p.pos+1] != ']' {
			hi := p.src[p.pos+1]
			if hi < lo {
				return nil, p.errf("invalid range end")
			}
			p.pos += 2
			n.Ranges = append(n.Ranges, [2]byte{lo, hi})
			continue
		}
		n.Ranges = append(n.Ranges, [2]byte{lo, lo})
	}
}

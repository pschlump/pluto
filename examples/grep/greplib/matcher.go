/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package greplib

import (
	"errors"
	"fmt"

	"github.com/pschlump/pluto/dfa"
	"github.com/pschlump/pluto/nfa"
	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// Engine selects how patterns are executed.
type Engine int

const (
	// EngineAuto builds a DFA, and falls back to running the NFA
	// directly if subset construction exceeds MaxDFAStates.
	EngineAuto Engine = iota
	// EngineNFA always simulates the NFA directly (no DFA is built).
	EngineNFA
	// EngineDFA always builds the DFA and fails if it is too large.
	EngineDFA
)

// MaxDFAStates bounds subset construction in EngineAuto and EngineDFA.
const MaxDFAStates = 4000

// automaton is the part of nfa.Sim and dfa.DFA that grep needs. The two
// engines are interchangeable behind it.
type automaton interface {
	Longest(data []byte, bol, eof bool) (end, rule int, ok bool)
	Contains(data []byte, bol, eof bool) (rule int, ok bool)
}

// Matcher answers match questions about single lines for a set of
// patterns. A Matcher holds mutable state (an NFA simulator) and is not
// safe for concurrent use; build one per goroutine from the same ASTs.
type Matcher struct {
	any    automaton // unanchored: "does the line contain a match?"
	anch   automaton // anchored at a start: used to locate matches
	Engine string    // "nfa" or "dfa": the engine actually in use
	// Patterns holds each pattern's origin so a match can be traced
	// back to the -e argument or -f file line that produced it.
	Patterns []srcpos.Pos
	// NFAStates and DFAStates report automaton sizes (DFAStates is 0
	// when the NFA is run directly).
	NFAStates, DFAStates int
	// Note explains an automatic engine fallback; empty otherwise.
	Note string
}

// NewMatcher compiles the pattern trees (one automaton rule each) with
// the requested engine. origins[i] is the source position of pattern i.
func NewMatcher(asts []*regex_ast.Node, origins []srcpos.Pos, eng Engine) (*Matcher, error) {
	if len(asts) == 0 {
		return nil, errors.New("no patterns")
	}
	m := &Matcher{Patterns: origins}
	anchRules := make([]nfa.Rule, len(asts))
	anyRules := make([]nfa.Rule, len(asts))
	for i, a := range asts {
		pos := origins[i]
		anchRules[i] = nfa.Rule{AST: a, Pos: pos}
		anyRules[i] = nfa.Rule{AST: regex_ast.Unanchored(a), Pos: pos}
	}
	nAnch, nAny := nfa.Build(anchRules), nfa.Build(anyRules)
	m.NFAStates = len(nAny.States)

	useNFA := eng == EngineNFA
	if !useNFA {
		dAny, err1 := dfa.Build(nAny, dfa.Options{MaxStates: MaxDFAStates})
		dAnch, err2 := dfa.Build(nAnch, dfa.Options{MaxStates: MaxDFAStates})
		switch {
		case err1 == nil && err2 == nil:
			dAny, dAnch = dAny.Minimize(), dAnch.Minimize()
			m.any, m.anch, m.Engine, m.DFAStates = dAny, dAnch, "dfa", len(dAny.States)
			return m, nil
		case eng == EngineDFA:
			return nil, fmt.Errorf("DFA too large: %w", errors.Join(err1, err2))
		}
		m.Note = fmt.Sprintf("DFA exceeded %d states; running the NFA directly", MaxDFAStates)
	}
	m.any, m.anch, m.Engine = nfa.NewSim(nAny), nfa.NewSim(nAnch), "nfa"
	return m, nil
}

// Contains reports whether line matches any pattern, and the lowest
// numbered pattern that matched first.
func (m *Matcher) Contains(line []byte) (pattern int, ok bool) {
	return m.any.Contains(line, true, true)
}

// Find returns the leftmost-longest match in line at or after from.
// bol is true only when from is 0. pattern is the matching pattern.
func (m *Matcher) Find(line []byte, from int) (start, end, pattern int, ok bool) {
	for i := from; i <= len(line); i++ {
		if e, r, found := m.anch.Longest(line[i:], i == 0, true); found {
			return i, i + e, r, true
		}
	}
	return -1, -1, -1, false
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// FindWord is Find restricted to non-empty matches surrounded by
// non-word characters (grep -w). For each candidate start it tries the
// longest match, then progressively shorter ones, as GNU grep does.
func (m *Matcher) FindWord(line []byte, from int) (start, end, pattern int, ok bool) {
	for i := from; i < len(line); i++ {
		if i > 0 && isWord(line[i-1]) {
			continue
		}
		e, _, found := m.anch.Longest(line[i:], i == 0, true)
		if !found {
			continue
		}
		for k := i + e; k > i; k-- {
			if k < len(line) && isWord(line[k]) {
				continue
			}
			if e2, r, ok := m.anch.Longest(line[i:k], i == 0, k == len(line)); ok && e2 == k-i {
				return i, k, r, true
			}
		}
	}
	return -1, -1, -1, false
}

// foldCase rewrites n so letters match in either case (grep -i). It
// mutates n, which must be a tree the caller owns.
func foldCase(n *regex_ast.Node) {
	other := func(c byte) (byte, bool) {
		switch {
		case c >= 'a' && c <= 'z':
			return c - 32, true
		case c >= 'A' && c <= 'Z':
			return c + 32, true
		}
		return 0, false
	}
	switch n.Kind {
	case regex_ast.Lit:
		if o, ok := other(n.Lit); ok {
			n.Kind = regex_ast.Class
			n.Ranges = [][2]byte{{n.Lit, n.Lit}, {o, o}}
		}
	case regex_ast.Class:
		extra := [][2]byte(nil)
		for _, r := range n.Ranges {
			for c := int(r[0]); c <= int(r[1]); c++ {
				if o, ok := other(byte(c)); ok {
					extra = append(extra, [2]byte{o, o})
				}
			}
		}
		n.Ranges = append(n.Ranges, extra...)
	}
	for _, k := range n.Kids {
		foldCase(k)
	}
}

// wholeLine wraps n as ^(n)$ (grep -x).
func wholeLine(n *regex_ast.Node) *regex_ast.Node {
	return &regex_ast.Node{Kind: regex_ast.Cat, Pos: n.Pos, Kids: []*regex_ast.Node{
		{Kind: regex_ast.Bol, Pos: n.Pos}, n, {Kind: regex_ast.Eol, Pos: n.Pos}}}
}

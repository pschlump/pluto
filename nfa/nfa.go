/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package nfa builds nondeterministic finite automata from regex_ast
// trees by Thompson's construction, and can run them directly.
//
// The input alphabet is bytes 0-255 plus the distinguished EOF symbol;
// transitions carry a SymSet over that alphabet. A '$' in a pattern is a
// transition on EOF, and '^' is a zero-width edge followed only when the
// start closure is computed at the beginning of the input.
//
// Many rules may be combined into one NFA under a single start state.
// Each rule's fragment has its own accept state tagged with the rule
// index, so a match reports WHICH rule matched, earliest rule winning
// ties. Every state remembers the rule it belongs to (RuleOf) and the
// source position (file:line:col) of the pattern text that produced it
// (StatePos), which later stages use to produce diagnostics that point
// back to the user's original source.
//
// An NFA is immutable after Build and may be shared by any number of
// goroutines; the mutable matching state lives in Sim, one per goroutine.
package nfa

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// NSyms is the alphabet size: 256 bytes plus the $EOF symbol.
const NSyms = 257

// EOF is the distinguished end-of-input input symbol.
const EOF = 256

// SymSet is a set of input symbols: a bit set over bytes 0-255 plus an
// EOF flag.
type SymSet struct {
	Bits [4]uint64
	EOF  bool
}

// Add puts symbol s (0..255, or EOF) into the set.
func (s *SymSet) Add(sym int) {
	if sym == EOF {
		s.EOF = true
		return
	}
	s.Bits[sym>>6] |= 1 << (uint(sym) & 63)
}

// AddRange puts all bytes lo..hi (inclusive) into the set.
func (s *SymSet) AddRange(lo, hi byte) {
	for b := lo; ; b++ {
		s.Add(int(b))
		if b == hi {
			return
		}
	}
}

// Contains reports whether sym is in the set.
func (s *SymSet) Contains(sym int) bool {
	if sym == EOF {
		return s.EOF
	}
	return s.Bits[sym>>6]&(1<<(uint(sym)&63)) != 0
}

// IsEmpty reports whether the set has no symbols.
func (s *SymSet) IsEmpty() bool {
	return !s.EOF && s.Bits == [4]uint64{}
}

// Complement returns the set of all symbols not in s.
func (s *SymSet) Complement() *SymSet {
	r := &SymSet{EOF: !s.EOF}
	for i := range r.Bits {
		r.Bits[i] = ^s.Bits[i]
	}
	return r
}

// State is one NFA state.
type State struct {
	ID     int        // index in NFA.States
	Eps    []*State   // epsilon transitions
	BolEps []*State   // epsilon edges followed only at the beginning of input
	Pos    srcpos.Pos // source position of the pattern text that created the state
	Trans  []Trans    // symbol-set transitions
	Accept int        // rule index this state accepts, or -1
}

// Trans is a transition on a set of input symbols.
type Trans struct {
	Set *SymSet
	To  *State
}

// NFA is one machine's nondeterministic automaton.
type NFA struct {
	States []*State
	Start  *State
	// RuleOf[i] is the index of the rule whose fragment States[i]
	// belongs to, or -1 for the machine start state. Fragments are
	// disjoint; used to attach error annotations in DFA construction.
	RuleOf []int
	// Rules holds each rule's source position, indexed by rule.
	Rules []srcpos.Pos
}

// Rule is one machine rule's compiled pattern: the regex AST, or an
// $EOF rule.
type Rule struct {
	AST   *regex_ast.Node // nil when IsEOF
	IsEOF bool
	Pos   srcpos.Pos // where the rule is defined (used for $EOF rules and diagnostics)
}

// Build constructs the NFA for one machine from its rules, in rule
// order.
func Build(rules []Rule) *NFA {
	b := &builder{}
	nfa := &NFA{Start: b.state(srcpos.Pos{})}
	ruleOf := map[*State]int{nfa.Start: -1}
	for i, r := range rules {
		var f frag
		nfa.Rules = append(nfa.Rules, r.Pos)
		if r.IsEOF {
			f = b.litSet(&SymSet{EOF: true}, r.Pos)
		} else {
			f = b.build(r.AST)
		}
		f.end.Accept = i
		// Record fragment membership (fragments are disjoint, so a BFS
		// from f.start visits exactly this rule's states).
		var mark func(s *State)
		mark = func(s *State) {
			if _, ok := ruleOf[s]; ok {
				return
			}
			ruleOf[s] = i
			for _, e := range s.Eps {
				mark(e)
			}
			for _, e := range s.BolEps {
				mark(e)
			}
			for _, t := range s.Trans {
				mark(t.To)
			}
		}
		mark(f.start)
		nfa.Start.Eps = append(nfa.Start.Eps, f.start)
	}
	// Assign IDs in discovery order from the start state for stable dumps.
	seen := map[*State]bool{}
	var order func(s *State)
	order = func(s *State) {
		if seen[s] {
			return
		}
		seen[s] = true
		s.ID = len(nfa.States)
		nfa.States = append(nfa.States, s)
		for _, e := range s.Eps {
			order(e)
		}
		for _, e := range s.BolEps {
			order(e)
		}
		for _, t := range s.Trans {
			order(t.To)
		}
	}
	order(nfa.Start)
	nfa.RuleOf = make([]int, len(nfa.States))
	for _, s := range nfa.States {
		nfa.RuleOf[s.ID] = ruleOf[s]
	}
	return nfa
}

// frag is a Thompson fragment: entry state and (single) accept tail.
type frag struct {
	start, end *State
}

type builder struct{}

func (b *builder) state(pos srcpos.Pos) *State {
	return &State{Accept: -1, Pos: pos}
}

func (b *builder) litSet(s *SymSet, pos srcpos.Pos) frag {
	st, en := b.state(pos), b.state(pos)
	st.Trans = append(st.Trans, Trans{Set: s, To: en})
	return frag{st, en}
}

// build constructs the fragment for one regex AST node.
func (b *builder) build(n *regex_ast.Node) frag {
	pos := n.Pos
	switch n.Kind {
	case regex_ast.Lit:
		s := &SymSet{}
		s.Add(int(n.Lit))
		return b.litSet(s, pos)
	case regex_ast.Any:
		s := &SymSet{}
		s.AddRange(0, 255)
		s.Bits['\n'>>6] &^= 1 << ('\n' & 63) // '.' excludes newline
		return b.litSet(s, pos)
	case regex_ast.Class:
		s := &SymSet{}
		for _, r := range n.Ranges {
			s.AddRange(r[0], r[1])
		}
		if n.Negated {
			s = s.Complement()
			s.EOF = false // classes never match $EOF
		}
		return b.litSet(s, pos)
	case regex_ast.Empty:
		st, en := b.state(pos), b.state(pos)
		st.Eps = append(st.Eps, en)
		return frag{st, en}
	case regex_ast.Bol:
		st, en := b.state(pos), b.state(pos)
		st.BolEps = append(st.BolEps, en)
		return frag{st, en}
	case regex_ast.Eol:
		return b.litSet(&SymSet{EOF: true}, pos)
	case regex_ast.Cat:
		f := b.build(n.Kids[0])
		for _, k := range n.Kids[1:] {
			g := b.build(k)
			f.end.Eps = append(f.end.Eps, g.start)
			f = frag{f.start, g.end}
		}
		return f
	case regex_ast.Alt:
		st, en := b.state(pos), b.state(pos)
		for _, k := range n.Kids {
			g := b.build(k)
			st.Eps = append(st.Eps, g.start)
			g.end.Eps = append(g.end.Eps, en)
		}
		return frag{st, en}
	case regex_ast.Star:
		st, en := b.state(pos), b.state(pos)
		g := b.build(n.Kids[0])
		st.Eps = append(st.Eps, g.start, en)
		g.end.Eps = append(g.end.Eps, g.start, en)
		return frag{st, en}
	case regex_ast.Plus:
		// r+ == r r*
		g := b.build(n.Kids[0])
		en := b.state(pos)
		g.end.Eps = append(g.end.Eps, g.start, en)
		return frag{g.start, en}
	case regex_ast.Quest:
		st, en := b.state(pos), b.state(pos)
		g := b.build(n.Kids[0])
		st.Eps = append(st.Eps, g.start, en)
		g.end.Eps = append(g.end.Eps, en)
		return frag{st, en}
	}
	panic(fmt.Sprintf("nfa: unknown regex node kind %d", n.Kind))
}

// StatePos returns the source position of the pattern text that
// created state id, or the zero Pos for the machine start state.
func (n *NFA) StatePos(id int) srcpos.Pos { return n.States[id].Pos }

// RulePos returns the source position where rule i was defined.
func (n *NFA) RulePos(i int) srcpos.Pos {
	if i < 0 || i >= len(n.Rules) {
		return srcpos.Pos{}
	}
	return n.Rules[i]
}

// Text renders the NFA as a readable state/transition listing (the
// dump.nfa debug output).
func (n *NFA) Text() string {
	var b strings.Builder
	for _, s := range n.States {
		fmt.Fprintf(&b, "s%d", s.ID)
		if s == n.Start {
			b.WriteString(" start")
		}
		if s.Accept >= 0 {
			fmt.Fprintf(&b, " accept(rule %d)", s.Accept)
		}
		b.WriteByte('\n')
		for _, t := range s.Trans {
			fmt.Fprintf(&b, "  %s -> s%d\n", symSetString(t.Set), t.To.ID)
		}
		for _, e := range s.Eps {
			fmt.Fprintf(&b, "  eps -> s%d\n", e.ID)
		}
		for _, e := range s.BolEps {
			fmt.Fprintf(&b, "  bol -> s%d\n", e.ID)
		}
	}
	return b.String()
}

// Dot renders the NFA as a graphviz dot graph (the dot.nfa debug output).
func (n *NFA) Dot(name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "digraph %s {\n  rankdir=LR;\n  node [shape=circle];\n", name)
	fmt.Fprintf(&b, "  start [shape=point];\n  start -> s%d;\n", n.Start.ID)
	for _, s := range n.States {
		if s.Accept >= 0 {
			fmt.Fprintf(&b, "  s%d [shape=doublecircle, label=\"s%d\\nrule %d\"];\n", s.ID, s.ID, s.Accept)
		}
		for _, t := range s.Trans {
			fmt.Fprintf(&b, "  s%d -> s%d [label=%q];\n", s.ID, t.To.ID, symSetString(t.Set))
		}
		for _, e := range s.Eps {
			fmt.Fprintf(&b, "  s%d -> s%d [label=\"ε\", style=dashed];\n", s.ID, e.ID)
		}
		for _, e := range s.BolEps {
			fmt.Fprintf(&b, "  s%d -> s%d [label=\"^\", style=dashed];\n", s.ID, e.ID)
		}
	}
	b.WriteString("}\n")
	return b.String()
}

// symSetString renders a symbol set compactly as a class-like string.
func symSetString(s *SymSet) string {
	var parts []string
	// Coalesce set bits into ranges for readability.
	lo := -1
	for sym := 0; sym < 256; sym++ {
		if s.Contains(sym) {
			if lo < 0 {
				lo = sym
			}
			continue
		}
		if lo >= 0 {
			parts = append(parts, rangeString(lo, sym-1))
			lo = -1
		}
	}
	if lo >= 0 {
		parts = append(parts, rangeString(lo, 255))
	}
	if s.EOF {
		parts = append(parts, "$EOF")
	}
	return "[" + strings.Join(parts, " ") + "]"
}

// rangeString renders one byte or byte range readably.
func rangeString(lo, hi int) string {
	if lo == hi {
		return byteString(byte(lo))
	}
	return byteString(byte(lo)) + "-" + byteString(byte(hi))
}

// byteString renders a byte readably.
func byteString(c byte) string {
	switch {
	case c == '\n':
		return `\n`
	case c == '\t':
		return `\t`
	case c == '\r':
		return `\r`
	case c < 0x20 || c > 0x7e:
		return fmt.Sprintf(`\x%02x`, c)
	case c == ' ':
		return "' '"
	default:
		return string(c)
	}
}

// SortedStates returns the states in ID order (dumps are deterministic;
// IDs are assigned in discovery order, this is for clarity at call sites).
func (n *NFA) SortedStates() []*State {
	out := make([]*State, len(n.States))
	copy(out, n.States)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

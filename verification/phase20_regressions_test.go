/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/pschlump/pluto/dfa"
	"github.com/pschlump/pluto/nfa"
	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

func TestPhase20SourcePositions(t *testing.T) {
	origin := srcpos.Pos{File: "rules.lex", Line: 7, Col: 4, Offset: 120}
	text := "ab\nxy\nz"
	if got, want := origin.Advance(text), (srcpos.Pos{File: "rules.lex", Line: 9, Col: 2, Offset: 127}); got != want {
		t.Fatalf("Advance: got %+v want %+v", got, want)
	}
	for _, tc := range []struct {
		off       int
		line, col int
	}{
		{-10, 7, 4}, {0, 7, 4}, {2, 7, 6}, {3, 8, 1}, {5, 8, 3}, {6, 9, 1}, {7, 9, 2}, {99, 9, 2},
	} {
		got := origin.Within(text, tc.off)
		if got.Line != tc.line || got.Col != tc.col {
			t.Errorf("Within(%d): got line:col %d:%d want %d:%d", tc.off, got.Line, got.Col, tc.line, tc.col)
		}
	}
	cause := errors.New("bad token")
	err := srcpos.Errorf(srcpos.Pos{Line: 1, Col: 1, Offset: 3}, "parse: %w", cause)
	relocated := srcpos.Relocate(fmt.Errorf("outer: %w", err), origin, text)
	pos, ok := srcpos.PosOf(relocated)
	if !ok || pos.Line != 8 || pos.Col != 1 || !errors.Is(relocated, cause) {
		t.Fatalf("Relocate: pos=%+v ok=%v err=%v", pos, ok, relocated)
	}
	var list srcpos.ErrorList
	list.Add(nil)
	if list.Err() != nil {
		t.Fatal("empty ErrorList is non-nil")
	}
	list.Addf(origin, "first")
	list.Add(cause)
	if got := list.Error(); got != "rules.lex:7:4: first\nbad token" {
		t.Fatalf("ErrorList: %q", got)
	}
}

func TestPhase20ParserAndAST(t *testing.T) {
	valid := []string{`a`, `ab|c`, `(ab|c)*`, `[a-z]`, `[^a-z]`, `[]a]`, `[a-]`, `a**+?`, `\n\t\r\0\x`}
	for _, pattern := range valid {
		if _, err := regex_ast.Parse(pattern, srcpos.Pos{}); err != nil {
			t.Errorf("valid pattern %q: %v", pattern, err)
		}
	}
	invalid := []string{"", "a|", "(a", "a)", "*a", "a b", "[", "[]", "[^]", "[z-a]", `a\`}
	for _, pattern := range invalid {
		if _, err := regex_ast.Parse(pattern, srcpos.Pos{}); err == nil {
			t.Errorf("invalid pattern %q parsed", pattern)
		} else if _, ok := srcpos.PosOf(err); !ok {
			t.Errorf("error for %q has no position", pattern)
		}
	}
	negated := regex_ast.MustParse(`[^a-z]`)
	if !negated.Negated {
		t.Fatal("negated class lost its Negated flag")
	}
	n := regex_ast.MustParse(`ab|c`)
	clone := regex_ast.Clone(n)
	if clone.String() != n.String() || clone == n {
		t.Fatalf("Clone: %q versus %q", clone, n)
	}
	for _, tc := range []struct {
		min, max int
		want     string
	}{{0, 0, "()"}, {2, 2, "aa"}, {1, -1, "aa*"}, {0, 2, "(aa?)?"}} {
		if got := regex_ast.Repeat(regex_ast.MustParse("a"), tc.min, tc.max).String(); got != tc.want {
			t.Errorf("Repeat(%d,%d): got %q want %q", tc.min, tc.max, got, tc.want)
		}
	}
}

func phase20Machines(t *testing.T, rules []nfa.Rule) (*nfa.NFA, *dfa.DFA, *dfa.DFA) {
	t.Helper()
	n := nfa.Build(rules)
	d, err := dfa.Build(n, dfa.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return n, d, d.Minimize()
}

func TestPhase20AutomataBoundariesAndRules(t *testing.T) {
	lit := func(b byte) *regex_ast.Node { return &regex_ast.Node{Kind: regex_ast.Lit, Lit: b} }
	cat := func(a, b *regex_ast.Node) *regex_ast.Node {
		return &regex_ast.Node{Kind: regex_ast.Cat, Kids: []*regex_ast.Node{a, b}}
	}
	a := lit('a')
	empty := &regex_ast.Node{Kind: regex_ast.Empty}
	bolA := cat(&regex_ast.Node{Kind: regex_ast.Bol}, a)
	aEol := cat(a, &regex_ast.Node{Kind: regex_ast.Eol})
	machine, det, min := phase20Machines(t, []nfa.Rule{{AST: a}, {AST: empty}, {AST: bolA}, {AST: aEol}, {IsEOF: true}})
	sim := nfa.NewSim(machine)
	for _, data := range []string{"", "a", "aa", "b", "ab"} {
		for _, bol := range []bool{false, true} {
			for _, eof := range []bool{false, true} {
				ne, nr, nok := sim.Longest([]byte(data), bol, eof)
				de, dr, dok := det.Longest([]byte(data), bol, eof)
				me, mr, mok := min.Longest([]byte(data), bol, eof)
				if ne != de || nr != dr || nok != dok || ne != me || nr != mr || nok != mok {
					t.Fatalf("Longest(%q,%v,%v): nfa=(%d,%d,%v) dfa=(%d,%d,%v) min=(%d,%d,%v)", data, bol, eof, ne, nr, nok, de, dr, dok, me, mr, mok)
				}
				ns, ne2, nr, nok := sim.Find([]byte(data), bol, eof)
				ds, de2, dr, dok := det.Find([]byte(data), bol, eof)
				ms, me2, mr, mok := min.Find([]byte(data), bol, eof)
				if ns != ds || ne2 != de2 || nr != dr || nok != dok || ns != ms || ne2 != me2 || nr != mr || nok != mok {
					t.Fatalf("Find(%q,%v,%v): nfa=(%d,%d,%d,%v) dfa=(%d,%d,%d,%v) min=(%d,%d,%d,%v)", data, bol, eof, ns, ne2, nr, nok, ds, de2, dr, dok, ms, me2, mr, mok)
				}
			}
		}
	}
	if end, rule, ok := sim.Longest([]byte("aa"), true, true); !ok || end != 1 || rule != 0 {
		t.Fatalf("longest/earliest rule: got (%d,%d,%v)", end, rule, ok)
	}
}

func TestPhase20SymbolSetsAndStateLimit(t *testing.T) {
	var set nfa.SymSet
	set.AddRange(0, 255)
	for b := 0; b < 256; b++ {
		if !set.Contains(b) {
			t.Fatalf("missing byte %d", b)
		}
	}
	set.Add(nfa.EOF)
	complement := set.Complement()
	if !complement.IsEmpty() {
		t.Fatal("complement of full alphabet is not empty")
	}
	machine := nfa.Build([]nfa.Rule{{AST: regex_ast.MustParse("a")}})
	if _, err := dfa.Build(machine, dfa.Options{MaxStates: 1}); !errors.Is(err, dfa.ErrTooManyStates) {
		t.Fatalf("MaxStates: got %v", err)
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dfa

import (
	"strings"
	"testing"

	"github.com/pschlump/pluto/nfa"
	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// simulate runs the DFA over input plus a final $EOF, returning
// (accepted rule, dead-end annotations fired). It models the runtime
// semantics: track the last accept; on a dead transition, if the dead
// input is EOF/EOL and the stuck state is annotated and not an accept
// state, the annotation fires; otherwise fall back to the last accept.
func simulate(d *DFA, input string) (rule int, fired *ErrAnnot) {
	state := d.Start
	lastRule, lastPos := -1, -1
	pos := 0
	note := func() {
		if d.States[state].Accept >= 0 {
			lastRule, lastPos = d.States[state].Accept, pos
		}
	}
	note()
	for {
		var sym int
		atEnd := pos >= len(input)
		if atEnd {
			sym = nfa.EOF
		} else {
			sym = int(input[pos])
		}
		next := d.States[state].Trans[d.ClassOf[sym]]
		if next >= 0 {
			state = next
			pos++
			note()
			continue
		}
		// Dead transition.
		st := d.States[state]
		var event string
		if atEnd {
			event = "$EOF"
		} else if input[pos] == '\n' {
			event = "$EOL"
		}
		if event != "" && st.Accept < 0 {
			for _, a := range st.Errors {
				if a.Event == event {
					return -1, &a
				}
			}
		}
		if lastRule >= 0 && lastPos == pos {
			return lastRule, nil // simplistic: only exact-length matches in tests
		}
		return -1, nil
	}
}

func build(t *testing.T, ruleErrs map[int][]ErrAnnot, pats ...string) (*DFA, *DFA) {
	t.Helper()
	var rules []nfa.Rule
	for _, p := range pats {
		if p == "$EOF" {
			rules = append(rules, nfa.Rule{IsEOF: true})
		} else {
			rules = append(rules, nfa.Rule{AST: regex_ast.MustParse(p)})
		}
	}
	d := FromNFA(nfa.Build(rules), ruleErrs)
	return d, d.Minimize()
}

// runBoth simulates on both the raw and minimized DFA.
func runBoth(t *testing.T, d, dm *DFA, input string, wantRule int) {
	t.Helper()
	for _, dd := range []*DFA{d, dm} {
		got, fired := simulate(dd, input)
		if fired != nil {
			t.Errorf("input %q: fired annotation %+v, want rule %d", input, *fired, wantRule)
			continue
		}
		if got != wantRule {
			t.Errorf("input %q: rule %d, want %d", input, got, wantRule)
		}
	}
}

func TestSubsetConstruction(t *testing.T) {
	d, dm := build(t, nil, "if", "[a-z][a-z0-9]*", "[0-9]+", "$EOF")
	runBoth(t, d, dm, "if", 0)
	runBoth(t, d, dm, "ifx", 1)
	runBoth(t, d, dm, "i", 1)
	runBoth(t, d, dm, "123", 2)
	runBoth(t, d, dm, "", 3)
}

func TestEarliestRuleTie(t *testing.T) {
	// Two rules matching the same string: earliest wins.
	d, dm := build(t, nil, "ab", "ab", "$EOF")
	runBoth(t, d, dm, "ab", 0)
}

func TestLongestMatch(t *testing.T) {
	d, dm := build(t, nil, "ab", "abc", "$EOF")
	runBoth(t, d, dm, "abc", 1)
	runBoth(t, d, dm, "ab", 0)
}

func TestMinimizeShrinks(t *testing.T) {
	d, dm := build(t, nil, "a|b", "[ab][ab]", "$EOF")
	if len(dm.States) > len(d.States) {
		t.Errorf("minimized has more states: %d > %d", len(dm.States), len(d.States))
	}
	runBoth(t, d, dm, "a", 0)
	runBoth(t, d, dm, "b", 0)
	runBoth(t, d, dm, "ab", 1)
	runBoth(t, d, dm, "aa", 1)
}

func TestMinimizePreservesAnnotations(t *testing.T) {
	errs := map[int][]ErrAnnot{
		0: {{Event: "$EOF", Code: "E_EOF_IN_STRING"}, {Event: "$EOL", Code: "E_EOL_IN_STRING"}},
	}
	// Note: the class excludes \n so the $EOL annotation can fire (a
	// plain [^"\\] class would match newlines — only '.' excludes them).
	d, dm := build(t, errs, `"([^"\\\n]|\\.)*"`, ".", "$EOF")
	// Unterminated string at EOF: error fires with the right code.
	for _, dd := range []*DFA{d, dm} {
		rule, fired := simulate(dd, `"abc`)
		if rule != -1 || fired == nil || fired.Code != "E_EOF_IN_STRING" {
			t.Errorf(`"abc: rule=%d fired=%+v`, rule, fired)
		}
		rule, fired = simulate(dd, "\"ab\nc")
		if rule != -1 || fired == nil || fired.Code != "E_EOL_IN_STRING" {
			t.Errorf("eol: rule=%d fired=%+v", rule, fired)
		}
		rule, _ = simulate(dd, `"ok"`)
		if rule != 0 {
			t.Errorf(`"ok": rule %d, want 0`, rule)
		}
		rule, _ = simulate(dd, "x")
		if rule != 1 {
			t.Errorf("x: rule %d, want 1", rule)
		}
	}
}

func TestNoSpuriousErrorAtStart(t *testing.T) {
	// At the start state no token bytes have been consumed: a dead end
	// there must not fire rule annotations.
	errs := map[int][]ErrAnnot{0: {{Event: "$EOL", Code: "E_X"}}}
	d, _ := build(t, errs, "ab", "$EOF")
	_, fired := simulate(d, "\n")
	if fired != nil {
		t.Errorf("spurious annotation at start state: %+v", fired)
	}
}

func TestClassCompression(t *testing.T) {
	d, _ := build(t, nil, "[a-z]+", "[0-9]+", "$EOF")
	// Classes should separate letters, digits, and everything else, plus
	// EOF: at least 4.
	if d.NClasses < 4 {
		t.Errorf("NClasses = %d, want >= 4", d.NClasses)
	}
	if d.ClassOf['a'] != d.ClassOf['z'] {
		t.Error("a and z in different classes")
	}
	if d.ClassOf['a'] == d.ClassOf['0'] {
		t.Error("a and 0 share a class")
	}
	if d.ClassOf[nfa.EOF] != d.EOFClass {
		t.Error("EOF not in EOF class")
	}
}

func TestDumpsWellFormed(t *testing.T) {
	d, dm := build(t, nil, "if", "$EOF")
	for _, s := range []string{d.Text(), dm.Text()} {
		if !strings.Contains(s, "accept(rule 0)") || !strings.Contains(s, "EOF class") {
			t.Errorf("text dump:\n%s", s)
		}
	}
	dot := dm.Dot("m")
	if !strings.HasPrefix(dot, "digraph m {") || !strings.HasSuffix(dot, "}\n") {
		t.Errorf("dot dump malformed:\n%s", dot)
	}
}

func TestLiveRulePositions(t *testing.T) {
	origin := srcpos.Pos{File: "t.lexie", Line: 9, Col: 1}
	ast, err := regex_ast.Parse("abc", origin)
	if err != nil {
		t.Fatal(err)
	}
	n := nfa.Build([]nfa.Rule{{AST: ast, Pos: origin}})
	d := FromNFA(n, nil)
	s := d.Start
	for _, c := range "ab" {
		s = d.States[s].Trans[d.ClassOf[c]]
	}
	st := d.States[s]
	if len(st.LiveRules) != 1 || st.LiveRules[0] != 0 {
		t.Fatalf("LiveRules = %v", st.LiveRules)
	}
	if p := st.LivePos[0]; p.File != "t.lexie" || p.Line != 9 || p.Col < 2 {
		t.Errorf("LivePos = %v", p)
	}
}

func TestBuildMaxStates(t *testing.T) {
	// (a|b)*a(a|b){12} needs 2^13 DFA states.
	ast := regex_ast.MustParse("(a|b)*a(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)(a|b)")
	n := nfa.Build([]nfa.Rule{{AST: ast}})
	if _, err := Build(n, Options{MaxStates: 100}); err == nil || !strings.Contains(err.Error(), "too many") {
		t.Errorf("err = %v", err)
	}
	if d, err := Build(n, Options{MaxStates: 10000}); err != nil || len(d.States) < 4096 {
		t.Errorf("states=%v err=%v", d, err)
	}
}

func TestRunMatchesNFASim(t *testing.T) {
	pats := []string{"if", "[a-z][a-z0-9]*", "[0-9]+", "(a|b)*abb"}
	var rules []nfa.Rule
	for _, p := range pats {
		rules = append(rules, nfa.Rule{AST: regex_ast.MustParse(p)})
	}
	n := nfa.Build(rules)
	d := FromNFA(n, nil)
	dm := d.Minimize()
	sim := nfa.NewSim(n)
	for _, in := range []string{"if", "ifx", "abb", "babb+", "42", "42x", "+", "", "aabbabb"} {
		e1, r1, ok1 := sim.Longest([]byte(in), true, true)
		for _, dd := range []*DFA{d, dm} {
			e2, r2, ok2 := dd.Longest([]byte(in), true, true)
			if e1 != e2 || r1 != r2 || ok1 != ok2 {
				t.Errorf("%q: sim=%d,%d,%v dfa=%d,%d,%v", in, e1, r1, ok1, e2, r2, ok2)
			}
		}
	}
}

func TestBOLStartAndContains(t *testing.T) {
	lit := func(c byte) *regex_ast.Node { return &regex_ast.Node{Kind: regex_ast.Lit, Lit: c} }
	ast := &regex_ast.Node{Kind: regex_ast.Cat, Kids: []*regex_ast.Node{{Kind: regex_ast.Bol}, lit('a')}}
	n := nfa.Build([]nfa.Rule{{AST: regex_ast.Unanchored(ast)}})
	d := FromNFA(n, nil).Minimize()
	if d.Start == d.StartBOL {
		t.Error("^ should yield distinct start states")
	}
	if _, ok := d.Contains([]byte("abc"), true, true); !ok {
		t.Error("^a should match abc at BOL")
	}
	if _, ok := d.Contains([]byte("bac"), true, true); ok {
		t.Error("^a must not match bac")
	}
	if s, e, _, ok := FromNFA(nfa.Build([]nfa.Rule{{AST: regex_ast.MustParse("b+")}}), nil).Find([]byte("aabbc"), true, true); !ok || s != 2 || e != 4 {
		t.Errorf("Find = %d,%d,%v", s, e, ok)
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package nfa

import (
	"strings"
	"testing"

	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// simulate runs the NFA over a byte string plus a final $EOF, returning
// the accepting rule index (lowest rule among accepts reachable after
// consuming everything) or -1. This is a test oracle for construction.
func simulate(n *NFA, input string) int {
	closure := func(set map[*State]bool) {
		stack := make([]*State, 0, len(set))
		for s := range set {
			stack = append(stack, s)
		}
		for len(stack) > 0 {
			s := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, e := range s.Eps {
				if !set[e] {
					set[e] = true
					stack = append(stack, e)
				}
			}
		}
	}
	cur := map[*State]bool{n.Start: true}
	closure(cur)
	step := func(sym int) {
		next := map[*State]bool{}
		for s := range cur {
			for _, tr := range s.Trans {
				if tr.Set.Contains(sym) {
					next[tr.To] = true
				}
			}
		}
		closure(next)
		cur = next
	}
	for i := 0; i < len(input); i++ {
		step(int(input[i]))
	}
	best := -1
	note := func() {
		for s := range cur {
			if s.Accept >= 0 && (best < 0 || s.Accept < best) {
				best = s.Accept
			}
		}
	}
	note() // accepts from consuming the bytes
	step(EOF)
	note() // $EOF rules
	return best
}

func buildFrom(t *testing.T, pats ...string) *NFA {
	t.Helper()
	var rules []Rule
	for _, p := range pats {
		if p == "$EOF" {
			rules = append(rules, Rule{IsEOF: true})
		} else {
			rules = append(rules, Rule{AST: regex_ast.MustParse(p)})
		}
	}
	return Build(rules)
}

func TestThompson(t *testing.T) {
	n := buildFrom(t, "if", "[a-z][a-z0-9]*", "[0-9]+", "$EOF")
	cases := []struct {
		input string
		want  int
	}{
		{"if", 0},
		{"i", 1},   // identifier, not keyword
		{"ifx", 1}, // longest prefix beyond keyword is identifier
		{"abc9", 1},
		{"42", 2},
		{"", 3}, // immediate $EOF
	}
	for _, tc := range cases {
		if got := simulate(n, tc.input); got != tc.want {
			t.Errorf("simulate(%q) = rule %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestOperators(t *testing.T) {
	n := buildFrom(t, "ab?c", "a(b|c)*d", `"([^"\\]|\\.)*"`)
	cases := []struct {
		input string
		want  int
	}{
		{"ac", 0},
		{"abc", 0},
		{"ad", 1},
		{"abcbcd", 1},
		{`"hi"`, 2},
		{`"a\"b"`, 2},
	}
	for _, tc := range cases {
		if got := simulate(n, tc.input); got != tc.want {
			t.Errorf("simulate(%q) = rule %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestDotExcludesNewline(t *testing.T) {
	n := buildFrom(t, ".+")
	if simulate(n, "ab") != 0 {
		t.Error("'.+' should match ab")
	}
	// '.' must not match '\n': "a\nb" can only match as far as "a".
	n2 := buildFrom(t, `.\n.`)
	if simulate(n2, "a\nb") != 0 {
		t.Error(`'.\n.' should match a\nb`)
	}
	n3 := buildFrom(t, "..") // two non-newline bytes
	if simulate(n3, "a\n") != -1 {
		t.Error("'..' must not match across newline")
	}
}

func TestEOFRuleOnlyAtEnd(t *testing.T) {
	n := buildFrom(t, "a", "$EOF")
	if simulate(n, "a") != 0 {
		t.Error("a should match rule 0")
	}
	if simulate(n, "") != 1 {
		t.Error("empty input should hit $EOF rule")
	}
	// "b" matches nothing: no accept.
	if simulate(n, "b") != -1 {
		t.Error("b should match nothing")
	}
}

func TestDumpsWellFormed(t *testing.T) {
	n := buildFrom(t, "if", "$EOF")
	txt := n.Text()
	if !strings.Contains(txt, "accept(rule 0)") || !strings.Contains(txt, "$EOF") {
		t.Errorf("text dump:\n%s", txt)
	}
	dot := n.Dot("test")
	if !strings.HasPrefix(dot, "digraph test {") || !strings.HasSuffix(dot, "}\n") {
		t.Errorf("dot dump malformed:\n%s", dot)
	}
	if !strings.Contains(dot, "doublecircle") {
		t.Errorf("dot dump missing accept marker:\n%s", dot)
	}
}

func TestSimLongestAndRule(t *testing.T) {
	n := buildFrom(t, "if", "[a-z][a-z0-9]*", "[0-9]+")
	sim := NewSim(n)
	cases := []struct {
		in        string
		end, rule int
		ok        bool
	}{
		{"if", 2, 0, true},   // tie: earliest rule wins
		{"ifx+", 3, 1, true}, // longest wins over earlier rule
		{"42a", 2, 2, true},
		{"+", -1, -1, false},
	}
	for _, tc := range cases {
		end, rule, ok := sim.Longest([]byte(tc.in), true, true)
		if ok != tc.ok || end != tc.end || rule != tc.rule {
			t.Errorf("Longest(%q) = %d,%d,%v want %d,%d,%v", tc.in, end, rule, ok, tc.end, tc.rule, tc.ok)
		}
	}
}

func parseAnchored(t *testing.T, pat string) *NFA {
	t.Helper()
	ast, err := regex_ast.Parse(pat, srcpos.Pos{})
	if err != nil {
		t.Fatal(err)
	}
	return Build([]Rule{{AST: ast}})
}

func TestSimAnchors(t *testing.T) {
	// Build ^ab$ by hand: Bol, Lit a, Lit b, Eol.
	lit := func(c byte) *regex_ast.Node { return &regex_ast.Node{Kind: regex_ast.Lit, Lit: c} }
	ast := &regex_ast.Node{Kind: regex_ast.Cat, Kids: []*regex_ast.Node{
		{Kind: regex_ast.Bol}, lit('a'), lit('b'), {Kind: regex_ast.Eol}}}
	sim := NewSim(Build([]Rule{{AST: ast}}))
	if _, ok := sim.Contains([]byte("ab"), true, true); ok {
		// Contains is anchored at position 0 here; this is the match.
	} else {
		t.Error("^ab$ should match ab")
	}
	if _, _, ok := sim.Longest([]byte("ab"), false, true); ok {
		t.Error("^ must not match when not at beginning")
	}
	if _, _, ok := sim.Longest([]byte("ab"), true, false); ok {
		t.Error("$ must not match without EOF")
	}
	if _, _, ok := sim.Longest([]byte("abc"), true, true); ok {
		t.Error("^ab$ must not match abc")
	}
}

func TestSimFindAndContains(t *testing.T) {
	sim := NewSim(parseAnchored(t, "b+"))
	s, e, _, ok := sim.Find([]byte("aabbbc"), true, true)
	if !ok || s != 2 || e != 5 {
		t.Errorf("Find = %d,%d,%v", s, e, ok)
	}
	un := regex_ast.Unanchored(regex_ast.MustParse("b+c"))
	sim2 := NewSim(Build([]Rule{{AST: un}}))
	if _, ok := sim2.Contains([]byte("aabbbc"), true, true); !ok {
		t.Error("Contains should find b+c")
	}
	if _, ok := sim2.Contains([]byte("aabbb"), true, true); ok {
		t.Error("Contains should not find b+c")
	}
}

func TestSimNoAllocs(t *testing.T) {
	sim := NewSim(parseAnchored(t, "(a|b)*abb"))
	data := []byte("ababababbabababb")
	if n := testing.AllocsPerRun(50, func() { sim.Longest(data, true, true) }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}

func TestStatePositions(t *testing.T) {
	origin := srcpos.Pos{File: "g.lexie", Line: 4, Col: 3}
	ast, err := regex_ast.Parse("ab", origin)
	if err != nil {
		t.Fatal(err)
	}
	n := Build([]Rule{{AST: ast, Pos: origin}})
	if n.RulePos(0) != origin || n.RulePos(9) != (srcpos.Pos{}) {
		t.Error("RulePos wrong")
	}
	found := false
	for _, st := range n.States {
		if st.Pos.Col == 4 && st.Pos.File == "g.lexie" {
			found = true // the 'b' literal
		}
	}
	if !found {
		t.Error("no state carries the position of 'b'")
	}
	if n.RuleOf[n.Start.ID] != -1 {
		t.Error("start state belongs to no rule")
	}
}

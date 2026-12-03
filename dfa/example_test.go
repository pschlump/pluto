/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dfa_test

import (
	"fmt"

	"github.com/pschlump/pluto/dfa"
	"github.com/pschlump/pluto/nfa"
	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

// The whole pipeline: parse two lexer rules (with their source
// positions), build one NFA, run it directly, then convert it to a
// minimized DFA and run that. Rule 0 beats rule 1 on a tie; the longest
// match wins otherwise.
func Example() {
	rules := []struct {
		pat  string
		line int
	}{{"if", 3}, {"[a-z][a-z0-9]*", 4}}
	var nrules []nfa.Rule
	for _, r := range rules {
		pos := srcpos.Pos{File: "demo.lexie", Line: r.line, Col: 1}
		ast, err := regex_ast.Parse(r.pat, pos)
		if err != nil {
			fmt.Println(err)
			return
		}
		nrules = append(nrules, nfa.Rule{AST: ast, Pos: pos})
	}
	n := nfa.Build(nrules)
	d := dfa.FromNFA(n, nil).Minimize()
	sim := nfa.NewSim(n)
	for _, in := range []string{"if", "iffy"} {
		e1, r1, _ := sim.Longest([]byte(in), true, true)
		e2, r2, _ := d.Longest([]byte(in), true, true)
		fmt.Printf("%s: nfa=(%d,rule %d) dfa=(%d,rule %d) rule defined at %v\n", in, e1, r1, e2, r2, n.RulePos(r2))
	}

	_, err := regex_ast.Parse("a(b", srcpos.Pos{File: "demo.lexie", Line: 7, Col: 10})
	fmt.Println(err)
	// Output:
	// if: nfa=(2,rule 0) dfa=(2,rule 0) rule defined at demo.lexie:3:1
	// iffy: nfa=(4,rule 1) dfa=(4,rule 1) rule defined at demo.lexie:4:1
	// demo.lexie:7:13: missing ')'
}

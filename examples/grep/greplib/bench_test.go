/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package greplib

import (
	"fmt"
	"strings"
	"testing"
)

// The benchmarks compare the two engines. See docs/nfa-vs-dfa.md for
// how to read them.

func benchMatcher(b *testing.B, pat string, eng Engine) *Matcher {
	b.Helper()
	ast, err := ParsePattern(pat, ERE, originFor(pat))
	if err != nil {
		b.Fatal(err)
	}
	m, err := NewMatcher([]*astNode{ast}, []pos{originFor(pat)}, eng)
	if err != nil {
		b.Fatal(err)
	}
	return m
}

var longLine = []byte(strings.Repeat("the quick brown fox jumps over the lazy dog ", 50))

// Steady state on a long input: the DFA does one table lookup per byte,
// the NFA does work proportional to the number of live states.
func BenchmarkScanLongLine(b *testing.B) {
	for _, pat := range []string{"lazy cat", "(quick|slow) (brown|red) (fox|wolf)s?[ ]+jumped", "[a-z]+ing [a-z]+ed"} {
		for _, eng := range []Engine{EngineNFA, EngineDFA} {
			m := benchMatcher(b, pat, eng)
			b.Run(fmt.Sprintf("%s/%s", m.Engine, pat), func(b *testing.B) {
				b.SetBytes(int64(len(longLine)))
				for i := 0; i < b.N; i++ {
					m.Contains(longLine)
				}
			})
		}
	}
}

// Start-up cost: compiling the automaton. A single short search never
// repays DFA construction.
func BenchmarkCompileAndSearchOnce(b *testing.B) {
	line := []byte("one short line of text")
	for _, eng := range []Engine{EngineNFA, EngineDFA} {
		name := map[Engine]string{EngineNFA: "nfa", EngineDFA: "dfa"}[eng]
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				m := benchMatcher(b, "(error|warn(ing)?): [a-z]+ [0-9]{3}", eng)
				m.Contains(line)
			}
		})
	}
}

// Pathological: (a|b)*a(a|b){n} has an NFA of O(n) states but a minimal
// DFA of 2^(n+1) states. The NFA runs it in O(n) per byte; the DFA
// cannot even be built for large n.
func BenchmarkPathological(b *testing.B) {
	input := []byte(strings.Repeat("ab", 500))
	for _, n := range []int{4, 8, 12} {
		pat := "(a|b)*a" + strings.Repeat("(a|b)", n) + "c"
		b.Run(fmt.Sprintf("n=%d/nfa", n), func(b *testing.B) {
			m := benchMatcher(b, pat, EngineNFA)
			for i := 0; i < b.N; i++ {
				m.Contains(input)
			}
		})
		b.Run(fmt.Sprintf("n=%d/dfa-build+run", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ast, _ := ParsePattern(pat, ERE, originFor(pat))
				m, err := NewMatcher([]*astNode{ast}, []pos{originFor(pat)}, EngineDFA)
				if err != nil {
					b.Skipf("DFA cannot be built: %v", err) // the point of the benchmark
				}
				m.Contains(input)
			}
		})
	}
}

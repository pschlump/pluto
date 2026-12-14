/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/dfa"
	"github.com/pschlump/pluto/nfa"
	"github.com/pschlump/pluto/regex_ast"
	"github.com/pschlump/pluto/srcpos"
)

var (
	p20Once   sync.Once
	p20Bin    string
	p20Prefix []string
	p20Err    error
)

const p20DriverOverride = "PLUTO_PHASE20_DRIVER"

func buildPhase20Driver(t *testing.T) (string, []string) {
	t.Helper()
	p20Once.Do(func() {
		if built := os.Getenv(p20DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p20Bin = dotnetBin
			p20Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p20Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p20-*")
		if err != nil {
			p20Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase20_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase20_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p20Err = fmt.Errorf("dafny build --target:cs phase20_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p20Bin = dotnetBin
		p20Prefix = []string{outBase + ".dll"}
	})
	if p20Err != nil {
		if _, ok := p20Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p20Err)
		}
		t.Fatal(p20Err)
	}
	return p20Bin, p20Prefix
}

func p20Run(t *testing.T, args ...string) string {
	t.Helper()
	bin, prefix := buildPhase20Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("phase20 driver %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

func p20Hex(s string) string {
	if s == "" {
		return "-"
	}
	return hex.EncodeToString([]byte(s))
}

func p20Lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func p20Render(n *regex_ast.Node) string {
	switch n.Kind {
	case regex_ast.Lit:
		return "L" + strconv.Itoa(int(n.Lit))
	case regex_ast.Class:
		var b strings.Builder
		b.WriteByte('C')
		if n.Negated {
			b.WriteByte('!')
		}
		for _, r := range n.Ranges {
			fmt.Fprintf(&b, "%d-%d", r[0], r[1])
		}
		return b.String()
	case regex_ast.Any:
		return "."
	case regex_ast.Cat:
		return "(" + p20Render(n.Kids[0]) + p20Render(n.Kids[1]) + ")"
	case regex_ast.Alt:
		return "(" + p20Render(n.Kids[0]) + "|" + p20Render(n.Kids[1]) + ")"
	case regex_ast.Star:
		return "*" + p20Render(n.Kids[0])
	case regex_ast.Plus:
		return "+" + p20Render(n.Kids[0])
	case regex_ast.Quest:
		return "?" + p20Render(n.Kids[0])
	case regex_ast.Empty:
		return "E"
	case regex_ast.Bol:
		return "^"
	case regex_ast.Eol:
		return "$"
	default:
		return "0"
	}
}

// p20Binary normalizes the parser's variadic Cat/Alt nodes to the model's
// left-associated binary nodes without changing their language.
func p20Binary(n *regex_ast.Node) *regex_ast.Node {
	if n.Kind != regex_ast.Cat && n.Kind != regex_ast.Alt {
		return n
	}
	out := p20Binary(n.Kids[0])
	for _, child := range n.Kids[1:] {
		out = &regex_ast.Node{Kind: n.Kind, Kids: []*regex_ast.Node{out, p20Binary(child)}}
	}
	return out
}

func TestPhase20ParserDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(2001))
	alphabet := []byte("abc01()[]|*+?\\^-. \t\n")
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 100)
		want := make([]string, 100)
		for i := range ops {
			buf := make([]byte, rng.Intn(13))
			for j := range buf {
				buf[j] = alphabet[rng.Intn(len(alphabet))]
			}
			pattern := string(buf)
			ops[i] = p20Hex(pattern)
			n, err := regex_ast.Parse(pattern, srcpos.Pos{})
			if err != nil {
				pos, ok := srcpos.PosOf(err)
				if !ok {
					t.Fatalf("parse error has no position: %q: %v", pattern, err)
				}
				want[i] = fmt.Sprintf("ERR %d", pos.Offset)
			} else {
				want[i] = "OK " + p20Render(p20Binary(n))
			}
		}
		got := p20Lines(p20Run(t, append([]string{"parse"}, ops...)...))
		if len(got) != len(want) {
			t.Fatalf("trial %d: got %d results, want %d", trial, len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("trial %d op %d pattern %q: got %q want %q", trial, i, ops[i], got[i], want[i])
			}
		}
	}
}

func p20AST(id int) *regex_ast.Node {
	lit := func(b byte) *regex_ast.Node { return &regex_ast.Node{Kind: regex_ast.Lit, Lit: b} }
	cat := func(a, b *regex_ast.Node) *regex_ast.Node {
		return &regex_ast.Node{Kind: regex_ast.Cat, Kids: []*regex_ast.Node{a, b}}
	}
	class := func(lo, hi byte, neg bool) *regex_ast.Node {
		return &regex_ast.Node{Kind: regex_ast.Class, Ranges: [][2]byte{{lo, hi}}, Negated: neg}
	}
	star := func(a *regex_ast.Node) *regex_ast.Node {
		return &regex_ast.Node{Kind: regex_ast.Star, Kids: []*regex_ast.Node{a}}
	}
	switch id {
	case 0:
		return lit('a')
	case 1:
		return cat(&regex_ast.Node{Kind: regex_ast.Bol}, lit('a'))
	case 2:
		return cat(lit('a'), &regex_ast.Node{Kind: regex_ast.Eol})
	case 3:
		return star(lit('a'))
	case 4:
		return &regex_ast.Node{Kind: regex_ast.Alt, Kids: []*regex_ast.Node{lit('a'), lit('b')}}
	case 5:
		return &regex_ast.Node{Kind: regex_ast.Any}
	case 6:
		return class('a', 'c', false)
	case 7:
		return class('a', 'c', true)
	case 8:
		return cat(star(class(0, 255, false)), lit('a'))
	case 9:
		return &regex_ast.Node{Kind: regex_ast.Plus, Kids: []*regex_ast.Node{{Kind: regex_ast.Alt, Kids: []*regex_ast.Node{lit('a'), lit('b')}}}}
	case 10:
		return &regex_ast.Node{Kind: regex_ast.Quest, Kids: []*regex_ast.Node{lit('a')}}
	case 11:
		return cat(lit('a'), cat(lit('b'), &regex_ast.Node{Kind: regex_ast.Eol}))
	case 12:
		return cat(&regex_ast.Node{Kind: regex_ast.Bol}, cat(lit('a'), &regex_ast.Node{Kind: regex_ast.Eol}))
	case 13:
		return cat(star(&regex_ast.Node{Kind: regex_ast.Any}), cat(lit('a'), &regex_ast.Node{Kind: regex_ast.Eol}))
	case 14:
		return &regex_ast.Node{Kind: regex_ast.Empty}
	default:
		return cat(&regex_ast.Node{Kind: regex_ast.Empty}, lit('a'))
	}
}

func TestPhase20AutomataDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(2002))
	for trial := 0; trial < 40; trial++ {
		var ops []string
		type matchCase struct {
			id       int
			data     string
			bol, eof bool
		}
		var cases []matchCase
		for id := 0; id < 16; id++ {
			for j := 0; j < 5; j++ {
				buf := make([]byte, rng.Intn(7))
				for k := range buf {
					if rng.Intn(6) == 0 {
						buf[k] = byte(rng.Intn(256))
					} else {
						buf[k] = byte('a' + rng.Intn(3))
					}
				}
				c := matchCase{id, string(buf), rng.Intn(2) == 0, rng.Intn(2) == 0}
				cases = append(cases, c)
				ops = append(ops, fmt.Sprintf("%d:%s:%d:%d", id, p20Hex(c.data), map[bool]int{false: 0, true: 1}[c.bol], map[bool]int{false: 0, true: 1}[c.eof]))
			}
		}
		got := p20Lines(p20Run(t, append([]string{"match"}, ops...)...))
		if len(got) != len(cases) {
			t.Fatalf("trial %d: got %d model results, want %d", trial, len(got), len(cases))
		}
		for i, c := range cases {
			machine := nfa.Build([]nfa.Rule{{AST: p20AST(c.id)}})
			sim := nfa.NewSim(machine)
			det, err := dfa.Build(machine, dfa.Options{})
			if err != nil {
				t.Fatalf("dfa build: %v", err)
			}
			min := det.Minimize()
			end, rule, ok := sim.Longest([]byte(c.data), c.bol, c.eof)
			de, dr, dok := det.Longest([]byte(c.data), c.bol, c.eof)
			me, mr, mok := min.Longest([]byte(c.data), c.bol, c.eof)
			if end != de || rule != dr || ok != dok || end != me || rule != mr || ok != mok {
				t.Fatalf("NFA/DFA mismatch id=%d data=%x bol=%v eof=%v: nfa=(%d,%d,%v) dfa=(%d,%d,%v) min=(%d,%d,%v)", c.id, c.data, c.bol, c.eof, end, rule, ok, de, dr, dok, me, mr, mok)
			}
			modelEnd, _ := strconv.Atoi(got[i])
			if modelEnd != end {
				t.Fatalf("model mismatch id=%d data=%x bol=%v eof=%v: got %d want %d", c.id, c.data, c.bol, c.eof, modelEnd, end)
			}
			if ok && rule != 0 {
				t.Fatalf("single-rule accept: got rule %d", rule)
			}
			nr, nok := sim.Contains([]byte(c.data), c.bol, c.eof)
			dfr, dfok := det.Contains([]byte(c.data), c.bol, c.eof)
			mir, miok := min.Contains([]byte(c.data), c.bol, c.eof)
			if nr != dfr || nok != dfok || nr != mir || nok != miok {
				t.Fatalf("Contains mismatch id=%d: nfa=(%d,%v) dfa=(%d,%v) min=(%d,%v)", c.id, nr, nok, dfr, dfok, mir, miok)
			}
		}
	}
}

func TestPhase20SourcePosDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(2003))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 50)
		want := make([]string, 50)
		for i := range ops {
			p := srcpos.Pos{Line: rng.Intn(8), Col: rng.Intn(8), Offset: rng.Intn(30)}
			data := make([]byte, rng.Intn(15))
			for j := range data {
				if rng.Intn(3) == 0 {
					data[j] = '\n'
				} else {
					data[j] = byte(rng.Intn(256))
				}
			}
			off := rng.Intn(len(data) + 8)
			ops[i] = fmt.Sprintf("%d:%d:%d:%d:%s", p.Line, p.Col, p.Offset, off, p20Hex(string(data)))
			a, w := p.Advance(string(data)), p.Within(string(data), off)
			want[i] = fmt.Sprintf("%d,%d,%d|%d,%d,%d", a.Line, a.Col, a.Offset, w.Line, w.Col, w.Offset)
		}
		got := p20Lines(p20Run(t, append([]string{"pos"}, ops...)...))
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("trial %d op %d: got %q want %q", trial, i, got[i], want[i])
			}
		}
	}
}

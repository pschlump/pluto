package regex_ast

import (
	"strings"
	"testing"

	"github.com/pschlump/pluto/srcpos"
)

func TestParseShapes(t *testing.T) {
	cases := []struct {
		src   string
		check func(n *Node) bool
		desc  string
	}{
		{"a", func(n *Node) bool { return n.Kind == Lit && n.Lit == 'a' }, "literal"},
		{".", func(n *Node) bool { return n.Kind == Any }, "any"},
		{"abc", func(n *Node) bool {
			return n.Kind == Cat && len(n.Kids) == 3 && n.Kids[0].Lit == 'a' && n.Kids[2].Lit == 'c'
		}, "concat"},
		{"a|b", func(n *Node) bool { return n.Kind == Alt && len(n.Kids) == 2 }, "alt"},
		{"a*", func(n *Node) bool { return n.Kind == Star && n.Kids[0].Kind == Lit }, "star"},
		{"a+", func(n *Node) bool { return n.Kind == Plus }, "plus"},
		{"a?", func(n *Node) bool { return n.Kind == Quest }, "quest"},
		{"(a|b)c", func(n *Node) bool {
			return n.Kind == Cat && n.Kids[0].Kind == Alt && n.Kids[1].Kind == Lit
		}, "group binds tighter than concat"},
		{"ab|cd*", func(n *Node) bool {
			return n.Kind == Alt && n.Kids[0].Kind == Cat &&
				n.Kids[1].Kind == Cat && n.Kids[1].Kids[1].Kind == Star
		}, "precedence: postfix > concat > alt"},
		{`\n\t\\`, func(n *Node) bool {
			return n.Kind == Cat && n.Kids[0].Lit == '\n' && n.Kids[1].Lit == '\t' && n.Kids[2].Lit == '\\'
		}, "escapes"},
		{`\:`, func(n *Node) bool { return n.Kind == Lit && n.Lit == ':' }, "escaped colon"},
		{"[abc]", func(n *Node) bool {
			return n.Kind == Class && !n.Negated && len(n.Ranges) == 3
		}, "class items"},
		{"[a-z]", func(n *Node) bool {
			return n.Kind == Class && len(n.Ranges) == 1 && n.Ranges[0] == [2]byte{'a', 'z'}
		}, "class range"},
		{"[^a-z]", func(n *Node) bool { return n.Kind == Class && n.Negated }, "negated class"},
		{"[]a]", func(n *Node) bool {
			return n.Kind == Class && len(n.Ranges) == 2 && n.Ranges[0] == [2]byte{']', ']'}
		}, "literal ] first"},
		{"[a-]", func(n *Node) bool {
			return n.Kind == Class && len(n.Ranges) == 2 && n.Ranges[1] == [2]byte{'-', '-'}
		}, "trailing dash literal"},
		{`[\]x]`, func(n *Node) bool {
			return n.Kind == Class && n.Ranges[0] == [2]byte{']', ']'}
		}, "escaped ] in class"},
	}
	for _, tc := range cases {
		n, err := Parse(tc.src, srcpos.Pos{})
		if err != nil {
			t.Errorf("%s (%s): parse error %v", tc.src, tc.desc, err)
			continue
		}
		if !tc.check(n) {
			t.Errorf("%s (%s): wrong AST: %+v", tc.src, tc.desc, n)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, src := range []string{
		"", "(", ")", "*a", "a|", "[", "[^]", "a b", "[z-a]", `a\`,
	} {
		if _, err := Parse(src, srcpos.Pos{}); err == nil {
			t.Errorf("%q: expected error", src)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	// Parse(String(Parse(x, srcpos.Pos{}))) must equal String(Parse(x, srcpos.Pos{})) — the printer
	// is stable even where it parenthesizes differently from the input.
	for _, src := range []string{
		"a", "abc", "a|b|c", "(a|b)c", "a*b+c?", "[a-z]", "[^a-zA-Z0-9_]",
		"[^\"\\\\]", ".", "(ab|cd)*e", `[a-f0-9]x`,
	} {
		n1, err := Parse(src, srcpos.Pos{})
		if err != nil {
			t.Errorf("%q: %v", src, err)
			continue
		}
		s1 := n1.String()
		n2, err := Parse(s1, srcpos.Pos{})
		if err != nil {
			t.Errorf("%q -> %q: reparse error %v", src, s1, err)
			continue
		}
		if s2 := n2.String(); s1 != s2 {
			t.Errorf("%q -> %q -> %q", src, s1, s2)
		}
	}
}

func TestEx01V2Pattern(t *testing.T) {
	// The C-string pattern from the notes must parse.
	n, err := Parse(`"([^"\\]|\\.)*"`, srcpos.Pos{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if n.Kind != Cat || len(n.Kids) != 3 {
		t.Fatalf("top = %v", n)
	}
	if n.Kids[0].Kind != Lit || n.Kids[0].Lit != '"' {
		t.Errorf("first kid = %+v", n.Kids[0])
	}
	star := n.Kids[1]
	if star.Kind != Star || star.Kids[0].Kind != Alt {
		t.Errorf("middle kid = %+v", star)
	}
	if !strings.Contains(n.String(), `"`) {
		t.Errorf("print = %s", n)
	}
}

func TestErrorPositionInFile(t *testing.T) {
	origin := srcpos.Pos{File: "x.lexie", Line: 7, Col: 5, Offset: 100}
	_, err := Parse("ab(c", origin)
	pos, ok := srcpos.PosOf(err)
	if !ok {
		t.Fatalf("no position in %v", err)
	}
	if pos.File != "x.lexie" || pos.Line != 7 || pos.Col != 9 {
		t.Errorf("pos = %v, want x.lexie:7:9", pos)
	}
	if got := err.Error(); got != "x.lexie:7:9: missing ')'" {
		t.Errorf("err = %q", got)
	}
}

func TestNodePositions(t *testing.T) {
	origin := srcpos.Pos{File: "f", Line: 3, Col: 10}
	n, err := Parse("ab*", origin)
	if err != nil {
		t.Fatal(err)
	}
	if n.Kids[0].Pos.Col != 10 || n.Kids[1].Pos.Col != 11 {
		t.Errorf("cols = %d, %d", n.Kids[0].Pos.Col, n.Kids[1].Pos.Col)
	}
}

func TestRepeatAndClone(t *testing.T) {
	a := &Node{Kind: Lit, Lit: 'a'}
	if got := Repeat(a, 2, 4).String(); got != "aa(aa?)?" {
		t.Errorf("repeat 2..4 = %s", got)
	}
	if got := Repeat(a, 2, -1).String(); got != "aaa*" {
		t.Errorf("repeat 2.. = %s", got)
	}
	if got := Repeat(a, 0, 0).Kind; got != Empty {
		t.Errorf("repeat 0 kind = %v", got)
	}
	c := Clone(Repeat(a, 1, -1))
	if c.String() != Repeat(a, 1, -1).String() {
		t.Errorf("clone differs")
	}
}

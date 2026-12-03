/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package greplib

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run executes Main with stdin text and returns stdout, stderr, status.
func run(t *testing.T, d Dialect, stdin string, args ...string) (string, string, int) {
	t.Helper()
	var out, errb bytes.Buffer
	rc := Main("grep", args, d, strings.NewReader(stdin), &out, &errb)
	return out.String(), errb.String(), rc
}

const sample = "hello world\nfoo bar\nHello again\nabab\nfoo123\n"

func TestBasicOptions(t *testing.T) {
	cases := []struct {
		name string
		d    Dialect
		args []string
		want string
		rc   int
	}{
		{"plain", BRE, []string{"foo"}, "foo bar\nfoo123\n", 0},
		{"no match", BRE, []string{"zzz"}, "", 1},
		{"ignore case", BRE, []string{"-i", "hello"}, "hello world\nHello again\n", 0},
		{"invert", BRE, []string{"-v", "o"}, "abab\n", 0},
		{"count", BRE, []string{"-c", "foo"}, "2\n", 0},
		{"numbers", BRE, []string{"-n", "foo"}, "2:foo bar\n5:foo123\n", 0},
		{"only", ERE, []string{"-o", "[0-9]+|ab"}, "ab\nab\n123\n", 0},
		{"whole line", ERE, []string{"-x", "(ab)+"}, "abab\n", 0},
		{"word", ERE, []string{"-w", "foo"}, "foo bar\n", 0},
		{"bre alt", BRE, []string{"foo\\|abab"}, "foo bar\nabab\nfoo123\n", 0},
		{"bre literal plus", BRE, []string{"a+"}, "", 1},
		{"ere plus", ERE, []string{"-c", "b+a"}, "2\n", 0},
		{"fixed dot", Fixed, []string{"o."}, "", 1},
		{"fixed", Fixed, []string{"o b"}, "foo bar\n", 0},
		{"anchors", ERE, []string{"^foo.*3$"}, "foo123\n", 0},
		{"counted", ERE, []string{"-x", "[a-z]{3} [a-z]{3}"}, "foo bar\n", 0},
		{"max count", BRE, []string{"-m1", "foo"}, "foo bar\n", 0},
		{"multi -e", BRE, []string{"-e", "abab", "-e", "again"}, "Hello again\nabab\n", 0},
		{"class", ERE, []string{"-c", "[[:digit:]]"}, "1\n", 0},
		{"quiet", BRE, []string{"-q", "foo"}, "", 0},
	}
	for _, c := range cases {
		for _, eng := range []string{"nfa", "dfa", "auto"} {
			out, errs, rc := run(t, c.d, sample, append([]string{"--engine=" + eng}, c.args...)...)
			if out != c.want || rc != c.rc {
				t.Errorf("%s/%s: out=%q rc=%d (stderr %q), want %q rc=%d", c.name, eng, out, rc, errs, c.want, c.rc)
			}
		}
	}
}

func TestContext(t *testing.T) {
	out, _, _ := run(t, BRE, sample, "-n", "-A1", "foo")
	if out != "2:foo bar\n3-Hello again\n--\n5:foo123\n" {
		t.Errorf("out = %q", out)
	}
	out, _, _ = run(t, BRE, sample, "-n", "-B1", "abab")
	if out != "3-Hello again\n4:abab\n" {
		t.Errorf("before = %q", out)
	}
}

func TestFilesAndRecursion(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("alpha\nbeta\n"), 0o644)
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "sub", "b.txt"), []byte("gamma\nalpha\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "bin.dat"), []byte("alpha\x00\n"), 0o644)
	out, _, rc := run(t, BRE, "", "-rl", "alpha", dir)
	if rc != 0 || !strings.Contains(out, "a.txt") || !strings.Contains(out, "b.txt") {
		t.Errorf("-rl: %q rc=%d", out, rc)
	}
	out, _, _ = run(t, BRE, "", "-L", "gamma", filepath.Join(dir, "a.txt"), filepath.Join(dir, "sub", "b.txt"))
	if out != filepath.Join(dir, "a.txt")+"\n" {
		t.Errorf("-L: %q", out)
	}
	out, _, _ = run(t, BRE, "", "alpha", filepath.Join(dir, "bin.dat"))
	if !strings.HasPrefix(out, "Binary file") {
		t.Errorf("binary: %q", out)
	}
	_, errs, rc := run(t, BRE, "", "x", filepath.Join(dir, "missing"))
	if rc != 2 || !strings.Contains(errs, "missing") {
		t.Errorf("missing: rc=%d %q", rc, errs)
	}
	out, _, _ = run(t, BRE, "", "-c", "alpha", filepath.Join(dir, "a.txt"), filepath.Join(dir, "sub", "b.txt"))
	if strings.Count(out, ":1\n") != 2 {
		t.Errorf("-c multi: %q", out)
	}
}

// TestPatternErrorsCarryFileLineCol is the point of the srcpos plumbing:
// an error inside a -f pattern file names that file, line and column.
func TestPatternErrorsCarryFileLineCol(t *testing.T) {
	dir := t.TempDir()
	pf := filepath.Join(dir, "pats.txt")
	os.WriteFile(pf, []byte("fine\nab(cd\nx[yz\n"), 0o644)
	_, errs, rc := run(t, ERE, "", "-f", pf, "-e", "a**(", "/dev/null")
	if rc != 2 {
		t.Fatalf("rc = %d", rc)
	}
	for _, want := range []string{pf + ":2:3: unmatched (", pf + ":3:2: unmatched [", "<-e argument 1>:1:4: unmatched ("} {
		if !strings.Contains(errs, want) {
			t.Errorf("stderr missing %q:\n%s", want, errs)
		}
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{{}, {"-Z", "x"}, {"-e"}, {"-m", "x", "p"}, {"--engine=foo", "p"}} {
		if _, _, rc := run(t, BRE, "", args...); rc != 2 {
			t.Errorf("%v: rc=%d, want 2", args, rc)
		}
	}
}

func TestUnsupportedFeaturesAreExplained(t *testing.T) {
	_, errs, rc := run(t, ERE, "x\n", "(a)\\1")
	if rc != 2 || !strings.Contains(errs, "back-references") {
		t.Errorf("rc=%d errs=%q", rc, errs)
	}
}

func TestDFAFallback(t *testing.T) {
	_, errs, _ := run(t, ERE, "abc\n", "--stats", "--engine=auto", "(a|b)*a(a|b){14}")
	if !strings.Contains(errs, "engine=nfa") {
		t.Errorf("expected NFA fallback: %q", errs)
	}
	_, errs, rc := run(t, ERE, "abc\n", "--engine=dfa", "(a|b)*a(a|b){14}")
	if rc != 2 || !strings.Contains(errs, "too large") {
		t.Errorf("forced DFA should fail: rc=%d %q", rc, errs)
	}
}

// TestEnginesAgree is a differential test: the NFA simulator and the
// minimized DFA must give identical answers on every pattern and line.
func TestEnginesAgree(t *testing.T) {
	pats := []string{"a", "ab*c", "(a|b)*abb", "^a.*z$", "[0-9]+", "x?y?z?", "(foo|foobar)+", "a{2,3}", "\\w+@\\w+", "^$", "b$", "(^a|b)c"}
	lines := []string{"", "a", "abc", "abb", "aabb", "az", "a--z", "123", "zzz", "foobarfoo", "aaaa", "me@host", "bc", "ac", "xx"}
	for _, p := range pats {
		ast, err := ParsePattern(p, ERE, originFor(p))
		if err != nil {
			t.Fatalf("%q: %v", p, err)
		}
		ast2, _ := ParsePattern(p, ERE, originFor(p))
		mn, err1 := NewMatcher([]*astNode{ast}, []pos{originFor(p)}, EngineNFA)
		md, err2 := NewMatcher([]*astNode{ast2}, []pos{originFor(p)}, EngineDFA)
		if err1 != nil || err2 != nil {
			t.Fatal(err1, err2)
		}
		for _, l := range lines {
			_, a := mn.Contains([]byte(l))
			_, b := md.Contains([]byte(l))
			s1, e1, _, f1 := mn.Find([]byte(l), 0)
			s2, e2, _, f2 := md.Find([]byte(l), 0)
			if a != b || f1 != f2 || s1 != s2 || e1 != e2 {
				t.Errorf("%q on %q: nfa=%v/%d-%d dfa=%v/%d-%d", p, l, a, s1, e1, b, s2, e2)
			}
		}
	}
}

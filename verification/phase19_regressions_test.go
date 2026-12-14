/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package verification

import (
	"sort"
	"strings"
	"testing"

	"github.com/pschlump/pluto/substring"
	"github.com/pschlump/pluto/suffix_array"
)

func phase19Strings(alphabet string, maximum int) []string {
	out := []string{""}
	var build func(string, int)
	build = func(prefix string, remaining int) {
		if remaining == 0 {
			return
		}
		for _, b := range []byte(alphabet) {
			next := prefix + string(b)
			out = append(out, next)
			build(next, remaining-1)
		}
	}
	build("", maximum)
	return out
}

func TestPhase19SubstringExhaustiveAndNil(t *testing.T) {
	for _, text := range phase19Strings("ab", 6) {
		for _, pattern := range phase19Strings("abc", 3) {
			want := strings.Index(text, pattern)
			for name, got := range map[string]int{
				"KMP":        substring.NewKMP(pattern).Search(text),
				"BoyerMoore": substring.NewBoyerMoore(pattern).Search(text),
				"RabinKarp":  substring.NewRabinKarp(pattern).Search(text),
			} {
				if got != want {
					t.Fatalf("%s(%q in %q)=%d, want %d", name, pattern, text, got, want)
				}
			}
		}
	}
	var kmp *substring.KMP
	var bm *substring.BoyerMoore
	var rk *substring.RabinKarp
	if kmp.Search("abc") != -1 || bm.Search("abc") != -1 || rk.Search("abc") != -1 {
		t.Fatal("nil searchers must return -1")
	}
	if kmp.Pattern() != "" || bm.Pattern() != "" || rk.Pattern() != "" {
		t.Fatal("nil searchers must report an empty pattern")
	}
	for _, text := range []string{"", "abc", "\x00\xff\x00"} {
		if substring.NewKMP("").Search(text) != 0 || substring.NewBoyerMoore("").Search(text) != 0 || substring.NewRabinKarp("").Search(text) != 0 {
			t.Fatalf("empty pattern must match at zero in %q", text)
		}
	}
}

func phase19LCP(a, b string) int {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return i
}

func TestPhase19SuffixArrayExhaustive(t *testing.T) {
	for _, text := range phase19Strings("abc", 6) {
		sa := suffix_array.NewSuffixArray(text)
		order := make([]int, len(text))
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return text[order[i]:] < text[order[j]:] })
		best := ""
		for rank, start := range order {
			gotStart, ok := sa.Index(rank)
			if !ok || gotStart != start {
				t.Fatalf("Index(%d) for %q=(%d,%v), want %d", rank, text, gotStart, ok, start)
			}
			if gotRank, ok := sa.Rank(start); !ok || gotRank != rank {
				t.Fatalf("Rank(%d) for %q=(%d,%v), want %d", start, text, gotRank, ok, rank)
			}
			wantLCP := 0
			if rank > 0 {
				wantLCP = phase19LCP(text[order[rank-1]:], text[start:])
				if wantLCP > len(best) {
					best = text[start : start+wantLCP]
				}
			}
			if got, ok := sa.LCP(rank); !ok || got != wantLCP {
				t.Fatalf("LCP(%d) for %q=(%d,%v), want %d", rank, text, got, ok, wantLCP)
			}
			if got, ok := sa.Select(rank); !ok || got != text[start:] {
				t.Fatalf("Select(%d) for %q=(%q,%v)", rank, text, got, ok)
			}
		}
		if got := sa.LongestRepeatedSubstring(); got != best {
			t.Fatalf("LongestRepeatedSubstring(%q)=%q, want %q", text, got, best)
		}
	}
	var nilSA *suffix_array.SuffixArray
	for _, sa := range []*suffix_array.SuffixArray{nilSA, {}, suffix_array.NewSuffixArray("")} {
		if sa.Len() != 0 || sa.LongestRepeatedSubstring() != "" {
			t.Fatal("nil and empty suffix arrays must be empty")
		}
		if _, ok := sa.Index(0); ok {
			t.Fatal("Index out of range succeeded")
		}
		if _, ok := sa.Select(0); ok {
			t.Fatal("Select out of range succeeded")
		}
		if _, ok := sa.LCP(0); ok {
			t.Fatal("LCP out of range succeeded")
		}
		if _, ok := sa.Rank(0); ok {
			t.Fatal("Rank out of range succeeded")
		}
	}
}

func TestPhase19LCSAndSeparatorExhaustion(t *testing.T) {
	for _, test := range []struct{ s, t, want string }{
		{"abcdef", "zzcdefzz", "cdef"},
		{"ababa", "babab", "abab"},
		{"abc", "xyz", ""},
		{"", "abc", ""},
		{"\x00\xff\x00", "x\xff\x00y", "\xff\x00"},
	} {
		if got, ok := suffix_array.LCS(test.s, test.t); !ok || got != test.want {
			t.Fatalf("LCS(%q,%q)=(%q,%v), want %q", test.s, test.t, got, ok, test.want)
		}
	}
	all := make([]byte, 256)
	for i := range all {
		all[i] = byte(i)
	}
	if got, ok := suffix_array.LCS(string(all), "abc"); ok || got != "" {
		t.Fatalf("LCS with every byte used=(%q,%v), want empty,false", got, ok)
	}
}

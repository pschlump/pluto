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

	"github.com/pschlump/pluto/substring"
	"github.com/pschlump/pluto/suffix_array"
)

var (
	p19Once   sync.Once
	p19Bin    string
	p19Prefix []string
	p19Err    error
)

const p19DriverOverride = "PLUTO_PHASE19_DRIVER"

func buildPhase19Driver(t *testing.T) (string, []string) {
	t.Helper()
	p19Once.Do(func() {
		if built := os.Getenv(p19DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p19Bin = dotnetBin
			p19Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p19Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p19-*")
		if err != nil {
			p19Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase19_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase19_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p19Err = fmt.Errorf("dafny build --target:cs phase19_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p19Bin = dotnetBin
		p19Prefix = []string{outBase + ".dll"}
	})
	if p19Err != nil {
		if _, ok := p19Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p19Err)
		}
		t.Fatal(p19Err)
	}
	return p19Bin, p19Prefix
}

func p19Run(t *testing.T, args ...string) string {
	t.Helper()
	bin, prefix := buildPhase19Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("phase19 driver %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

func p19Bytes(rng *rand.Rand, max int, binary bool) string {
	n := rng.Intn(max + 1)
	buf := make([]byte, n)
	for i := range buf {
		if binary && rng.Intn(7) == 0 {
			buf[i] = byte(rng.Intn(256))
		} else {
			buf[i] = byte('a' + rng.Intn(4))
		}
	}
	return string(buf)
}

func p19Hex(s string) string {
	if s == "" {
		return "-"
	}
	return hex.EncodeToString([]byte(s))
}

func p19Ints(xs []int) string {
	if len(xs) == 0 {
		return "-"
	}
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func TestPhase19SubstringDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(19001))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 100)
		expected := make([]string, 100)
		for i := range ops {
			text := p19Bytes(rng, 35, true)
			pattern := p19Bytes(rng, 9, true)
			if i%5 == 0 && len(text) > 0 {
				start := rng.Intn(len(text))
				length := rng.Intn(len(text)-start) + 1
				pattern = text[start : start+length]
			}
			ops[i] = p19Hex(pattern) + ":" + p19Hex(text)
			want := strings.Index(text, pattern)
			expected[i] = strconv.Itoa(want)
			for name, got := range map[string]int{
				"KMP":        substring.NewKMP(pattern).Search(text),
				"BoyerMoore": substring.NewBoyerMoore(pattern).Search(text),
				"RabinKarp":  substring.NewRabinKarp(pattern).Search(text),
			} {
				if got != want {
					t.Fatalf("trial %d op %d %s(%x in %x)=%d, want %d", trial, i, name, pattern, text, got, want)
				}
			}
		}
		got := p19Run(t, append([]string{"search"}, ops...)...)
		if got != strings.Join(expected, "\n") {
			t.Fatalf("trial %d substring mismatch\n%s", trial, p12FirstDiff(got, strings.Join(expected, "\n")))
		}
	}
}

func TestPhase19SuffixArrayDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(19002))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 5)
		expected := make([]string, 5)
		for i := range ops {
			text := p19Bytes(rng, 28, true)
			sa := suffix_array.NewSuffixArray(text)
			order := make([]int, sa.Len())
			lcp := make([]int, sa.Len())
			ranks := make([]int, sa.Len())
			for j := range order {
				var ok bool
				order[j], ok = sa.Index(j)
				if !ok {
					t.Fatalf("Index(%d) failed for length %d", j, sa.Len())
				}
				lcp[j], _ = sa.LCP(j)
				ranks[j], _ = sa.Rank(j)
			}
			ops[i] = p19Hex(text)
			expected[i] = p19Ints(order) + "|" + p19Ints(lcp) + "|" + p19Ints(ranks) + "|" + p19Hex(sa.LongestRepeatedSubstring())
		}
		want := strings.Join(expected, "\n")
		got := p19Run(t, append([]string{"suffix"}, ops...)...)
		if got != want {
			t.Fatalf("trial %d suffix mismatch\nops=%v\n%s", trial, ops, p12FirstDiff(got, want))
		}
	}
}

func TestPhase19LCSDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(19003))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 20)
		expected := make([]string, 20)
		for i := range ops {
			s := p19Bytes(rng, 18, false)
			tText := p19Bytes(rng, 18, false)
			got, ok := suffix_array.LCS(s, tText)
			if !ok {
				t.Fatalf("small-alphabet LCS unexpectedly lacked a separator")
			}
			ops[i] = p19Hex(s) + ":" + p19Hex(tText)
			expected[i] = p19Hex(got)
		}
		want := strings.Join(expected, "\n")
		got := p19Run(t, append([]string{"lcs"}, ops...)...)
		if got != want {
			t.Fatalf("trial %d LCS mismatch\n%s", trial, p12FirstDiff(got, want))
		}
	}
}

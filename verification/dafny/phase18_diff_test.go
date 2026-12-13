/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/patricia_trie"
	"github.com/pschlump/pluto/trie"
	"github.com/pschlump/pluto/tst"
)

var (
	p18Once   sync.Once
	p18Bin    string
	p18Prefix []string
	p18Err    error
)

const p18DriverOverride = "PLUTO_PHASE18_DRIVER"

func buildPhase18Driver(t *testing.T) (string, []string) {
	t.Helper()
	p18Once.Do(func() {
		if built := os.Getenv(p18DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p18Bin = dotnetBin
			p18Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p18Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p18-*")
		if err != nil {
			p18Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase18_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase18_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p18Err = fmt.Errorf("dafny build --target:cs phase18_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p18Bin = dotnetBin
		p18Prefix = []string{outBase + ".dll"}
	})
	if p18Err != nil {
		if _, ok := p18Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p18Err)
		}
		t.Fatal(p18Err)
	}
	return p18Bin, p18Prefix
}

func p18Run(t *testing.T, args ...string) string {
	t.Helper()
	bin, prefix := buildPhase18Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("phase18 driver %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

func p18Key(rng *rand.Rand, allowEmpty bool) string {
	n := rng.Intn(6)
	if !allowEmpty && n == 0 {
		n = 1
	}
	var b strings.Builder
	for range n {
		b.WriteByte(byte('a' + rng.Intn(4)))
	}
	return b.String()
}

func p18Get(value int, found bool) string {
	if !found {
		return "!"
	}
	return strconv.Itoa(value)
}

func p18Keys(keys []string) string {
	if len(keys) == 0 {
		return "-"
	}
	return strings.Join(keys, ",")
}

func p18Snapshot(length int, keys []string, search func(string) (int, bool)) string {
	entries := make([]string, len(keys))
	for i, key := range keys {
		value, found := search(key)
		if !found {
			panic("ordered key missing from search")
		}
		entries[i] = key + "=" + strconv.Itoa(value)
	}
	body := "-"
	if len(entries) > 0 {
		body = strings.Join(entries, ";")
	}
	return fmt.Sprintf("%d|%s", length, body)
}

func p18Check(t *testing.T, trial int, ops []string, got, expected string) {
	t.Helper()
	if got != expected {
		t.Fatalf("trial %d mismatch\nops=%v\n%s", trial, ops, p12FirstDiff(got, expected))
	}
}

func TestPhase18TrieDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(18001))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 80)
		for step := 0; step < 80; step++ {
			key := p18Key(rng, true)
			switch rng.Intn(10) {
			case 0, 1, 2:
				ops = append(ops, fmt.Sprintf("P:%s:%d", key, trial*100+step))
			case 3:
				ops = append(ops, "D:"+key)
			case 4:
				ops = append(ops, "G:"+key)
			case 5:
				ops = append(ops, "S:"+key)
			case 6, 7:
				ops = append(ops, "F:"+key)
			default:
				pattern := []byte(key)
				if len(pattern) == 0 {
					pattern = []byte(".")
				}
				pattern[rng.Intn(len(pattern))] = '.'
				ops = append(ops, "W:"+string(pattern))
			}
		}
		got := p18Run(t, append([]string{"trie"}, ops...)...)
		tree := new(trie.Trie[int])
		var want strings.Builder
		for _, op := range ops {
			parts := strings.Split(op, ":")
			key := parts[1]
			result := "-"
			switch parts[0] {
			case "P":
				value, _ := strconv.Atoi(parts[2])
				tree.Insert(key, value)
			case "D":
				tree.Delete(key)
			case "G":
				result = p18Get(tree.Search(key))
			case "S":
				result = tree.LongestPrefixOf(key)
			case "F":
				result = p18Keys(tree.KeysWithPrefix(key))
			case "W":
				result = p18Keys(tree.KeysThatMatch(key))
			}
			want.WriteString(p18Snapshot(tree.Len(), tree.Keys(), tree.Search))
			want.WriteByte('|')
			want.WriteString(result)
			want.WriteByte('\n')
		}
		p18Check(t, trial, ops, got, strings.TrimSpace(want.String()))
	}
}

func TestPhase18TSTDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(18003))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 80)
		for step := 0; step < 80; step++ {
			key := p18Key(rng, false)
			switch rng.Intn(10) {
			case 0, 1, 2:
				ops = append(ops, fmt.Sprintf("P:%s:%d", key, trial*100+step))
			case 3:
				ops = append(ops, "D:"+key)
			case 4:
				ops = append(ops, "G:"+key)
			case 5:
				ops = append(ops, "S:"+key)
			case 6, 7:
				ops = append(ops, "F:"+key)
			default:
				pattern := []byte(key)
				pattern[rng.Intn(len(pattern))] = '.'
				ops = append(ops, "W:"+string(pattern))
			}
		}
		got := p18Run(t, append([]string{"tst"}, ops...)...)
		tree := new(tst.Tst[int])
		var want strings.Builder
		for _, op := range ops {
			parts := strings.Split(op, ":")
			key := parts[1]
			result := "-"
			switch parts[0] {
			case "P":
				value, _ := strconv.Atoi(parts[2])
				tree.Insert(key, value)
			case "D":
				tree.Delete(key)
			case "G":
				result = p18Get(tree.Search(key))
			case "S":
				result = tree.LongestPrefixOf(key)
			case "F":
				result = p18Keys(tree.KeysWithPrefix(key))
			case "W":
				result = p18Keys(tree.KeysThatMatch(key))
			}
			want.WriteString(p18Snapshot(tree.Len(), tree.Keys(), tree.Search))
			want.WriteByte('|')
			want.WriteString(result)
			want.WriteByte('\n')
		}
		p18Check(t, trial, ops, got, strings.TrimSpace(want.String()))
	}
}

var p18GlobPatterns = []string{
	"", "*", "**", "?", "a*", "*b", "a?c", "[ab]*", "[^a]*", "[a-c]??", "[c-a]*", "[", "[^", "[]", "\\*", "a\\", "*[ab]", "[a-b-c]",
}

func p18BitDir(key string, i int) int {
	s, o := i/9, i%9
	if s >= len(key) {
		return 0
	}
	if o == 0 {
		return 1
	}
	return int(key[s]>>(8-o)) & 1
}

func p18FirstDifference(a, b string) string {
	limit := 9*max(len(a), len(b)) + 1
	for i := 0; i < limit; i++ {
		if p18BitDir(a, i) != p18BitDir(b, i) {
			return strconv.Itoa(i)
		}
	}
	return "!"
}

func p18GlobMatch(pattern, key string) bool {
	tree := new(patricia_trie.PatriciaTrie[int])
	tree.Insert(key, 1)
	matched := false
	for range tree.KeysThatMatch(pattern) {
		matched = true
	}
	return matched
}

func TestPhase18PatriciaDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(18005))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 80)
		for step := 0; step < 80; step++ {
			key := p18Key(rng, true)
			switch rng.Intn(12) {
			case 0, 1, 2:
				ops = append(ops, fmt.Sprintf("P:%s:%d", key, trial*100+step))
			case 3:
				ops = append(ops, "D:"+key)
			case 4:
				ops = append(ops, "G:"+key)
			case 5:
				ops = append(ops, "S:"+key)
			case 6:
				ops = append(ops, "F:"+key)
			case 7, 8:
				ops = append(ops, "W:"+p18GlobPatterns[rng.Intn(len(p18GlobPatterns))])
			case 9:
				ops = append(ops, "M:"+p18GlobPatterns[rng.Intn(len(p18GlobPatterns))]+":"+key)
			default:
				ops = append(ops, "B:"+key+":"+p18Key(rng, true))
			}
		}
		got := p18Run(t, append([]string{"patricia"}, ops...)...)
		tree := new(patricia_trie.PatriciaTrie[int])
		var want strings.Builder
		for _, op := range ops {
			parts := strings.Split(op, ":")
			key := parts[1]
			result := "-"
			switch parts[0] {
			case "P":
				value, _ := strconv.Atoi(parts[2])
				tree.Insert(key, value)
			case "D":
				tree.Delete(key)
			case "G":
				result = p18Get(tree.Search(key))
			case "S":
				result, _, _ = tree.LongestPrefixOf(key)
			case "F":
				result = p18Keys(tree.KeysWithPrefix(key))
			case "W":
				var keys []string
				for matched, _ := range tree.KeysThatMatch(key) {
					keys = append(keys, matched)
				}
				result = p18Keys(keys)
			case "M":
				result = "0"
				if p18GlobMatch(key, parts[2]) {
					result = "1"
				}
			case "B":
				result = p18FirstDifference(key, parts[2])
			}
			want.WriteString(p18Snapshot(tree.Len(), tree.Keys(), tree.Search))
			want.WriteByte('|')
			want.WriteString(result)
			want.WriteByte('\n')
		}
		p18Check(t, trial, ops, got, strings.TrimSpace(want.String()))
	}
}

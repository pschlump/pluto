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
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/interval_tree"
	"github.com/pschlump/pluto/rb_tree"
)

var (
	p16Once   sync.Once
	p16Bin    string
	p16Prefix []string
	p16Err    error
)

const p16DriverOverride = "PLUTO_PHASE16_DRIVER"

func buildPhase16Driver(t *testing.T) (string, []string) {
	t.Helper()
	p16Once.Do(func() {
		if built := os.Getenv(p16DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p16Bin = dotnetBin
			p16Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p16Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p16-*")
		if err != nil {
			p16Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase16_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase16_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p16Err = fmt.Errorf("dafny build --target:cs phase16_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p16Bin = dotnetBin
		p16Prefix = []string{outBase + ".dll"}
	})
	if p16Err != nil {
		if _, ok := p16Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p16Err)
		}
		t.Fatal(p16Err)
	}
	return p16Bin, p16Prefix
}

func p16Run(t *testing.T, args ...string) string {
	t.Helper()
	bin, prefix := buildPhase16Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("phase16 driver %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

func p16Ints(values []int) string {
	if len(values) == 0 {
		return "-"
	}
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

func p16Get(value int, found bool) string {
	if !found {
		return "!"
	}
	return strconv.Itoa(value)
}

func p16RBSnapshot(tree *rb_tree.RbTree[int]) string {
	forward := tree.Slice()
	backward := make([]int, 0, tree.Len())
	for value := range tree.Backward() {
		backward = append(backward, value)
	}
	min, minOK := tree.FindMin()
	max, maxOK := tree.FindMax()
	return fmt.Sprintf("%d|%s|%s|%s,%s", tree.Len(), p16Ints(forward), p16Ints(backward),
		p16Get(min, minOK), p16Get(max, maxOK))
}

func TestPhase16RBTreeDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(16001))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 100)
		for step := 0; step < 100; step++ {
			op := "P"
			if rng.Intn(4) == 0 {
				op = "D"
			}
			ops = append(ops, fmt.Sprintf("%s:%d", op, rng.Intn(71)-35))
		}
		args := append([]string{"rb"}, ops...)
		got := p16Run(t, args...)
		tree := rb_tree.NewRbTree[int]()
		var want strings.Builder
		for _, op := range ops {
			key, _ := strconv.Atoi(op[2:])
			if op[0] == 'P' {
				tree.Insert(key)
			} else {
				tree.Delete(key)
			}
			_, found := tree.Search(key)
			pos := sort.SearchInts(tree.Slice(), key)
			if found != (pos < tree.Len() && tree.Slice()[pos] == key) {
				t.Fatalf("trial %d op %q: Search disagrees with ordered contents", trial, op)
			}
			want.WriteString(p16RBSnapshot(tree))
			want.WriteByte('\n')
		}
		expected := strings.TrimSpace(want.String())
		if got != expected {
			t.Fatalf("trial %d mismatch\nops=%v\n%s", trial, ops, p12FirstDiff(got, expected))
		}
	}
}

func p16EntryString(iv interval_tree.Interval[int], value int) string {
	return fmt.Sprintf("%d-%d=%d", iv.Lo, iv.Hi, value)
}

func p16Entries(entries []string) string {
	if len(entries) == 0 {
		return "-"
	}
	return strings.Join(entries, ",")
}

func p16All(tree *interval_tree.IntervalTree[int, int]) []string {
	var out []string
	for iv, value := range tree.All() {
		out = append(out, p16EntryString(iv, value))
	}
	return out
}

func p16Backward(tree *interval_tree.IntervalTree[int, int]) []string {
	var out []string
	for iv, value := range tree.Backward() {
		out = append(out, p16EntryString(iv, value))
	}
	return out
}

func p16Overlaps(tree *interval_tree.IntervalTree[int, int], query interval_tree.Interval[int]) []string {
	var out []string
	for iv, value := range tree.Overlaps(query) {
		out = append(out, p16EntryString(iv, value))
	}
	return out
}

func p16IntervalSnapshot(tree *interval_tree.IntervalTree[int, int], result []string) string {
	return fmt.Sprintf("%d|%s|%s|%s", tree.Len(), p16Entries(p16All(tree)),
		p16Entries(p16Backward(tree)), p16Entries(result))
}

func TestPhase16IntervalTreeDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(16003))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 90)
		for step := 0; step < 90; step++ {
			lo := rng.Intn(36)
			hi := lo + rng.Intn(16)
			switch rng.Intn(10) {
			case 0, 1, 2, 3, 4:
				ops = append(ops, fmt.Sprintf("P:%d:%d:%d", lo, hi, trial*100+step))
			case 5, 6:
				ops = append(ops, fmt.Sprintf("D:%d:%d", lo, hi))
			case 7, 8:
				ops = append(ops, fmt.Sprintf("Q:%d:%d", lo, hi))
			default:
				ops = append(ops, fmt.Sprintf("S:%d", lo))
			}
		}
		args := append([]string{"intervals"}, ops...)
		got := p16Run(t, args...)
		tree := interval_tree.NewIntervalTree[int, int]()
		var want strings.Builder
		for _, op := range ops {
			parts := strings.Split(op, ":")
			lo, _ := strconv.Atoi(parts[1])
			var result []string
			switch parts[0] {
			case "P":
				hi, _ := strconv.Atoi(parts[2])
				value, _ := strconv.Atoi(parts[3])
				tree.Insert(interval_tree.Interval[int]{Lo: lo, Hi: hi}, value)
			case "D":
				hi, _ := strconv.Atoi(parts[2])
				tree.Delete(interval_tree.Interval[int]{Lo: lo, Hi: hi})
			case "Q":
				hi, _ := strconv.Atoi(parts[2])
				query := interval_tree.Interval[int]{Lo: lo, Hi: hi}
				result = p16Overlaps(tree, query)
				_, _, anyFound := tree.AnyOverlap(query)
				if anyFound != (len(result) != 0) {
					t.Fatalf("trial %d op %q: AnyOverlap found=%v, exact matches=%d", trial, op, anyFound, len(result))
				}
				if foundIV, _, ok := tree.AnyOverlap(query); ok && (foundIV.Lo > query.Hi || query.Lo > foundIV.Hi) {
					t.Fatalf("trial %d op %q: AnyOverlap returned non-overlap %v", trial, op, foundIV)
				}
			case "S":
				point := lo
				for iv, value := range tree.Stab(point) {
					if iv.Lo > point || point > iv.Hi {
						t.Fatalf("trial %d op %q: Stab returned %v", trial, op, iv)
					}
					result = append(result, p16EntryString(iv, value))
				}
			}
			want.WriteString(p16IntervalSnapshot(tree, result))
			want.WriteByte('\n')
		}
		expected := strings.TrimSpace(want.String())
		if got != expected {
			t.Fatalf("trial %d mismatch\nops=%v\n%s", trial, ops, p12FirstDiff(got, expected))
		}
	}
}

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

	"github.com/pschlump/pluto/avl_tree"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/tree_set"
)

var (
	p15Once   sync.Once
	p15Bin    string
	p15Prefix []string
	p15Err    error
)

const p15DriverOverride = "PLUTO_PHASE15_DRIVER"

func buildPhase15Driver(t *testing.T) (string, []string) {
	t.Helper()
	p15Once.Do(func() {
		if built := os.Getenv(p15DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p15Bin = dotnetBin
			p15Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p15Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p15-*")
		if err != nil {
			p15Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase15_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase15_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p15Err = fmt.Errorf("dafny build --target:cs phase15_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p15Bin = dotnetBin
		p15Prefix = []string{outBase + ".dll"}
	})
	if p15Err != nil {
		if _, ok := p15Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p15Err)
		}
		t.Fatal(p15Err)
	}
	return p15Bin, p15Prefix
}

func p15Run(t *testing.T, args ...string) string {
	t.Helper()
	bin, prefix := buildPhase15Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("phase15 driver %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

func p15Ints(values []int) string {
	if len(values) == 0 {
		return "-"
	}
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

func p15Get(value int, found bool) string {
	if !found {
		return "!"
	}
	return strconv.Itoa(value)
}

type p15SetAdapter struct {
	upsert func(int)
	remove func(int)
	len    func() int
	slice  func() []int
	floor  func(int) (int, bool)
	ceil   func(int) (int, bool)
	index  func(int) (int, bool)
	range_ func(int, int) []int
}

func p15Set(variant int) p15SetAdapter {
	if variant == 0 {
		tree := avl_tree.NewAvlTree[int]()
		return p15SetAdapter{
			upsert: func(key int) { tree.Upsert(key) },
			remove: func(key int) { tree.Remove(key) },
			len:    tree.Len, slice: tree.Slice, floor: tree.Floor, ceil: tree.Ceil, index: tree.Index,
			range_: func(lo, hi int) []int {
				var out []int
				for value := range tree.RangeOf(ranges.Closed(lo, hi)) {
					out = append(out, value)
				}
				return out
			},
		}
	}
	set := tree_set.NewTreeSet[int]()
	return p15SetAdapter{
		upsert: func(key int) { set.Upsert(key) },
		remove: func(key int) { set.Remove(key) },
		len:    set.Len, slice: set.Slice, floor: set.Floor, ceil: set.Ceil, index: set.Index,
		range_: func(lo, hi int) []int {
			var out []int
			for value := range set.Range(lo, hi) {
				out = append(out, value)
			}
			return out
		},
	}
}

func p15Snapshot(set p15SetAdapter, key int) string {
	floor, floorOK := set.floor(key)
	ceil, ceilOK := set.ceil(key)
	index, indexOK := set.index(key)
	return fmt.Sprintf("%d|%s|%s,%s,%s|%s", set.len(), p15Ints(set.slice()),
		p15Get(floor, floorOK), p15Get(ceil, ceilOK), p15Get(index, indexOK), p15Ints(set.range_(key-2, key+2)))
}

func TestPhase15AVLAndTreeSetDiff(t *testing.T) {
	for variant := 0; variant < 2; variant++ {
		rng := rand.New(rand.NewSource(15001 + int64(variant)))
		for trial := 0; trial < 80; trial++ {
			ops := make([]string, 0, 90)
			for step := 0; step < 90; step++ {
				op := "P"
				if rng.Intn(4) == 0 {
					op = "D"
				}
				ops = append(ops, fmt.Sprintf("%s:%d", op, rng.Intn(61)-30))
			}
			args := append([]string{"map"}, ops...)
			got := p15Run(t, args...)
			set := p15Set(variant)
			var want strings.Builder
			for _, op := range ops {
				key, _ := strconv.Atoi(op[2:])
				if op[0] == 'P' {
					set.upsert(key)
				} else {
					set.remove(key)
				}
				want.WriteString(p15Snapshot(set, key))
				want.WriteByte('\n')
			}
			expected := strings.TrimSpace(want.String())
			if got != expected {
				t.Fatalf("variant %d trial %d mismatch\nops=%v\n%s", variant, trial, ops, p12FirstDiff(got, expected))
			}
		}
	}
}

func TestPhase15TreeSetAlgebraDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(15003))
	for trial := 0; trial < 160; trial++ {
		left := tree_set.NewTreeSet[int]()
		right := tree_set.NewTreeSet[int]()
		var leftValues, rightValues []int
		for i := 0; i < 45; i++ {
			leftValue, rightValue := rng.Intn(45)-22, rng.Intn(45)-22
			left.Insert(leftValue)
			right.Insert(rightValue)
			leftValues = append(leftValues, leftValue)
			rightValues = append(rightValues, rightValue)
		}
		got := p15Run(t, "sets", p15Ints(leftValues), p15Ints(rightValues))
		want := strings.Join([]string{
			p15Ints(tree_set.UnionOf(left, right).Slice()),
			p15Ints(tree_set.IntersectionOf(left, right).Slice()),
			p15Ints(tree_set.DifferenceOf(left, right).Slice()),
			p15Ints(tree_set.SymmetricDifferenceOf(left, right).Slice()),
		}, "|")
		if got != want {
			t.Fatalf("trial %d: got %q want %q", trial, got, want)
		}
	}
}

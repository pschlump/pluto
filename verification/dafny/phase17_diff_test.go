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

	"github.com/pschlump/pluto/b_tree"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/skip_list"
)

var (
	p17Once   sync.Once
	p17Bin    string
	p17Prefix []string
	p17Err    error
)

const p17DriverOverride = "PLUTO_PHASE17_DRIVER"

func buildPhase17Driver(t *testing.T) (string, []string) {
	t.Helper()
	p17Once.Do(func() {
		if built := os.Getenv(p17DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p17Bin = dotnetBin
			p17Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p17Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p17-*")
		if err != nil {
			p17Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase17_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase17_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p17Err = fmt.Errorf("dafny build --target:cs phase17_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p17Bin = dotnetBin
		p17Prefix = []string{outBase + ".dll"}
	})
	if p17Err != nil {
		if _, ok := p17Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p17Err)
		}
		t.Fatal(p17Err)
	}
	return p17Bin, p17Prefix
}

func p17Run(t *testing.T, args ...string) string {
	t.Helper()
	bin, prefix := buildPhase17Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("phase17 driver %v: %v\n%s", args, err, raw)
	}
	return strings.TrimSpace(string(raw))
}

func p17Ints(values []int) string {
	if len(values) == 0 {
		return "-"
	}
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ",")
}

func p17Get(value int, found bool) string {
	if !found {
		return "!"
	}
	return strconv.Itoa(value)
}

func p17BTreeSnapshot(tree *b_tree.BTree[int]) string {
	forward := tree.Slice()
	backward := make([]int, 0, tree.Len())
	for _, value := range tree.Backward() {
		backward = append(backward, value)
	}
	min, minOK := tree.FindMin()
	max, maxOK := tree.FindMax()
	return fmt.Sprintf("%d|%s|%s|%s,%s", tree.Len(), p17Ints(forward), p17Ints(backward),
		p17Get(min, minOK), p17Get(max, maxOK))
}

func TestPhase17BTreeDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(17001))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 100)
		for step := 0; step < 100; step++ {
			op := "P"
			if rng.Intn(4) == 0 {
				op = "D"
			}
			ops = append(ops, fmt.Sprintf("%s:%d", op, rng.Intn(81)-40))
		}
		got := p17Run(t, append([]string{"btree"}, ops...)...)
		tree := b_tree.NewBTree[int](3 + trial%6)
		var want strings.Builder
		for _, op := range ops {
			key, _ := strconv.Atoi(op[2:])
			if op[0] == 'P' {
				tree.Insert(key)
			} else {
				tree.Delete(key)
			}
			_, found := tree.Search(key)
			contents := tree.Slice()
			pos := sort.SearchInts(contents, key)
			if found != (pos < len(contents) && contents[pos] == key) {
				t.Fatalf("trial %d op %q: Search disagrees with ordered contents", trial, op)
			}
			want.WriteString(p17BTreeSnapshot(tree))
			want.WriteByte('\n')
		}
		expected := strings.TrimSpace(want.String())
		if got != expected {
			t.Fatalf("trial %d mismatch\nops=%v\n%s", trial, ops, p12FirstDiff(got, expected))
		}
	}
}

func p17SkipSnapshot(list *skip_list.SkipList[int], result string) string {
	var forward, backward []int
	for value := range list.All() {
		forward = append(forward, value)
	}
	for value := range list.Backward() {
		backward = append(backward, value)
	}
	min, minOK := list.FindMin()
	max, maxOK := list.FindMax()
	return fmt.Sprintf("%d|%s|%s|%s,%s|%s", list.Len(), p17Ints(forward), p17Ints(backward),
		p17Get(min, minOK), p17Get(max, maxOK), result)
}

func TestPhase17SkipListDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(17003))
	for trial := 0; trial < 80; trial++ {
		ops := make([]string, 0, 100)
		for step := 0; step < 100; step++ {
			key := rng.Intn(71) - 30
			switch rng.Intn(12) {
			case 0, 1:
				ops = append(ops, fmt.Sprintf("P:%d", key))
			case 2:
				ops = append(ops, fmt.Sprintf("D:%d", key))
			case 3:
				ops = append(ops, fmt.Sprintf("K:%d", key))
			case 4:
				ops = append(ops, fmt.Sprintf("A:%d", rng.Intn(14)-2))
			case 5:
				ops = append(ops, fmt.Sprintf("F:%d", key))
			case 6:
				ops = append(ops, fmt.Sprintf("C:%d", key))
			case 7:
				ops = append(ops, fmt.Sprintf("L:%d", key))
			case 8:
				ops = append(ops, fmt.Sprintf("H:%d", key))
			case 9:
				hi := key + rng.Intn(16)
				ops = append(ops, fmt.Sprintf("G:%d:%d", key, hi))
			case 10:
				hi := key + rng.Intn(12)
				ops = append(ops, fmt.Sprintf("X:%d:%d", key, hi))
			default:
				ops = append(ops, fmt.Sprintf("B:%d", rng.Intn(14)-2))
			}
		}
		got := p17Run(t, append([]string{"skip"}, ops...)...)
		list := skip_list.NewSkipList[int]()
		var want strings.Builder
		for _, op := range ops {
			parts := strings.Split(op, ":")
			key, _ := strconv.Atoi(parts[1])
			result := "-"
			switch parts[0] {
			case "P":
				list.Insert(key)
			case "D":
				list.Delete(key)
			case "K":
				rank, found := list.Rank(key)
				result = p17Get(rank, found)
			case "A":
				value, found := list.AtIndex(key)
				result = p17Get(value, found)
			case "F":
				value, found := list.Floor(key)
				result = p17Get(value, found)
			case "C":
				value, found := list.Ceil(key)
				result = p17Get(value, found)
			case "L":
				value, found := list.Lower(key)
				result = p17Get(value, found)
			case "H":
				value, found := list.Higher(key)
				result = p17Get(value, found)
			case "G":
				hi, _ := strconv.Atoi(parts[2])
				var values []int
				contents := list.Slice()
				for rank, value := range list.RangeOf(ranges.Closed(key, hi)) {
					if rank != sort.SearchInts(contents, value) {
						t.Fatalf("trial %d op %q: RangeOf rank %d does not match contents", trial, op, rank)
					}
					values = append(values, value)
				}
				if list.CountRange(key, hi) != len(values) {
					t.Fatalf("trial %d op %q: CountRange disagrees with RangeOf", trial, op)
				}
				result = p17Ints(values)
			case "X":
				hi, _ := strconv.Atoi(parts[2])
				list.DeleteRange(key, hi)
			case "B":
				list.DeleteByRank(key, key)
			}
			want.WriteString(p17SkipSnapshot(list, result))
			want.WriteByte('\n')
		}
		expected := strings.TrimSpace(want.String())
		if got != expected {
			t.Fatalf("trial %d mismatch\nops=%v\n%s", trial, ops, p12FirstDiff(got, expected))
		}
	}
}

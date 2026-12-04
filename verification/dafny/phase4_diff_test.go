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
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/heap_sort"
	"github.com/pschlump/pluto/multiway_merge"
	"github.com/pschlump/pluto/ordering"
	"github.com/pschlump/pluto/quick_sort"
	"github.com/pschlump/pluto/string_sort"
)

var (
	p4Once   sync.Once
	p4Bin    string
	p4Prefix []string
	p4Err    error
)

func buildPhase4Driver(t *testing.T) (string, []string) {
	t.Helper()
	p4Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p4Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p4-*")
		if err != nil {
			p4Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase4_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase4_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p4Err = fmt.Errorf("dafny build --target:cs phase4_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p4Bin = dotnetBin
			p4Prefix = []string{outBase + ".dll"}
			return
		}
		p4Bin = outBase
	})
	if p4Err != nil {
		if _, ok := p4Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p4Err)
		}
		t.Fatal(p4Err)
	}
	return p4Bin, p4Prefix
}

func TestQuickSortDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase4Driver(t)
	rng := rand.New(rand.NewSource(42))

	cases := [][]int{
		{},
		{7},
		{2, 1},
		{5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5},
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
		{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
	}
	for _, n := range []int{11, 12, 13, 25, 64, 120} {
		arr := make([]int, n)
		for i := range arr {
			arr[i] = rng.Intn(10) - 5
		}
		cases = append(cases, arr)
	}

	for ci, input := range cases {
		goCopy := slices.Clone(input)
		quick_sort.Sort(goCopy)
		args := []string{"qs"}
		for _, v := range input {
			args = append(args, strconv.Itoa(v))
		}
		if got, want := formatInts(goCopy), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("quick_sort case %d mismatch:\n  Go:    %s\n  Dafny: %s", ci, got, want)
		}
	}
}

func TestHeapSortDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase4Driver(t)
	rng := rand.New(rand.NewSource(42))

	for _, n := range []int{0, 1, 2, 3, 7, 16, 50, 90} {
		input := make([]int, n)
		for i := range input {
			input[i] = rng.Intn(40) - 20
		}
		for _, dir := range []string{"asc", "desc"} {
			hs := heap_sort.NewHeapSort[int]()
			hs.InsertArray(input)
			var goOut []int
			if dir == "asc" {
				goOut = hs.Sort()
			} else {
				goOut = hs.SortDown()
			}
			args := []string{"hs", dir}
			for _, v := range input {
				args = append(args, strconv.Itoa(v))
			}
			if got, want := formatInts(goOut), runDriver(t, bin, prefix, args); got != want {
				t.Fatalf("heap_sort(%s, n=%d) mismatch:\n  Go:    %s\n  Dafny: %s", dir, n, got, want)
			}
		}
	}
}

func TestMultiwayMergeDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase4Driver(t)
	type item struct {
		key int
		tag int
	}
	cmpItem := func(a, b item) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	}
	formatItems := func(xs []item) string {
		parts := make([]string, len(xs))
		for i, it := range xs {
			parts[i] = fmt.Sprintf("%d:%d", it.key, it.tag)
		}
		return strings.Join(parts, ",")
	}

	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 12; trial++ {
		k := rng.Intn(6)
		streams := make([][]item, k)
		args := []string{"mw", strconv.Itoa(k)}
		tag := 0
		for s := 0; s < k; s++ {
			m := rng.Intn(10)
			run := make([]item, m)
			cur := rng.Intn(4) - 2
			for j := 0; j < m; j++ {
				cur += rng.Intn(3) // non-decreasing with heavy cross-stream ties
				run[j] = item{key: cur, tag: tag}
				tag++
			}
			streams[s] = run
			args = append(args, strconv.Itoa(m))
			for _, it := range run {
				args = append(args, strconv.Itoa(it.key), strconv.Itoa(it.tag))
			}
		}
		got := formatItems(multiway_merge.MergeKFunc(cmpItem, streams...))
		want := runDriver(t, bin, prefix, args)
		if got != want {
			t.Fatalf("multiway_merge trial %d (k=%d) mismatch:\n  Go:    %s\n  Dafny: %s", trial, k, got, want)
		}
	}
}

func TestStringSortDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase4Driver(t)
	encHex := func(s string) string {
		if len(s) == 0 {
			return "-"
		}
		return hex.EncodeToString([]byte(s))
	}
	formatHexes := func(xs []string) string {
		parts := make([]string, len(xs))
		for i, s := range xs {
			parts[i] = encHex(s)
		}
		return strings.Join(parts, ",")
	}

	rng := rand.New(rand.NewSource(42))
	// 1. LSDSort (fixed width w=4, including binary bytes 0x00 and 0xff).
	for _, n := range []int{0, 1, 2, 16, 40} {
		const w = 4
		input := make([]string, n)
		for i := range input {
			b := make([]byte, w)
			for j := range b {
				switch rng.Intn(5) {
				case 0:
					b[j] = 0x00
				case 1:
					b[j] = 0xff
				default:
					b[j] = byte('a' + rng.Intn(4))
				}
			}
			input[i] = string(b)
		}
		goCopy := slices.Clone(input)
		string_sort.LSDSort(goCopy, w)
		args := []string{"lsd", strconv.Itoa(w)}
		for _, s := range input {
			args = append(args, encHex(s))
		}
		if got, want := formatHexes(goCopy), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("LSDSort n=%d mismatch:\n  Go:    %s\n  Dafny: %s", n, got, want)
		}
	}

	// 2. MSDSort & Quick3String (variable-length strings incl. empty, prefixes, > insertCutoff=15).
	for _, n := range []int{0, 1, 5, 16, 35, 60} {
		input := make([]string, n)
		for i := range input {
			l := rng.Intn(7)
			b := make([]byte, l)
			for j := range b {
				if rng.Intn(6) == 0 {
					b[j] = byte(rng.Intn(256))
				} else {
					b[j] = byte('a' + rng.Intn(3)) // shared prefixes
				}
			}
			input[i] = string(b)
		}
		for _, mode := range []string{"msd", "q3s"} {
			goCopy := slices.Clone(input)
			if mode == "msd" {
				string_sort.MSDSort(goCopy)
			} else {
				string_sort.Quick3String(goCopy)
			}
			args := []string{mode}
			for _, s := range input {
				args = append(args, encHex(s))
			}
			if got, want := formatHexes(goCopy), runDriver(t, bin, prefix, args); got != want {
				t.Fatalf("string_sort(%s, n=%d) mismatch:\n  Go:    %s\n  Dafny: %s", mode, n, got, want)
			}
		}
	}
}

func TestOrderingDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase4Driver(t)
	rng := rand.New(rand.NewSource(42))
	nat := ordering.Natural[int]()

	for _, n := range []int{0, 1, 5, 20, 60} {
		input := make([]int, n)
		for i := range input {
			input[i] = rng.Intn(30) - 15
		}
		for _, k := range []int{0, 1, 3, 10, 80} {
			gotLeast := formatInts(nat.LeastOf(slices.Values(input), k))
			argsLeast := []string{"least", strconv.Itoa(k)}
			for _, v := range input {
				argsLeast = append(argsLeast, strconv.Itoa(v))
			}
			if want := runDriver(t, bin, prefix, argsLeast); gotLeast != want {
				t.Fatalf("LeastOf(n=%d, k=%d): Go=%s != Dafny=%s", n, k, gotLeast, want)
			}

			gotGreat := formatInts(nat.GreatestOf(slices.Values(input), k))
			argsGreat := append([]string{"great"}, argsLeast[1:]...)
			if want := runDriver(t, bin, prefix, argsGreat); gotGreat != want {
				t.Fatalf("GreatestOf(n=%d, k=%d): Go=%s != Dafny=%s", n, k, gotGreat, want)
			}
		}
	}
}

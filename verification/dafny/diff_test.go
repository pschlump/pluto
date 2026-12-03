/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/heap"
	"github.com/pschlump/pluto/merge_sort"
	"github.com/pschlump/pluto/shell_sort"
	"github.com/pschlump/pluto/union_find"
)

var (
	driverOnce   sync.Once
	driverBin    string
	driverPrefix []string
	driverErr    error
	driverDir    string
)

func TestMain(m *testing.M) {
	code := m.Run()
	if driverDir != "" {
		_ = os.RemoveAll(driverDir)
	}
	os.Exit(code)
}

// buildDafnyDriver compiles verification/dafny/driver.dfy once per test binary
// (verification is run by `dafny verify`) using Dafny's default C# backend.
func buildDafnyDriver(t *testing.T) (string, []string) {
	t.Helper()
	driverOnce.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			driverErr = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-driver-*")
		if err != nil {
			driverErr = err
			return
		}
		driverDir = tmp
		outBase := filepath.Join(tmp, "driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			driverErr = fmt.Errorf("dafny build --target:cs failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			driverBin = dotnetBin
			driverPrefix = []string{outBase + ".dll"}
			return
		}
		driverBin = outBase
	})
	if driverErr != nil {
		if _, ok := driverErr.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", driverErr)
		}
		t.Fatal(driverErr)
	}
	return driverBin, driverPrefix
}

func runDriver(t *testing.T, bin string, prefix, args []string) string {
	t.Helper()
	all := append(append([]string(nil), prefix...), args...)
	cmd := exec.Command(bin, all...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("driver %v failed: %v\nstderr: %s", args, err, stderr.String())
	}
	return strings.TrimSpace(stdout.String())
}

func formatInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestShellSortDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildDafnyDriver(t)

	cases := [][]int{
		{},
		{42},
		{1, 2},
		{2, 1},
		{5, 5, 5, 5, 5},
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
		{-100, 0, 100, -100, 0, 100, -1, 1},
		{13, 4, 1, 40, 121, -40, 0, 13, 4, 1, -121, 7, 7, 3, 2, 1},
	}

	rng := rand.New(rand.NewSource(42))
	for _, size := range []int{3, 4, 13, 14, 40, 41, 100, 125} {
		for trial := 0; trial < 3; trial++ {
			arr := make([]int, size)
			for i := range arr {
				arr[i] = rng.Intn(50) - 25
			}
			cases = append(cases, arr)
		}
	}

	for ci, input := range cases {
		goCopy := append([]int(nil), input...)
		shell_sort.Sort(goCopy)
		goOut := formatInts(goCopy)

		args := make([]string, 0, len(input)+1)
		args = append(args, "shell")
		for _, v := range input {
			args = append(args, strconv.Itoa(v))
		}
		dafnyOut := runDriver(t, bin, prefix, args)

		if goOut != dafnyOut {
			t.Fatalf("case %d (len=%d): Go shell_sort=%q != Dafny=%q (input=%v)",
				ci, len(input), goOut, dafnyOut, input)
		}
	}
}

func TestHeapDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildDafnyDriver(t)

	rng := rand.New(rand.NewSource(42))
	h := heap.NewHeap[int]()
	args := []string{"heap"}
	var goTrace strings.Builder
	emit := func(line string) {
		goTrace.WriteString(line)
		goTrace.WriteByte('\n')
	}

	args = append(args, "K", "O", "D", "0", "D", "-1", "F", "0", "7", "S")
	v, ok := h.Peek()
	emit(fmt.Sprintf("K:%d:%d", v, boolInt(ok)))
	v, ok = h.Pop()
	emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
	v, ok = h.Delete(0)
	emit(fmt.Sprintf("D:%d:%d", v, boolInt(ok)))
	v, ok = h.Delete(-1)
	emit(fmt.Sprintf("D:%d:%d", v, boolInt(ok)))
	ok = h.Fix(0, 7)
	emit(fmt.Sprintf("F:%d", boolInt(ok)))
	emit("S:" + formatInts(h.Slice()))

	for step := 0; step < 300; step++ {
		switch r := rng.Intn(10); {
		case r < 4:
			x := rng.Intn(25) - 10
			h.Push(x)
			args = append(args, "P", strconv.Itoa(x))
		case r < 6:
			v, ok := h.Pop()
			args = append(args, "O")
			emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
		case r == 6:
			v, ok := h.Peek()
			args = append(args, "K")
			emit(fmt.Sprintf("K:%d:%d", v, boolInt(ok)))
		case r < 8:
			idx := rng.Intn(h.Len()+3) - 1
			v, ok := h.Delete(idx)
			args = append(args, "D", strconv.Itoa(idx))
			emit(fmt.Sprintf("D:%d:%d", v, boolInt(ok)))
		default:
			idx := rng.Intn(h.Len()+3) - 1
			nv := rng.Intn(25) - 10
			ok := h.Fix(idx, nv)
			args = append(args, "F", strconv.Itoa(idx), strconv.Itoa(nv))
			emit(fmt.Sprintf("F:%d", boolInt(ok)))
		}
		if step%10 == 0 || step == 299 {
			args = append(args, "S")
			emit("S:" + formatInts(h.Slice()))
		}
	}

	for h.Len() > 0 {
		v, ok := h.Pop()
		args = append(args, "O")
		emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
	}
	args = append(args, "O", "S")
	v, ok = h.Pop()
	emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
	emit("S:" + formatInts(h.Slice()))

	compareTraces(t, "heap", strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
}

func TestUnionFindDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildDafnyDriver(t)

	const n = 32
	rng := rand.New(rand.NewSource(42))
	uf := union_find.NewUnionFind(n)
	args := []string{"uf", strconv.Itoa(n)}
	var goTrace strings.Builder
	emit := func(line string) {
		goTrace.WriteString(line)
		goTrace.WriteByte('\n')
	}

	// Out-of-range checks at start.
	for _, pair := range [][2]int{{-1, 0}, {0, n}, {n, n + 1}} {
		p, q := pair[0], pair[1]
		args = append(args, "F", strconv.Itoa(p), "C", strconv.Itoa(p), strconv.Itoa(q), "U", strconv.Itoa(p), strconv.Itoa(q))
		r, ok := uf.Find(p)
		emit(fmt.Sprintf("F:%d:%d", r, boolInt(ok)))
		emit(fmt.Sprintf("C:%d", boolInt(uf.Connected(p, q))))
		emit(fmt.Sprintf("U:%d", boolInt(uf.Union(p, q))))
	}

	for step := 0; step < 300; step++ {
		switch r := rng.Intn(10); {
		case r < 4: // Union (including occasional out-of-range and self-unions)
			p := rng.Intn(n+2) - 1
			q := rng.Intn(n+2) - 1
			args = append(args, "U", strconv.Itoa(p), strconv.Itoa(q))
			emit(fmt.Sprintf("U:%d", boolInt(uf.Union(p, q))))
		case r < 7: // Connected
			p := rng.Intn(n+2) - 1
			q := rng.Intn(n+2) - 1
			args = append(args, "C", strconv.Itoa(p), strconv.Itoa(q))
			emit(fmt.Sprintf("C:%d", boolInt(uf.Connected(p, q))))
		case r < 9: // Find
			p := rng.Intn(n+2) - 1
			args = append(args, "F", strconv.Itoa(p))
			root, ok := uf.Find(p)
			emit(fmt.Sprintf("F:%d:%d", root, boolInt(ok)))
		default: // Count
			args = append(args, "N")
			emit(fmt.Sprintf("N:%d", uf.Count()))
		}
		if step%25 == 0 || step == 299 {
			args = append(args, "N", "S")
			emit(fmt.Sprintf("N:%d", uf.Count()))
			roots := make([]int, n)
			for j := 0; j < n; j++ {
				roots[j], _ = uf.Find(j)
			}
			emit("S:" + formatInts(roots))
		}
	}

	compareTraces(t, "union_find", strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
}

func TestMergeSortDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildDafnyDriver(t)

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

	// Small key range (0..4) guarantees heavy duplicate ties across both
	// insertionCutoff=7 and merge boundaries so any stability defect fails.
	rng := rand.New(rand.NewSource(42))
	sizes := []int{0, 1, 2, 3, 6, 7, 8, 9, 15, 16, 17, 31, 32, 33, 64, 80}
	for _, size := range sizes {
		src := make([]item, size)
		keys := make([]int, size)
		for i := 0; i < size; i++ {
			k := rng.Intn(5) - 2
			src[i] = item{key: k, tag: i}
			keys[i] = k
		}

		// Top-down stability check
		td := append([]item(nil), src...)
		merge_sort.SortFunc(td, cmpItem)
		argsTD := make([]string, 0, 1+2*size)
		argsTD = append(argsTD, "mergetd")
		for _, it := range src {
			argsTD = append(argsTD, strconv.Itoa(it.key), strconv.Itoa(it.tag))
		}
		dafnyTD := runDriver(t, bin, prefix, argsTD)
		if got := formatItems(td); got != dafnyTD {
			t.Fatalf("merge_sort top-down size=%d mismatch:\n  Go:    %s\n  Dafny: %s", size, got, dafnyTD)
		}

		// Bottom-up stability check
		bu := append([]item(nil), src...)
		merge_sort.SortBottomUpFunc(bu, cmpItem)
		argsBU := append([]string{"mergebu"}, argsTD[1:]...)
		dafnyBU := runDriver(t, bin, prefix, argsBU)
		if got := formatItems(bu); got != dafnyBU {
			t.Fatalf("merge_sort bottom-up size=%d mismatch:\n  Go:    %s\n  Dafny: %s", size, got, dafnyBU)
		}

		// Inversions count check
		goInv := merge_sort.Inversions(keys)
		argsInv := make([]string, 0, 1+size)
		argsInv = append(argsInv, "mergeinv")
		for _, k := range keys {
			argsInv = append(argsInv, strconv.Itoa(k))
		}
		dafnyInv := runDriver(t, bin, prefix, argsInv)
		if strconv.FormatInt(goInv, 10) != dafnyInv {
			t.Fatalf("merge_sort inversions size=%d: Go=%d != Dafny=%s", size, goInv, dafnyInv)
		}
	}
}

func compareTraces(t *testing.T, name, goOut, dafnyOut string) {
	t.Helper()
	if goOut == dafnyOut {
		return
	}
	gl := strings.Split(goOut, "\n")
	dl := strings.Split(dafnyOut, "\n")
	for i := 0; i < len(gl) && i < len(dl); i++ {
		if gl[i] != dl[i] {
			t.Fatalf("%s trace mismatch at line %d:\n  Go:    %s\n  Dafny: %s", name, i, gl[i], dl[i])
		}
	}
	t.Fatalf("%s trace length mismatch: Go=%d lines, Dafny=%d lines", name, len(gl), len(dl))
}

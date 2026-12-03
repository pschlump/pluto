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
	"testing"

	"github.com/pschlump/pluto/heap"
	"github.com/pschlump/pluto/shell_sort"
)

// buildDafnyDriver compiles verification/dafny/driver.dfy (with verification
// already checked by `dafny verify`) into a temporary executable so every test
// case runs quickly without repeating Dafny startup overhead.
func buildDafnyDriver(t *testing.T) (string, []string) {
	t.Helper()
	dafnyBin, err := exec.LookPath("dafny")
	if err != nil {
		t.Skipf("dafny not installed: %v", err)
	}
	tmp := t.TempDir()
	outBase := filepath.Join(tmp, "driver")
	// Build via Dafny's default C# backend (Dafny 4.11's --target:go emits
	// legacy GOPATH imports that fail under Go 1.27 module mode).
	cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "driver.dfy")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("dafny build --target:cs failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(outBase + ".dll"); err == nil {
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		return dotnetBin, []string{outBase + ".dll"}
	}
	return outBase, nil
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

func TestShellSortDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildDafnyDriver(t)

	// Edge cases, adversarial shapes, and fixed-seed randomized arrays.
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

	// Fixed-seed trace exercising Push, Pop, Peek, Delete (valid & out-of-range),
	// Fix (sift-down, sift-up, equal, and out-of-range), and full internal slice
	// snapshots at every checkpoint.
	rng := rand.New(rand.NewSource(42))
	h := heap.NewHeap[int]()
	var args []string
	args = append(args, "heap")
	var goTrace strings.Builder

	emit := func(line string) {
		goTrace.WriteString(line)
		goTrace.WriteByte('\n')
	}

	// Empty operations first.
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
		case r < 4: // Push (duplicates intentional via small range)
			x := rng.Intn(25) - 10
			h.Push(x)
			args = append(args, "P", strconv.Itoa(x))
		case r < 6: // Pop
			v, ok := h.Pop()
			args = append(args, "O")
			emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
		case r == 6: // Peek
			v, ok := h.Peek()
			args = append(args, "K")
			emit(fmt.Sprintf("K:%d:%d", v, boolInt(ok)))
		case r < 8: // Delete (including occasional out-of-bounds)
			idx := rng.Intn(h.Len()+3) - 1
			v, ok := h.Delete(idx)
			args = append(args, "D", strconv.Itoa(idx))
			emit(fmt.Sprintf("D:%d:%d", v, boolInt(ok)))
		default: // Fix (including occasional out-of-bounds)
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

	// Drain completely and compare every Pop.
	for h.Len() > 0 {
		v, ok := h.Pop()
		args = append(args, "O")
		emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
	}
	args = append(args, "O", "S")
	v, ok = h.Pop()
	emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
	emit("S:" + formatInts(h.Slice()))

	dafnyOut := runDriver(t, bin, prefix, args)
	goOut := strings.TrimSpace(goTrace.String())
	if goOut != dafnyOut {
		// Find first differing line for actionable diagnostics.
		gl := strings.Split(goOut, "\n")
		dl := strings.Split(dafnyOut, "\n")
		for i := 0; i < len(gl) && i < len(dl); i++ {
			if gl[i] != dl[i] {
				t.Fatalf("heap trace mismatch at output line %d:\n  Go:    %s\n  Dafny: %s", i, gl[i], dl[i])
			}
		}
		t.Fatalf("heap trace length mismatch: Go=%d lines, Dafny=%d lines", len(gl), len(dl))
	}
	_ = os.Getenv("PLUTO_VERIFY_VERBOSE")
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

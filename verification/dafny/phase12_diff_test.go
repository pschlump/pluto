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
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/multimap"
)

var (
	p12Once   sync.Once
	p12Bin    string
	p12Prefix []string
	p12Err    error
)

const p12DriverOverride = "PLUTO_PHASE12_DRIVER"

func buildPhase12Driver(t *testing.T) (string, []string) {
	t.Helper()
	p12Once.Do(func() {
		if built := os.Getenv(p12DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p12Bin = dotnetBin
			p12Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p12Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p12-*")
		if err != nil {
			p12Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase12_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase12_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p12Err = fmt.Errorf("dafny build --target:cs phase12_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p12Bin = dotnetBin
		p12Prefix = []string{outBase + ".dll"}
	})
	if p12Err != nil {
		if _, ok := p12Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p12Err)
		}
		t.Fatal(p12Err)
	}
	return p12Bin, p12Prefix
}

func p12RunMany(t *testing.T, runs [][]string) []string {
	t.Helper()
	bin, prefix := buildPhase12Driver(t)
	out := make([]string, len(runs))
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, args := range runs {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, args []string) {
			defer wg.Done()
			defer func() { <-sem }()
			full := append(append([]string{}, prefix...), args...)
			raw, err := exec.Command(bin, full...).CombinedOutput()
			if err != nil {
				out[i] = fmt.Sprintf("ERROR: %v: %s", err, raw)
				return
			}
			out[i] = strings.TrimSpace(string(raw))
		}(i, args)
	}
	wg.Wait()
	return out
}

type p12Multi interface {
	Put(int, int) bool
	PutAll(int, []int) int
	Get(int) ([]int, bool)
	Remove(int, int) bool
	RemoveAll(int) []int
	ReplaceValues(int, []int) []int
	Len() int
	KeyLen() int
	Clear()
	EntriesSlice() []multimap.Association[int, int]
}

func p12New(variant int) p12Multi {
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	compare := func(a, b int) int { return a - b }
	switch variant {
	case 0:
		return multimap.NewListMultimapFunc(eq, hash, eq)
	case 1:
		return multimap.NewSetMultimapFunc(eq, hash, eq, hash)
	case 2:
		return multimap.NewSortedSetMultimapFunc(eq, hash, compare)
	case 3:
		return multimap.NewLinkedListMultimapFunc(eq, hash, eq)
	default:
		return multimap.NewLinkedHashMultimapFunc(eq, hash, eq, hash)
	}
}

func p12Values(xs []int) string {
	if len(xs) == 0 {
		return "-"
	}
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = fmt.Sprint(x)
	}
	return strings.Join(parts, ",")
}

func p12Snapshot(m p12Multi, variant int) string {
	entries := m.EntriesSlice()
	linked := variant >= 3
	if !linked {
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].Key != entries[j].Key {
				return entries[i].Key < entries[j].Key
			}
			return entries[i].Value < entries[j].Value
		})
	}
	parts := make([]string, len(entries))
	for i, e := range entries {
		parts[i] = fmt.Sprintf("%d:%d", e.Key, e.Value)
	}
	entryText := "-"
	if len(parts) != 0 {
		entryText = strings.Join(parts, ",")
	}
	values := make([]string, 3)
	for key := 0; key < 3; key++ {
		xs, _ := m.Get(key)
		if variant == 1 || variant == 2 {
			sort.Ints(xs)
		}
		values[key] = p12Values(xs)
	}
	return entryText + "|" + strings.Join(values, "|")
}

func TestPhase12MultiMapDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(12001))
	type trace struct {
		variant int
		ops     []string
	}
	traces := make([]trace, 0, 300)
	for variant := 0; variant < 5; variant++ {
		for trial := 0; trial < 60; trial++ {
			ops := make([]string, 0, 70)
			for step := 0; step < 70; step++ {
				k, v := rng.Intn(3), rng.Intn(5)-2
				switch rng.Intn(12) {
				case 0, 1, 2, 3, 4:
					ops = append(ops, fmt.Sprintf("P:%d:%d", k, v))
				case 5, 6:
					ops = append(ops, fmt.Sprintf("U:%d:%d:%d", k, v, rng.Intn(5)-2))
				case 7, 8:
					ops = append(ops, fmt.Sprintf("R:%d:%d", k, v))
				case 9:
					ops = append(ops, fmt.Sprintf("X:%d", k))
				case 10:
					ops = append(ops, fmt.Sprintf("V:%d:%d:%d", k, v, rng.Intn(5)-2))
				default:
					ops = append(ops, "C")
				}
			}
			traces = append(traces, trace{variant: variant, ops: ops})
		}
	}
	runs := make([][]string, len(traces))
	for i, tr := range traces {
		unique, linked := 0, 0
		if tr.variant == 1 || tr.variant == 2 || tr.variant == 4 {
			unique = 1
		}
		if tr.variant >= 3 {
			linked = 1
		}
		runs[i] = []string{"multimap", fmt.Sprint(unique), fmt.Sprint(linked)}
		runs[i] = append(runs[i], tr.ops...)
	}
	outs := p12RunMany(t, runs)
	for i, tr := range traces {
		m := p12New(tr.variant)
		var want strings.Builder
		for _, op := range tr.ops {
			parts := strings.Split(op, ":")
			var k, v, w int
			if len(parts) > 1 {
				fmt.Sscan(parts[1], &k)
			}
			if len(parts) > 2 {
				fmt.Sscan(parts[2], &v)
			}
			if len(parts) > 3 {
				fmt.Sscan(parts[3], &w)
			}
			switch parts[0] {
			case "P":
				m.Put(k, v)
				want.WriteString("+|")
			case "U":
				m.PutAll(k, []int{v, w})
				want.WriteString("+|")
			case "R":
				m.Remove(k, v)
			case "X":
				m.RemoveAll(k)
			case "V":
				m.ReplaceValues(k, []int{v, w})
				want.WriteString("+|")
			case "C":
				m.Clear()
			}
			want.WriteString(p12Snapshot(m, tr.variant))
			want.WriteByte('\n')
		}
		got := strings.TrimSpace(outs[i])
		expected := strings.TrimSpace(want.String())
		if got != expected {
			t.Fatalf("variant %d trace %d mismatch\nops: %v\nfirst differing output:\n%s", tr.variant, i, tr.ops, p12FirstDiff(got, expected))
		}
	}
}

func p12FirstDiff(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) && i < len(w); i++ {
		if g[i] != w[i] {
			return fmt.Sprintf("step %d\ndafny: %s\ngo:    %s", i, g[i], w[i])
		}
	}
	return fmt.Sprintf("lengths differ: dafny=%d go=%d", len(g), len(w))
}

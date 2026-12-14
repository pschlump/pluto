/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/bimap"
	"github.com/pschlump/pluto/linked_hash_map"
	"github.com/pschlump/pluto/multiset"
)

var (
	p11Once   sync.Once
	p11Bin    string
	p11Prefix []string
	p11Err    error
)

const p11DriverOverride = "PLUTO_PHASE11_DRIVER"

func buildPhase11Driver(t *testing.T) (string, []string) {
	t.Helper()
	p11Once.Do(func() {
		if built := os.Getenv(p11DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p11Bin = dotnetBin
			p11Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p11Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p11-*")
		if err != nil {
			p11Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase11_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase11_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p11Err = fmt.Errorf("dafny build --target:cs phase11_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p11Bin = dotnetBin
		p11Prefix = []string{outBase + ".dll"}
	})
	if p11Err != nil {
		if _, ok := p11Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p11Err)
		}
		t.Fatal(p11Err)
	}
	return p11Bin, p11Prefix
}

func p11RunMany(t *testing.T, runs [][]string) []string {
	t.Helper()
	bin, prefix := buildPhase11Driver(t)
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

func p11Catch(fn func() string) (out string) {
	defer func() {
		if recover() != nil {
			out = "!"
		}
	}()
	return fn()
}

func p11BiSnap(m *bimap.HashBiMap[int, int]) string {
	forward := append([]bimap.Association[int, int](nil), m.EntriesSlice()...)
	sort.Slice(forward, func(i, j int) bool { return forward[i].Key < forward[j].Key })
	inverse := append([]bimap.Association[int, int](nil), m.Inverse().EntriesSlice()...)
	sort.Slice(inverse, func(i, j int) bool { return inverse[i].Key < inverse[j].Key })
	format := func(xs []bimap.Association[int, int]) string {
		if len(xs) == 0 {
			return "-"
		}
		parts := make([]string, len(xs))
		for i, x := range xs {
			parts[i] = strconv.Itoa(x.Key) + "=" + strconv.Itoa(x.Value)
		}
		return strings.Join(parts, ",")
	}
	return format(forward) + "|" + format(inverse)
}

func p11GoBiMap(ops []string) string {
	m := bimap.NewHashBiMap[int, int]()
	var lines []string
	for _, op := range ops {
		p := strings.Split(op, ":")
		switch p[0] {
		case "P":
			k, _ := strconv.Atoi(p[1])
			v, _ := strconv.Atoi(p[2])
			before := p11BiSnap(m)
			err := m.Put(k, v)
			status := "A"
			if err != nil {
				status = "C"
			} else if before == p11BiSnap(m) {
				status = "N"
			}
			lines = append(lines, status+"|"+p11BiSnap(m))
		case "F":
			k, _ := strconv.Atoi(p[1])
			v, _ := strconv.Atoi(p[2])
			m.ForcePut(k, v)
			lines = append(lines, p11BiSnap(m))
		case "D":
			k, _ := strconv.Atoi(p[1])
			m.DeleteKey(k)
			lines = append(lines, p11BiSnap(m))
		case "E":
			v, _ := strconv.Atoi(p[1])
			m.DeleteValue(v)
			lines = append(lines, p11BiSnap(m))
		case "C":
			m.Clear()
			lines = append(lines, "-")
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func p11GoLinked(ops []string, custom bool) string {
	var m *linked_hash_map.Map[int, int]
	if custom {
		m = linked_hash_map.NewFunc[int, int](func(a, b int) bool { return a == b }, func(a int) uint64 { return uint64(a) })
	} else {
		m = linked_hash_map.New[int, int]()
	}
	var lines []string
	for _, op := range ops {
		p := strings.Split(op, ":")
		switch p[0] {
		case "P":
			k, _ := strconv.Atoi(p[1])
			v, _ := strconv.Atoi(p[2])
			m.Put(k, v)
		case "D":
			k, _ := strconv.Atoi(p[1])
			m.Delete(k)
		case "C":
			m.Clear()
			lines = append(lines, "-")
			continue
		}
		entries := m.EntriesSlice()
		if len(entries) == 0 {
			lines = append(lines, "-")
			continue
		}
		parts := make([]string, len(entries))
		for i, x := range entries {
			parts[i] = strconv.Itoa(x.Key) + "=" + strconv.Itoa(x.Value)
		}
		lines = append(lines, strings.Join(parts, ","))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

type p11Multi interface {
	Add(int, int) int
	Remove(int, int) int
	SetCount(int, int) int
	DeleteAll(int) int
	Clear()
	EntriesSlice() []multiset.Entry[int]
}

func p11MultiSnap(m p11Multi, sortValues bool) string {
	entries := m.EntriesSlice()
	if sortValues {
		sort.Slice(entries, func(i, j int) bool { return entries[i].Value < entries[j].Value })
	}
	if len(entries) == 0 {
		return "-"
	}
	parts := make([]string, len(entries))
	for i, x := range entries {
		parts[i] = strconv.Itoa(x.Value) + "=" + strconv.Itoa(x.Count)
	}
	return strings.Join(parts, ",")
}

func p11GoMulti(ops []string, m p11Multi, sortValues bool) string {
	var lines []string
	for _, op := range ops {
		p := strings.Split(op, ":")
		if p[0] == "C" {
			m.Clear()
			lines = append(lines, "-")
			continue
		}
		v, _ := strconv.Atoi(p[1])
		status := "+"
		switch p[0] {
		case "A", "R", "S":
			n, _ := strconv.Atoi(p[2])
			result := p11Catch(func() string {
				switch p[0] {
				case "A":
					m.Add(v, n)
				case "R":
					m.Remove(v, n)
				default:
					m.SetCount(v, n)
				}
				return "+"
			})
			status = result
		case "D":
			m.DeleteAll(v)
			lines = append(lines, p11MultiSnap(m, sortValues))
			continue
		case "C":
			m.Clear()
			lines = append(lines, "-")
			continue
		}
		lines = append(lines, status+"|"+p11MultiSnap(m, sortValues))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func TestPhase11BiMapDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(11001))
	var runs [][]string
	var want []string
	cases := [][]string{{"P:1:10", "P:2:10", "F:2:10", "F:3:20", "D:1", "E:10", "P:3:20", "C"}}
	for len(cases) < 100 {
		n := 20 + rng.Intn(60)
		ops := make([]string, n)
		for i := range ops {
			k, v := rng.Intn(13)-6, rng.Intn(11)-5
			switch rng.Intn(10) {
			case 0, 1, 2, 3:
				ops[i] = fmt.Sprintf("P:%d:%d", k, v)
			case 4, 5:
				ops[i] = fmt.Sprintf("F:%d:%d", k, v)
			case 6, 7:
				ops[i] = fmt.Sprintf("D:%d", k)
			case 8:
				ops[i] = fmt.Sprintf("E:%d", v)
			default:
				ops[i] = "C"
			}
		}
		cases = append(cases, ops)
	}
	for _, ops := range cases {
		runs = append(runs, append([]string{"bimap"}, ops...))
		want = append(want, p11GoBiMap(ops))
	}
	got := p11RunMany(t, runs)
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("bimap trace %d mismatch\nDafny:\n%s\nGo:\n%s", i, got[i], want[i])
		}
	}
}

func TestPhase11LinkedHashMapDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(11002))
	var runs [][]string
	var want []string
	for trace := 0; trace < 100; trace++ {
		n := 20 + rng.Intn(70)
		ops := make([]string, n)
		for i := range ops {
			k, v := rng.Intn(15)-7, rng.Intn(1000)
			switch rng.Intn(10) {
			case 0, 1:
				ops[i] = fmt.Sprintf("D:%d", k)
			case 2:
				ops[i] = "C"
			default:
				ops[i] = fmt.Sprintf("P:%d:%d", k, v)
			}
		}
		custom := trace%2 == 1
		runs = append(runs, append([]string{"linked"}, ops...))
		want = append(want, p11GoLinked(ops, custom))
	}
	got := p11RunMany(t, runs)
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("linked trace %d mismatch\nDafny:\n%s\nGo:\n%s", i, got[i], want[i])
		}
	}
}

func TestPhase11MultisetDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(11003))
	var runs [][]string
	var want []string
	deterministic := []string{"A:2:3", "A:2:0", "A:3:2", "R:2:1", "S:3:9", "R:3:20", "A:4:-1", "S:2:-2", "D:2", "C"}
	for trace := 0; trace < 120; trace++ {
		kind := trace % 3
		ops := deterministic
		if trace >= 3 {
			n := 25 + rng.Intn(70)
			ops = make([]string, n)
			for i := range ops {
				v, n := rng.Intn(15)-7, rng.Intn(10)-2
				switch rng.Intn(12) {
				case 0, 1, 2, 3, 4:
					ops[i] = fmt.Sprintf("A:%d:%d", v, n)
				case 5, 6, 7:
					ops[i] = fmt.Sprintf("R:%d:%d", v, n)
				case 8, 9:
					ops[i] = fmt.Sprintf("S:%d:%d", v, n)
				case 10:
					ops[i] = fmt.Sprintf("D:%d", v)
				default:
					ops[i] = "C"
				}
			}
		}
		var m p11Multi
		var driver string
		sortValues := true
		switch kind {
		case 0:
			m = multiset.NewHashMultiset[int]()
			driver = "hash"
		case 1:
			m = multiset.NewLinkedHashMultiset[int]()
			driver = "linked_multi"
			sortValues = false
		default:
			m = multiset.NewTreeMultiset[int]()
			driver = "tree"
		}
		runs = append(runs, append([]string{driver}, ops...))
		want = append(want, p11GoMulti(ops, m, sortValues))
	}
	got := p11RunMany(t, runs)
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("multiset trace %d mismatch\nDafny:\n%s\nGo:\n%s", i, got[i], want[i])
		}
	}
}

func TestPhase11MultisetOverflowAndRangeDifferential(t *testing.T) {
	ops := []string{fmt.Sprintf("S:1:%d", math.MaxInt), "A:1:1", "S:2:1", "D:1", "A:2:4"}
	runs := [][]string{append([]string{"hash"}, ops...), append([]string{"linked_multi"}, ops...), append([]string{"tree"}, ops...)}
	want := []string{
		p11GoMulti(ops, multiset.NewHashMultiset[int](), true),
		p11GoMulti(ops, multiset.NewLinkedHashMultiset[int](), false),
		p11GoMulti(ops, multiset.NewTreeMultiset[int](), true),
	}
	for _, pair := range [][2]int{{-10, 10}, {-4, 7}, {-1, 3}, {0, 0}, {5, 6}} {
		lo, hi := pair[0], pair[1]
		runs = append(runs, []string{"range", strconv.Itoa(lo), strconv.Itoa(hi)})
		tree := multiset.NewTreeMultiset[int]()
		for _, e := range []multiset.Entry[int]{{Value: -4, Count: 2}, {Value: -1, Count: 1}, {Value: 0, Count: 3}, {Value: 3, Count: 2}, {Value: 7, Count: 4}} {
			tree.SetCount(e.Value, e.Count)
		}
		want = append(want, p11MultiSnap(tree.SubRange(lo, true, hi, true), true))
	}
	got := p11RunMany(t, runs)
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("overflow/range run %d mismatch\nDafny: %s\nGo: %s", i, got[i], want[i])
		}
	}
}

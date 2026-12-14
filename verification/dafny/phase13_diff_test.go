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

	"github.com/pschlump/pluto/bimap"
	"github.com/pschlump/pluto/immutable"
	"github.com/pschlump/pluto/table"
)

var (
	p13Once   sync.Once
	p13Bin    string
	p13Prefix []string
	p13Err    error
)

const p13DriverOverride = "PLUTO_PHASE13_DRIVER"

func buildPhase13Driver(t *testing.T) (string, []string) {
	t.Helper()
	p13Once.Do(func() {
		if built := os.Getenv(p13DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p13Bin = dotnetBin
			p13Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p13Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p13-*")
		if err != nil {
			p13Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase13_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase13_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p13Err = fmt.Errorf("dafny build --target:cs phase13_driver.dfy failed: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p13Bin = dotnetBin
		p13Prefix = []string{outBase + ".dll"}
	})
	if p13Err != nil {
		if _, ok := p13Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p13Err)
		}
		t.Fatal(p13Err)
	}
	return p13Bin, p13Prefix
}

func p13RunMany(t *testing.T, runs [][]string) []string {
	t.Helper()
	bin, prefix := buildPhase13Driver(t)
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

type p13TableAdapter struct {
	put       func(int, int, int) (int, bool, error)
	delete    func(int, int) (int, bool, error)
	transpose func()
	clear     func()
	cells     func() []table.Cell[int, int, int]
}

func p13Table(variant int) p13TableAdapter {
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	compare := func(a, b int) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	}
	if variant == 0 {
		t := table.NewHashTableFunc[int, int, int](eq, hash, eq, hash)
		return p13TableAdapter{
			put:    func(r, c, v int) (int, bool, error) { old, found := t.Put(r, c, v); return old, found, nil },
			delete: func(r, c int) (int, bool, error) { old, found := t.Delete(r, c); return old, found, nil }, transpose: func() { t = t.Transpose() }, clear: func() { t.Clear() },
			cells: func() []table.Cell[int, int, int] {
				var out []table.Cell[int, int, int]
				for cell := range t.Cells() {
					out = append(out, cell)
				}
				return out
			},
		}
	}
	if variant == 1 {
		t := table.NewTreeTableFunc[int, int, int](compare, compare)
		return p13TableAdapter{
			put:    func(r, c, v int) (int, bool, error) { old, found := t.Put(r, c, v); return old, found, nil },
			delete: func(r, c int) (int, bool, error) { old, found := t.Delete(r, c); return old, found, nil }, transpose: func() { t = t.Transpose() }, clear: func() { t.Clear() },
			cells: func() []table.Cell[int, int, int] {
				var out []table.Cell[int, int, int]
				for cell := range t.Cells() {
					out = append(out, cell)
				}
				return out
			},
		}
	}
	t := table.NewArrayTableFunc[int, int, int]([]int{0, 1}, []int{0, 1}, eq, hash, eq, hash)
	return p13TableAdapter{
		put:    func(r, c, v int) (int, bool, error) { return t.Put(r, c, v) },
		delete: func(r, c int) (int, bool, error) { return t.Delete(r, c) }, transpose: func() { t = t.Transpose() }, clear: func() { t.Clear() },
		cells: func() []table.Cell[int, int, int] {
			var out []table.Cell[int, int, int]
			for cell := range t.Cells() {
				out = append(out, cell)
			}
			return out
		},
	}
}

func p13CellSnapshot(cells []table.Cell[int, int, int]) string {
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].Row != cells[j].Row {
			return cells[i].Row < cells[j].Row
		}
		if cells[i].Column != cells[j].Column {
			return cells[i].Column < cells[j].Column
		}
		return cells[i].Value < cells[j].Value
	})
	if len(cells) == 0 {
		return "-"
	}
	parts := make([]string, len(cells))
	for i, cell := range cells {
		parts[i] = fmt.Sprintf("%d:%d:%d", cell.Row, cell.Column, cell.Value)
	}
	return strings.Join(parts, ",")
}

func TestPhase13TableDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(13001))
	for variant := 0; variant < 3; variant++ {
		for trial := 0; trial < 70; trial++ {
			ops := make([]string, 0, 70)
			for step := 0; step < 70; step++ {
				r, c := rng.Intn(3), rng.Intn(3)
				switch rng.Intn(15) {
				case 0, 1, 2, 3, 4, 5, 6, 7:
					ops = append(ops, fmt.Sprintf("P:%d:%d:%d", r, c, rng.Intn(7)-3))
				case 8, 9:
					ops = append(ops, fmt.Sprintf("D:%d:%d", r, c))
				case 10:
					ops = append(ops, "T")
				case 11:
					ops = append(ops, "C")
				default:
					ops = append(ops, fmt.Sprintf("P:%d:%d:%d", r, c, rng.Intn(7)-3))
				}
			}
			fixed := 0
			if variant == 2 {
				fixed = 1
			}
			args := []string{"table", fmt.Sprint(fixed)}
			args = append(args, ops...)
			got := strings.TrimSpace(p13RunMany(t, [][]string{args})[0])
			m := p13Table(variant)
			var want strings.Builder
			for _, op := range ops {
				var r, c, v int
				switch op[0] {
				case 'P':
					fmt.Sscanf(op, "P:%d:%d:%d", &r, &c, &v)
					_, _, err := m.put(r, c, v)
					if variant == 2 && (r > 1 || c > 1) {
						if err == nil {
							t.Fatal("ArrayTable accepted outside universe")
						}
						want.WriteString("!|")
					} else {
						if err != nil {
							t.Fatal(err)
						}
						want.WriteString("+|")
					}
				case 'D':
					fmt.Sscanf(op, "D:%d:%d", &r, &c)
					_, _, err := m.delete(r, c)
					if variant == 2 && (r > 1 || c > 1) {
						if err == nil {
							t.Fatal("ArrayTable delete accepted outside universe")
						}
						want.WriteString("!|")
					} else {
						if err != nil {
							t.Fatal(err)
						}
						want.WriteString("+|")
					}
				case 'T':
					m.transpose()
				case 'C':
					m.clear()
				}
				want.WriteString(p13CellSnapshot(m.cells()))
				want.WriteByte('\n')
			}
			expected := strings.TrimSpace(want.String())
			if got != expected {
				t.Fatalf("variant %d trial %d mismatch\nops=%v\n%s", variant, trial, ops, p12FirstDiff(got, expected))
			}
		}
	}
}

func TestPhase13ImmutableDiff(t *testing.T) {
	values := []int{0, 1, 2, 0}
	var listRuns [][]string
	type listCase struct{ start, end int }
	var cases []listCase
	for start := 0; start <= len(values); start++ {
		for end := 0; end <= len(values)+1; end++ {
			args := []string{"list", fmt.Sprint(start), fmt.Sprint(end)}
			for _, value := range values {
				args = append(args, fmt.Sprint(value))
			}
			listRuns = append(listRuns, args)
			cases = append(cases, listCase{start, end})
		}
	}
	outs := p13RunMany(t, listRuns)
	for i, tc := range cases {
		want := "ERR"
		if tc.start <= tc.end && tc.end <= len(values) {
			list := immutable.NewList(values)
			want = fmt.Sprintf("%v|%v", strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(list.Slice()), " ", ",")), strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(list.SubList(tc.start, tc.end).Slice()), " ", ",")))
			want = strings.ReplaceAll(want, "[", "")
			want = strings.ReplaceAll(want, "]", "")
			if values == nil {
				want = "-"
			}
			want = p13Dashes(want)
		}
		if strings.TrimSpace(outs[i]) != want {
			t.Fatalf("List(%d,%d): got %q want %q", tc.start, tc.end, strings.TrimSpace(outs[i]), want)
		}
	}

	rng := rand.New(rand.NewSource(13002))
	for _, bijection := range []bool{false, true} {
		for trial := 0; trial < 200; trial++ {
			args := []string{"map"}
			if bijection {
				args[0] = "bimap"
			}
			entries := make([]immutable.Entry[int, int], 0, 3)
			for i := 0; i < 3; i++ {
				k, v := rng.Intn(3), rng.Intn(3)
				entries = append(entries, immutable.Entry[int, int]{Key: k, Value: v})
				args = append(args, fmt.Sprintf("%d:%d", k, v))
			}
			got := strings.TrimSpace(p13RunMany(t, [][]string{args})[0])
			var err error
			var m *immutable.Map[int, int]
			var b *immutable.BiMap[int, int]
			if bijection {
				biEntries := make([]bimap.Association[int, int], len(entries))
				for i, entry := range entries {
					biEntries[i] = bimap.Association[int, int]{Key: entry.Key, Value: entry.Value}
				}
				b, err = immutable.NewBiMapFunc(func(a, b int) bool { return a == b }, func(a int) uint64 { return uint64(a & 3) }, func(a, b int) bool { return a == b }, func(a int) uint64 { return uint64(a & 3) }, biEntries)
			} else {
				m, err = immutable.NewMapFunc(func(a, b int) bool { return a == b }, func(a int) uint64 { return uint64(a & 3) }, entries)
			}
			want := "ERR"
			if err == nil {
				format := func(value int, found bool) string {
					if !found {
						return "!"
					}
					return fmt.Sprint(value)
				}
				if bijection {
					v0, f0 := b.GetValue(0)
					v1, f1 := b.GetValue(1)
					v2, f2 := b.GetValue(2)
					k0, g0 := b.Inverse().GetValue(0)
					k1, g1 := b.Inverse().GetValue(1)
					k2, g2 := b.Inverse().GetValue(2)
					want = fmt.Sprintf("%s,%s,%s|%s,%s,%s", format(v0, f0), format(v1, f1), format(v2, f2), format(k0, g0), format(k1, g1), format(k2, g2))
				} else {
					v0, f0 := m.Get(0)
					v1, f1 := m.Get(1)
					v2, f2 := m.Get(2)
					want = fmt.Sprintf("%s,%s,%s", format(v0, f0), format(v1, f1), format(v2, f2))
				}
			}
			if got != want {
				t.Fatalf("bijection=%v entries=%v: got %q want %q", bijection, entries, got, want)
			}
		}
	}
}

func p13Dashes(s string) string {
	parts := strings.Split(s, "|")
	for i, part := range parts {
		if part == "" {
			parts[i] = "-"
		}
	}
	return strings.Join(parts, "|")
}

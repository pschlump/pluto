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
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/dll"
	"github.com/pschlump/pluto/hash_grow"
	"github.com/pschlump/pluto/hash_tab"
	"github.com/pschlump/pluto/hash_tab_bt"
	"github.com/pschlump/pluto/hash_tab_dll"
)

// Phase 9's Dafny models (hash_tab.dfy, hash_tab_dll.dfy, hash_tab_bt.dfy,
// hash_grow.dfy) differentially tested against the four Go packages.  Each
// driver invocation executes a full scripted trace and compares every return
// value and every bucket/slot layout snapshot between Go and Dafny.

var (
	p9Once   sync.Once
	p9Bin    string
	p9Prefix []string
	p9Err    error
)

// PLUTO_PHASE9_DRIVER, when set, is a prebuilt phase9_driver.dll so repeated
// runs (such as the seeded-bug check) skip `dafny build`.
const p9DriverOverride = "PLUTO_PHASE9_DRIVER"

func buildPhase9Driver(t *testing.T) (string, []string) {
	t.Helper()
	p9Once.Do(func() {
		if built := os.Getenv(p9DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p9Bin = dotnetBin
			p9Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p9Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p9-*")
		if err != nil {
			p9Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase9_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase9_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p9Err = fmt.Errorf("dafny build --target:cs phase9_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p9Bin = dotnetBin
			p9Prefix = []string{outBase + ".dll"}
			return
		}
		p9Bin = outBase
	})
	if p9Err != nil {
		if _, ok := p9Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p9Err)
		}
		t.Fatal(p9Err)
	}
	return p9Bin, p9Prefix
}

func p9RunMany(t *testing.T, runs [][]string) []string {
	t.Helper()
	bin, prefix := buildPhase9Driver(t)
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

// -----------------------------------------------------------------------------
// Shared KV element and helpers matching phase9_driver.dfy
// -----------------------------------------------------------------------------

type p9KV struct {
	k int
	v int
}

func p9KVEq(a, b p9KV) bool {
	return a.k == b.k
}

func p9KVCmp(a, b p9KV) int {
	if a.k < b.k {
		return -1
	}
	if a.k > b.k {
		return 1
	}
	return 0
}

func p9ModPos(x, m int) int {
	r := x % m
	if r < 0 {
		r += m
	}
	return r
}

func p9KVHash(mode int) func(p9KV) uint64 {
	switch mode {
	case 0:
		return func(x p9KV) uint64 { return 0 }
	case 1:
		return func(x p9KV) uint64 { return uint64(p9ModPos(x.k, 3)) }
	case 2:
		return func(x p9KV) uint64 { return uint64(p9ModPos(x.k*17+5, 1000003)) }
	default:
		return func(x p9KV) uint64 {
			if x.k == 0 {
				return 0
			}
			return uint64(p9ModPos(x.k, 7))
		}
	}
}

func p9BoolStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func p9KVStr(x p9KV) string {
	return fmt.Sprintf("%d=%d", x.k, x.v)
}

func p9KVSeqStr(s []p9KV) string {
	if len(s) == 0 {
		return "-"
	}
	parts := make([]string, len(s))
	for i, x := range s {
		parts[i] = p9KVStr(x)
	}
	return strings.Join(parts, ",")
}

func p9ParseInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func p9ParseUint64(s string) uint64 {
	v, _ := strconv.ParseUint(s, 10, 64)
	return v
}

func p9ParseKVs(s string) []p9KV {
	if s == "" || s == "-" {
		return nil
	}
	parts := strings.Split(s, ",")
	res := make([]p9KV, 0, len(parts))
	for _, p := range parts {
		kv := strings.Split(p, "=")
		if len(kv) >= 2 {
			res = append(res, p9KV{k: p9ParseInt(kv[0]), v: p9ParseInt(kv[1])})
		} else {
			res = append(res, p9KV{k: p9ParseInt(p), v: 0})
		}
	}
	return res
}

func p9ParseKeys(s string) []p9KV {
	if s == "" || s == "-" {
		return nil
	}
	parts := strings.Split(s, ",")
	res := make([]p9KV, 0, len(parts))
	for _, p := range parts {
		res = append(res, p9KV{k: p9ParseInt(p), v: 0})
	}
	return res
}

func p9PairSnap(pairs []string) string {
	if len(pairs) == 0 {
		return "-"
	}
	return strings.Join(pairs, ",")
}

// -----------------------------------------------------------------------------
// Go trace runners mirroring Phase9DiffDriver
// -----------------------------------------------------------------------------

func runGoHashTab(n, mode int, ops []string) string {
	ht := hash_tab.NewHashTabFunc(p9KVEq, p9KVHash(mode), n)
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "I":
			added := ht.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			out = append(out, p9BoolStr(added))
		case "S":
			rv, ok := ht.Search(p9KV{k: p9ParseInt(parts[1])})
			if !ok {
				out = append(out, "_")
			} else {
				out = append(out, p9KVStr(rv))
			}
		case "D":
			out = append(out, p9BoolStr(ht.Delete(p9KV{k: p9ParseInt(parts[1])})))
		case "C":
			out = append(out, p9BoolStr(ht.Contains(p9KV{k: p9ParseInt(parts[1])})))
		case "L":
			out = append(out, fmt.Sprintf("%d:%d:%s", ht.Len(), ht.Length(), p9BoolStr(ht.IsEmpty())))
		case "T":
			ht.Truncate()
			out = append(out, "ok")
		case "SL":
			out = append(out, p9KVSeqStr(ht.Slice()))
		case "WK":
			lim := p9ParseInt(parts[1])
			visited := 0
			completed := ht.Walk(func(_ int, x p9KV) bool {
				visited++
				return x.k != lim
			})
			out = append(out, fmt.Sprintf("%s:%d", p9BoolStr(completed), visited))
		case "AL":
			lim := p9ParseInt(parts[1])
			done := true
			for _, x := range ht.All() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "VL":
			lim := p9ParseInt(parts[1])
			done := true
			for x := range ht.Values() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "IS":
			out = append(out, p9BoolStr(ht.InsertSlice(p9ParseKVs(parts[1]))))
		case "II":
			items := p9ParseKVs(parts[1])
			out = append(out, p9BoolStr(ht.InsertIter(slices.Values(items))))
		case "DS":
			out = append(out, p9BoolStr(ht.DeleteSlice(p9ParseKeys(parts[1]))))
		case "DF":
			m := p9ParseInt(parts[1])
			r := p9ParseInt(parts[2])
			ch := ht.DeleteFunc(func(x p9KV) bool { return p9ModPos(x.k, m) == r })
			out = append(out, p9BoolStr(ch))
		case "CS":
			out = append(out, p9BoolStr(ht.ContainsSlice(p9ParseKeys(parts[1]))))
		case "CA":
			out = append(out, p9BoolStr(ht.ContainsAny(p9ParseKeys(parts[1]))))
		case "CL":
			dup := ht.Clone()
			var dupPairs []string
			for b, x := range dup.All() {
				dupPairs = append(dupPairs, fmt.Sprintf("%d:%s", b, p9KVStr(x)))
			}
			eqBefore := ht.Equal(dup)
			added := dup.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			eqAfter := ht.Equal(dup)
			out = append(out, fmt.Sprintf("%s:%s:%s|%s", p9BoolStr(eqBefore), p9BoolStr(added), p9BoolStr(eqAfter), p9PairSnap(dupPairs)))
		case "EQS":
			other := hash_tab.NewHashTabFunc(p9KVEq, p9KVHash(mode), n)
			other.InsertSlice(p9ParseKVs(parts[1]))
			out = append(out, p9BoolStr(ht.Equal(other)))
		case "SNAP":
			var pairs []string
			for b, x := range ht.All() {
				pairs = append(pairs, fmt.Sprintf("%d:%s", b, p9KVStr(x)))
			}
			out = append(out, fmt.Sprintf("%d|%s", ht.Len(), p9PairSnap(pairs)))
		}
	}
	return strings.Join(out, ";")
}

func runGoHashTabDll(n, mode int, ops []string) string {
	ht := hash_tab_dll.NewHashTabFunc(p9KVEq, p9KVHash(mode), n)
	var saved *dll.DllElement[p9KV]
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "I":
			added := ht.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			out = append(out, p9BoolStr(added))
		case "S":
			el, ok := ht.Search(p9KV{k: p9ParseInt(parts[1])})
			if !ok {
				out = append(out, "_")
			} else {
				out = append(out, p9KVStr(el.GetData()))
			}
		case "SH":
			el, ok := ht.Search(p9KV{k: p9ParseInt(parts[1])})
			if !ok {
				saved = nil
				out = append(out, "_")
			} else {
				saved = el
				out = append(out, p9KVStr(el.GetData()))
			}
		case "GH":
			if saved != nil {
				out = append(out, p9KVStr(saved.GetData()))
			} else {
				out = append(out, "_")
			}
		case "DFH":
			if saved != nil {
				removed := ht.DeleteFound(saved)
				saved = nil
				out = append(out, p9BoolStr(removed))
			} else {
				out = append(out, "0")
			}
		case "D":
			out = append(out, p9BoolStr(ht.Delete(p9KV{k: p9ParseInt(parts[1])})))
		case "C":
			out = append(out, p9BoolStr(ht.Contains(p9KV{k: p9ParseInt(parts[1])})))
		case "L":
			out = append(out, fmt.Sprintf("%d:%d:%s", ht.Len(), ht.Length(), p9BoolStr(ht.IsEmpty())))
		case "T":
			ht.Truncate()
			saved = nil
			out = append(out, "ok")
		case "SL":
			out = append(out, p9KVSeqStr(ht.Slice()))
		case "WK":
			lim := p9ParseInt(parts[1])
			visited := 0
			completed := ht.Walk(func(_ int, x p9KV) bool {
				visited++
				return x.k != lim
			})
			out = append(out, fmt.Sprintf("%s:%d", p9BoolStr(completed), visited))
		case "AL":
			lim := p9ParseInt(parts[1])
			done := true
			for _, x := range ht.All() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "VL":
			lim := p9ParseInt(parts[1])
			done := true
			for x := range ht.Values() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "IS":
			out = append(out, p9BoolStr(ht.InsertSlice(p9ParseKVs(parts[1]))))
		case "II":
			items := p9ParseKVs(parts[1])
			out = append(out, p9BoolStr(ht.InsertIter(slices.Values(items))))
		case "DS":
			out = append(out, p9BoolStr(ht.DeleteSlice(p9ParseKeys(parts[1]))))
		case "DF":
			m := p9ParseInt(parts[1])
			r := p9ParseInt(parts[2])
			ch := ht.DeleteFunc(func(x p9KV) bool { return p9ModPos(x.k, m) == r })
			out = append(out, p9BoolStr(ch))
		case "CS":
			out = append(out, p9BoolStr(ht.ContainsSlice(p9ParseKeys(parts[1]))))
		case "CA":
			out = append(out, p9BoolStr(ht.ContainsAny(p9ParseKeys(parts[1]))))
		case "CL":
			dup := ht.Clone()
			var dupPairs []string
			for b, x := range dup.All() {
				dupPairs = append(dupPairs, fmt.Sprintf("%d:%s", b, p9KVStr(x)))
			}
			eqBefore := ht.Equal(dup)
			added := dup.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			eqAfter := ht.Equal(dup)
			out = append(out, fmt.Sprintf("%s:%s:%s|%s", p9BoolStr(eqBefore), p9BoolStr(added), p9BoolStr(eqAfter), p9PairSnap(dupPairs)))
		case "EQS":
			other := hash_tab_dll.NewHashTabFunc(p9KVEq, p9KVHash(mode), n)
			other.InsertSlice(p9ParseKVs(parts[1]))
			out = append(out, p9BoolStr(ht.Equal(other)))
		case "SNAP":
			var pairs []string
			for b, x := range ht.All() {
				pairs = append(pairs, fmt.Sprintf("%d:%s", b, p9KVStr(x)))
			}
			out = append(out, fmt.Sprintf("%d|%s", ht.Len(), p9PairSnap(pairs)))
		}
	}
	return strings.Join(out, ";")
}

func runGoHashTabBt(n, mode int, ops []string) string {
	ht := hash_tab_bt.NewHashTabFunc(p9KVCmp, p9KVHash(mode), n)
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "I":
			added := ht.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			out = append(out, p9BoolStr(added))
		case "S":
			rv, ok := ht.Search(p9KV{k: p9ParseInt(parts[1])})
			if !ok {
				out = append(out, "_")
			} else {
				out = append(out, p9KVStr(rv))
			}
		case "D":
			out = append(out, p9BoolStr(ht.Delete(p9KV{k: p9ParseInt(parts[1])})))
		case "C":
			out = append(out, p9BoolStr(ht.Contains(p9KV{k: p9ParseInt(parts[1])})))
		case "L":
			out = append(out, fmt.Sprintf("%d:%d:%s", ht.Len(), ht.Length(), p9BoolStr(ht.IsEmpty())))
		case "T":
			ht.Truncate()
			out = append(out, "ok")
		case "SL":
			out = append(out, p9KVSeqStr(ht.Slice()))
		case "WK":
			lim := p9ParseInt(parts[1])
			visited := 0
			completed := ht.Walk(func(_ int, x p9KV) bool {
				visited++
				return x.k != lim
			})
			out = append(out, fmt.Sprintf("%s:%d", p9BoolStr(completed), visited))
		case "AL":
			lim := p9ParseInt(parts[1])
			done := true
			for _, x := range ht.All() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "VL":
			lim := p9ParseInt(parts[1])
			done := true
			for x := range ht.Values() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "IS":
			out = append(out, p9BoolStr(ht.InsertSlice(p9ParseKVs(parts[1]))))
		case "II":
			items := p9ParseKVs(parts[1])
			out = append(out, p9BoolStr(ht.InsertIter(slices.Values(items))))
		case "DS":
			out = append(out, p9BoolStr(ht.DeleteSlice(p9ParseKeys(parts[1]))))
		case "DF":
			m := p9ParseInt(parts[1])
			r := p9ParseInt(parts[2])
			ch := ht.DeleteFunc(func(x p9KV) bool { return p9ModPos(x.k, m) == r })
			out = append(out, p9BoolStr(ch))
		case "CS":
			out = append(out, p9BoolStr(ht.ContainsSlice(p9ParseKeys(parts[1]))))
		case "CA":
			out = append(out, p9BoolStr(ht.ContainsAny(p9ParseKeys(parts[1]))))
		case "CL":
			dup := ht.Clone()
			var dupPairs []string
			for b, x := range dup.All() {
				dupPairs = append(dupPairs, fmt.Sprintf("%d:%s", b, p9KVStr(x)))
			}
			eqBefore := ht.Equal(dup)
			added := dup.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			eqAfter := ht.Equal(dup)
			out = append(out, fmt.Sprintf("%s:%s:%s|%s", p9BoolStr(eqBefore), p9BoolStr(added), p9BoolStr(eqAfter), p9PairSnap(dupPairs)))
		case "EQS":
			other := hash_tab_bt.NewHashTabFunc(p9KVCmp, p9KVHash(mode), n)
			other.InsertSlice(p9ParseKVs(parts[1]))
			out = append(out, p9BoolStr(ht.Equal(other)))
		case "SNAP":
			var pairs []string
			for b, x := range ht.All() {
				pairs = append(pairs, fmt.Sprintf("%d:%s", b, p9KVStr(x)))
			}
			out = append(out, fmt.Sprintf("%d|%s", ht.Len(), p9PairSnap(pairs)))
		}
	}
	return strings.Join(out, ";")
}

// hashGrowSize reads the table's bucket array size through the public Dump header.
func hashGrowSize(ht *hash_grow.HashTab[p9KV]) int {
	var buf bytes.Buffer
	ht.Dump(&buf)
	line, _, _ := strings.Cut(buf.String(), "\n")
	_, after, ok := strings.Cut(line, "mod size:")
	if !ok {
		return -1
	}
	return p9ParseInt(strings.TrimSpace(after))
}

// hashGrowGen reads the table's Scan generation through the public Scan API when non-empty.
func hashGrowGen(ht *hash_grow.HashTab[p9KV]) string {
	if ht.Len() == 0 {
		return "-"
	}
	_, next := ht.Scan(0, 1)
	return strconv.FormatUint(next>>32, 10)
}

func runGoHashGrow(t *testing.T, n, satNum, satDen, mode int, ops []string) string {
	t.Helper()
	sat := float64(satNum) / float64(satDen)
	ht := hash_grow.NewHashTabFunc(p9KVEq, p9KVHash(mode), n, sat)
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "I":
			added := ht.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			out = append(out, p9BoolStr(added))
		case "S":
			rv, ok := ht.Search(p9KV{k: p9ParseInt(parts[1])})
			if !ok {
				out = append(out, "_")
			} else {
				out = append(out, p9KVStr(rv))
			}
		case "D":
			out = append(out, p9BoolStr(ht.Delete(p9KV{k: p9ParseInt(parts[1])})))
		case "U":
			oldV, rep := ht.Upsert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			if !rep {
				out = append(out, "0:_")
			} else {
				out = append(out, "1:"+p9KVStr(oldV))
			}
		case "G":
			ex, found := ht.GetOrInsert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			out = append(out, fmt.Sprintf("%s:%s", p9BoolStr(found), p9KVStr(ex)))
		case "R":
			rem, found := ht.Remove(p9KV{k: p9ParseInt(parts[1])})
			if !found {
				out = append(out, "0:_")
			} else {
				out = append(out, "1:"+p9KVStr(rem))
			}
		case "UF":
			k := p9ParseInt(parts[1])
			d := p9ParseInt(parts[2])
			res := ht.UpsertFunc(p9KV{k: k}, func(e p9KV, found bool) p9KV {
				if found {
					return p9KV{k: k, v: e.v + d}
				}
				return p9KV{k: k, v: d}
			})
			out = append(out, p9KVStr(res))
		case "UFA":
			k := p9ParseInt(parts[1])
			panicked := false
			func() {
				defer func() {
					if recover() != nil {
						panicked = true
					}
				}()
				ht.UpsertFunc(p9KV{k: k}, func(e p9KV, found bool) p9KV {
					panic("intentional abort")
				})
			}()
			if !panicked {
				t.Fatalf("UpsertFunc did not propagate panic for key %d", k)
			}
			out = append(out, fmt.Sprintf("%d:%d:%s", hashGrowSize(ht), ht.Len(), hashGrowGen(ht)))
		case "SC":
			cur := p9ParseUint64(parts[1])
			cnt := p9ParseInt(parts[2])
			items, next := ht.Scan(cur, cnt)
			out = append(out, fmt.Sprintf("%d|%s", next, p9KVSeqStr(items)))
		case "SCF":
			cnt := p9ParseInt(parts[1])
			var all []p9KV
			cur := uint64(0)
			for {
				batch, next := ht.Scan(cur, cnt)
				all = append(all, batch...)
				if next == 0 {
					break
				}
				cur = next
			}
			out = append(out, p9KVSeqStr(all))
		case "C":
			out = append(out, p9BoolStr(ht.Contains(p9KV{k: p9ParseInt(parts[1])})))
		case "L":
			out = append(out, fmt.Sprintf("%d:%d:%s", ht.Len(), ht.Length(), p9BoolStr(ht.IsEmpty())))
		case "T":
			ht.Truncate()
			out = append(out, "ok")
		case "SL":
			out = append(out, p9KVSeqStr(ht.Slice()))
		case "WK":
			lim := p9ParseInt(parts[1])
			visited := 0
			completed := ht.Walk(func(_ int, x p9KV) bool {
				visited++
				return x.k != lim
			})
			out = append(out, fmt.Sprintf("%s:%d", p9BoolStr(completed), visited))
		case "AL":
			lim := p9ParseInt(parts[1])
			done := true
			for _, x := range ht.All() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "VL":
			lim := p9ParseInt(parts[1])
			done := true
			for x := range ht.Values() {
				if x.k == lim {
					done = false
					break
				}
			}
			out = append(out, p9BoolStr(done))
		case "IS":
			out = append(out, p9BoolStr(ht.InsertSlice(p9ParseKVs(parts[1]))))
		case "II":
			items := p9ParseKVs(parts[1])
			out = append(out, p9BoolStr(ht.InsertIter(slices.Values(items))))
		case "DS":
			out = append(out, p9BoolStr(ht.DeleteSlice(p9ParseKeys(parts[1]))))
		case "DF":
			m := p9ParseInt(parts[1])
			r := p9ParseInt(parts[2])
			ch := ht.DeleteFunc(func(x p9KV) bool { return p9ModPos(x.k, m) == r })
			out = append(out, p9BoolStr(ch))
		case "CS":
			out = append(out, p9BoolStr(ht.ContainsSlice(p9ParseKeys(parts[1]))))
		case "CA":
			out = append(out, p9BoolStr(ht.ContainsAny(p9ParseKeys(parts[1]))))
		case "CL":
			dup := ht.Clone()
			var dupPairs []string
			for slot, x := range dup.All() {
				dupPairs = append(dupPairs, fmt.Sprintf("%d:%s", slot, p9KVStr(x)))
			}
			eqBefore := ht.Equal(dup)
			added := dup.Insert(p9KV{k: p9ParseInt(parts[1]), v: p9ParseInt(parts[2])})
			eqAfter := ht.Equal(dup)
			out = append(out, fmt.Sprintf("%s:%s:%s|%s", p9BoolStr(eqBefore), p9BoolStr(added), p9BoolStr(eqAfter), p9PairSnap(dupPairs)))
		case "EQS":
			other := hash_grow.NewHashTabFunc(p9KVEq, p9KVHash(mode), n, sat)
			other.InsertSlice(p9ParseKVs(parts[1]))
			out = append(out, p9BoolStr(ht.Equal(other)))
		case "SNAP":
			var pairs []string
			for slot, x := range ht.All() {
				pairs = append(pairs, fmt.Sprintf("%d:%s", slot, p9KVStr(x)))
			}
			out = append(out, fmt.Sprintf("%d:%d:%s|%s", hashGrowSize(ht), ht.Len(), hashGrowGen(ht), p9PairSnap(pairs)))
		}
	}
	return strings.Join(out, ";")
}

// -----------------------------------------------------------------------------
// Random trace generators
// -----------------------------------------------------------------------------

func genBucketTrace(seed int64, steps int, withHandles bool) []string {
	rng := rand.New(rand.NewSource(seed))
	ops := make([]string, 0, steps+4)
	valSeq := 1
	hasHandle := false
	for i := 0; i < steps; i++ {
		k := rng.Intn(24) - 6
		r := rng.Intn(100)
		switch {
		case r < 30:
			ops = append(ops, fmt.Sprintf("I:%d:%d", k, valSeq))
			valSeq++
		case r < 42:
			ops = append(ops, fmt.Sprintf("S:%d", k))
		case r < 54:
			if withHandles && hasHandle {
				// Avoid retiring the saved handle via D (which Go marks undefined if DFH followed).
				ops = append(ops, "GH", "DFH")
				hasHandle = false
			} else {
				ops = append(ops, fmt.Sprintf("D:%d", k))
			}
		case r < 60:
			ops = append(ops, fmt.Sprintf("C:%d", k))
		case r < 66 && withHandles:
			if hasHandle {
				ops = append(ops, "GH", "DFH")
				hasHandle = false
			}
			ops = append(ops, fmt.Sprintf("SH:%d", k))
			hasHandle = true
		case r < 72:
			ops = append(ops, fmt.Sprintf("IS:%d=%d,%d=%d,%d=%d",
				rng.Intn(18)-4, valSeq, rng.Intn(18)-4, valSeq+1, rng.Intn(18)-4, valSeq+2))
			valSeq += 3
		case r < 76:
			ops = append(ops, fmt.Sprintf("II:%d=%d,%d=%d",
				rng.Intn(18)-4, valSeq, rng.Intn(18)-4, valSeq+1))
			valSeq += 2
		case r < 81:
			if withHandles && hasHandle {
				ops = append(ops, "DFH")
				hasHandle = false
			}
			ops = append(ops, fmt.Sprintf("DS:%d,%d,%d", rng.Intn(18)-4, rng.Intn(18)-4, rng.Intn(18)-4))
		case r < 85:
			if withHandles && hasHandle {
				ops = append(ops, "DFH")
				hasHandle = false
			}
			ops = append(ops, fmt.Sprintf("DF:%d:%d", 2+rng.Intn(4), rng.Intn(2)))
		case r < 89:
			ops = append(ops, fmt.Sprintf("CS:%d,%d", rng.Intn(18)-4, rng.Intn(18)-4),
				fmt.Sprintf("CA:%d,%d", rng.Intn(18)-4, rng.Intn(18)-4))
		case r < 93:
			ops = append(ops, fmt.Sprintf("WK:%d", k), fmt.Sprintf("AL:%d", k), fmt.Sprintf("VL:%d", k))
		case r < 96:
			ops = append(ops, fmt.Sprintf("CL:%d:%d", rng.Intn(24)-6, valSeq))
			valSeq++
		case r < 98:
			ops = append(ops, "L", "SL", "SNAP")
		default:
			ops = append(ops, "T", "L", "SNAP")
			hasHandle = false
		}
	}
	ops = append(ops, "L", "SL", "SNAP")
	return ops
}

func genGrowTrace(seed int64, steps int) []string {
	rng := rand.New(rand.NewSource(seed))
	ops := make([]string, 0, steps+4)
	valSeq := 1
	for i := 0; i < steps; i++ {
		k := rng.Intn(28) - 4
		r := rng.Intn(100)
		switch {
		case r < 22:
			ops = append(ops, fmt.Sprintf("I:%d:%d", k, valSeq))
			valSeq++
		case r < 30:
			ops = append(ops, fmt.Sprintf("S:%d", k))
		case r < 40:
			ops = append(ops, fmt.Sprintf("D:%d", k))
		case r < 50:
			ops = append(ops, fmt.Sprintf("U:%d:%d", k, valSeq))
			valSeq++
		case r < 58:
			ops = append(ops, fmt.Sprintf("G:%d:%d", k, valSeq))
			valSeq++
		case r < 66:
			ops = append(ops, fmt.Sprintf("R:%d", k))
		case r < 74:
			ops = append(ops, fmt.Sprintf("UF:%d:%d", k, 1+rng.Intn(9)))
		case r < 77:
			ops = append(ops, fmt.Sprintf("UFA:%d", k))
		case r < 82:
			ops = append(ops, fmt.Sprintf("SCF:%d", rng.Intn(6)-1))
		case r < 86:
			ops = append(ops, fmt.Sprintf("IS:%d=%d,%d=%d",
				rng.Intn(20)-3, valSeq, rng.Intn(20)-3, valSeq+1))
			valSeq += 2
		case r < 90:
			ops = append(ops, fmt.Sprintf("DS:%d,%d", rng.Intn(20)-3, rng.Intn(20)-3))
		case r < 93:
			ops = append(ops, fmt.Sprintf("DF:%d:%d", 2+rng.Intn(3), rng.Intn(2)))
		case r < 96:
			ops = append(ops, fmt.Sprintf("WK:%d", k), fmt.Sprintf("CL:%d:%d", k, valSeq))
			valSeq++
		case r < 98:
			ops = append(ops, "L", "SL", "SNAP")
		default:
			ops = append(ops, "T", "L", "SNAP")
		}
	}
	ops = append(ops, "L", "SL", "SCF:3", "SNAP")
	return ops
}

// -----------------------------------------------------------------------------
// Differential test suites
// -----------------------------------------------------------------------------

func TestPhase9HashTabDiff(t *testing.T) {
	type trace struct {
		name string
		n    int
		mode int
		ops  []string
	}
	traces := []trace{
		{
			name: "empty_and_single",
			n:    5,
			mode: 2,
			ops:  []string{"L", "SL", "S:1", "D:1", "C:1", "WK:1", "AL:1", "VL:1", "CS:-", "CA:-", "DF:2:0", "SNAP", "I:7:100", "S:7", "I:7:200", "S:7", "L", "SNAP", "D:7", "D:7", "L", "SNAP"},
		},
		{
			name: "all_collide_mode0_chain_order",
			n:    5,
			mode: 0,
			ops: []string{
				"I:1:10", "I:2:20", "I:3:30", "I:4:40", "SNAP",
				"I:2:200", "SNAP", // replace middle in place (order unchanged!)
				"D:1", "SNAP", // delete tail
				"D:4", "SNAP", // delete head
				"D:2", "SNAP", // delete middle
				"WK:3", "WK:99", "AL:3", "VL:3",
				"CL:5:50", "CL:3:300", "SNAP",
				"T", "L", "SNAP",
				"I:9:90", "I:10:100", "SNAP",
			},
		},
		{
			name: "batches_and_deletefunc",
			n:    7,
			mode: 1,
			ops: []string{
				"IS:1=1,2=2,3=3,2=22,4=4,5=5,6=6", "SNAP",
				"II:6=66,7=7,8=8", "SNAP",
				"CS:1,2,8", "CS:1,99", "CA:99,5", "CA:99,100",
				"DF:2:0", "SNAP",
				"EQS:1=0,3=0,5=0,7=0", "EQS:1=0,3=0,5=0,99=0",
				"DS:1,3,99", "SNAP",
				"DF:1:0", "L", "SNAP",
			},
		},
	}
	sizes := []int{5, 7, 8, 11}
	for i := 0; i < 16; i++ {
		traces = append(traces, trace{
			name: fmt.Sprintf("rand_%d", i),
			n:    sizes[i%len(sizes)],
			mode: i % 4,
			ops:  genBucketTrace(int64(9001+i), 80, false),
		})
	}

	runs := make([][]string, len(traces))
	for i, tr := range traces {
		args := []string{"ht", strconv.Itoa(tr.n), strconv.Itoa(tr.mode)}
		args = append(args, tr.ops...)
		runs[i] = args
	}
	gotDafny := p9RunMany(t, runs)
	for i, tr := range traces {
		wantGo := runGoHashTab(tr.n, tr.mode, tr.ops)
		if gotDafny[i] != wantGo {
			t.Errorf("hash_tab trace %s (n=%d mode=%d):\n  dafny: %s\n  go:    %s", tr.name, tr.n, tr.mode, gotDafny[i], wantGo)
		}
	}
}

func TestPhase9HashTabDllDiff(t *testing.T) {
	type trace struct {
		name string
		n    int
		mode int
		ops  []string
	}
	traces := []trace{
		{
			name: "handle_survives_replace_and_deletefound",
			n:    5,
			mode: 0,
			ops: []string{
				"I:1:10", "I:2:20", "I:3:30", "SNAP",
				"SH:2", "I:2:222", "GH", "SNAP", // handle stays live & observes 222!
				"DFH", "S:2", "L", "SNAP",
				"SH:1", "DFH", "SNAP", // tail delete via handle
				"SH:3", "DFH", "L", "SNAP", // last element via handle
				"SH:99", "GH", "DFH",
			},
		},
		{
			name: "batches_clone_walk",
			n:    7,
			mode: 1,
			ops: []string{
				"IS:1=10,2=20,3=30,4=40,2=25", "SNAP",
				"II:5=50,6=60", "SNAP",
				"WK:3", "AL:4", "VL:5",
				"CL:7:70", "CL:2:299", "SNAP",
				"EQS:1=0,2=0,3=0,4=0,5=0,6=0", "EQS:1=0,2=0,3=0,4=0,5=0,99=0",
				"DF:2:1", "SNAP",
				"DS:2,6,99", "SNAP",
				"T", "L", "SNAP",
			},
		},
	}
	sizes := []int{5, 7, 8, 11}
	for i := 0; i < 16; i++ {
		traces = append(traces, trace{
			name: fmt.Sprintf("rand_%d", i),
			n:    sizes[i%len(sizes)],
			mode: i % 4,
			ops:  genBucketTrace(int64(9101+i), 80, true),
		})
	}

	runs := make([][]string, len(traces))
	for i, tr := range traces {
		args := []string{"htdll", strconv.Itoa(tr.n), strconv.Itoa(tr.mode)}
		args = append(args, tr.ops...)
		runs[i] = args
	}
	gotDafny := p9RunMany(t, runs)
	for i, tr := range traces {
		wantGo := runGoHashTabDll(tr.n, tr.mode, tr.ops)
		if gotDafny[i] != wantGo {
			t.Errorf("hash_tab_dll trace %s (n=%d mode=%d):\n  dafny: %s\n  go:    %s", tr.name, tr.n, tr.mode, gotDafny[i], wantGo)
		}
	}
}

func TestPhase9HashTabBtDiff(t *testing.T) {
	type trace struct {
		name string
		n    int
		mode int
		ops  []string
	}
	traces := []trace{
		{
			name: "bst_delete_all_shapes_single_bucket",
			n:    5,
			mode: 0, // every key lands in bucket 0 -> exercises full BST deletion
			ops: []string{
				"I:50:1", "I:30:2", "I:70:3", "I:20:4", "I:40:5", "I:60:6", "I:80:7", "I:55:8", "I:65:9", "SNAP",
				"I:50:111", "S:50", "SNAP", // replace root in place
				"D:20", "SNAP", // delete leaf
				"D:30", "SNAP", // delete one-child (right)
				"I:75:10", "D:80", "SNAP", // delete one-child (left)
				"D:50", "SNAP", // delete root with two children (deep successor 55!)
				"D:70", "SNAP", // delete two children (immediate successor 75)
				"WK:60", "AL:65", "VL:999",
				"CL:45:11", "CL:60:600", "SNAP",
				"DF:2:0", "SNAP",
				"T", "L", "SNAP",
			},
		},
		{
			name: "multi_bucket_ascending_order",
			n:    7,
			mode: 1,
			ops: []string{
				"IS:9=1,3=2,6=3,12=4,1=5,7=6,4=7,10=8,2=9,8=10,5=11", "SNAP",
				"SL", "CS:1,5,12", "CS:1,99", "CA:99,6", "CA:99,100",
				"II:6=600,15=15", "SNAP",
				"DS:3,7,99", "SNAP",
				"EQS:1=0,2=0,4=0,5=0,6=0,8=0,9=0,10=0,12=0,15=0",
				"EQS:1=0,2=0,4=0,5=0,6=0,8=0,9=0,10=0,12=0,999=0",
				"DF:3:0", "SNAP",
			},
		},
	}
	sizes := []int{5, 7, 8, 11}
	for i := 0; i < 16; i++ {
		traces = append(traces, trace{
			name: fmt.Sprintf("rand_%d", i),
			n:    sizes[i%len(sizes)],
			mode: i % 4,
			ops:  genBucketTrace(int64(9201+i), 80, false),
		})
	}

	runs := make([][]string, len(traces))
	for i, tr := range traces {
		args := []string{"htbt", strconv.Itoa(tr.n), strconv.Itoa(tr.mode)}
		args = append(args, tr.ops...)
		runs[i] = args
	}
	gotDafny := p9RunMany(t, runs)
	for i, tr := range traces {
		wantGo := runGoHashTabBt(tr.n, tr.mode, tr.ops)
		if gotDafny[i] != wantGo {
			t.Errorf("hash_tab_bt trace %s (n=%d mode=%d):\n  dafny: %s\n  go:    %s", tr.name, tr.n, tr.mode, gotDafny[i], wantGo)
		}
	}
}

func TestPhase9HashGrowDiff(t *testing.T) {
	type trace struct {
		name   string
		n      int
		satNum int
		satDen int
		mode   int
		ops    []string
	}
	// Cursor encoding helper matching Go's (gen << 32) | pos.
	enc := func(gen, pos uint64) string {
		return strconv.FormatUint((gen<<32)|pos, 10)
	}
	traces := []trace{
		{
			name:   "hash0_remap_and_backward_shift_wraparound",
			n:      5,
			satNum: 1,
			satDen: 1, // allows filling all 5 slots before forced growth!
			mode:   0, // all hash 0 -> remapped to 1
			ops: []string{
				"I:1:10", "I:2:20", "I:3:30", "I:4:40", "I:5:50", "SNAP", // 100% full, wraps slot 4 -> 0!
				"S:5", "S:99",
				"D:2", "SNAP", // backward-shift across wraparound from 100%-full table!
				"I:6:60", "SNAP", // back to 100% full
				"I:7:70", "SNAP", // forced growth from full table: 5 -> 10, gen 1!
				"D:1", "D:3", "D:4", "SNAP",
			},
		},
		{
			name:   "power_of_two_home_mask_and_bystander_shift",
			n:      8,
			satNum: 3,
			satDen: 4,
			mode:   3, // mixes hash 0 (home 1) with mod 7 (homes 1..6)
			ops: []string{
				"I:0:100", "I:1:101", "I:8:108", "I:2:102", "I:9:109", "I:15:115", "SNAP",
				"D:0", "SNAP", // gap at 1; bystander with home 2 must NOT move, key with home 1 MUST move!
				"D:1", "SNAP",
				"I:16:116", "I:22:122", "I:23:123", "SNAP", // triggers growth 8 -> 16
			},
		},
		{
			name:   "compound_upsert_getorinsert_remove_upsertfunc_panic_atomicity",
			n:      5,
			satNum: 1,
			satDen: 1,
			mode:   1,
			ops: []string{
				"U:1:10", "U:1:11", "G:1:99", "G:2:20", "SNAP",
				"UF:1:5", "UF:3:30", "SNAP",
				"UFA:1", "UFA:99", "SNAP", // panic-atomicity on hit and on miss
				"I:4:40", "I:5:50", "SNAP", // 100% full
				"UFA:6", "SNAP", // panic-atomicity even when table is 100% full (NO growth occurred!)
				"U:6:60", "SNAP", // Upsert forces growth from full table!
				"G:7:70", "R:2", "R:99", "SNAP",
			},
		},
		{
			name:   "full_table_forced_growth_via_getorinsert_and_upsertfunc",
			n:      5,
			satNum: 2,
			satDen: 1, // never grows on threshold, only when completely full!
			mode:   0,
			ops: []string{
				"I:1:1", "I:2:2", "I:3:3", "I:4:4", "I:5:5", "SNAP", // 5/5 full
				"G:3:999", "SNAP", // hit on full table: NO growth!
				"G:6:6", "SNAP", // miss on full table: forces growth 5 -> 10!
				"I:7:7", "I:8:8", "I:9:9", "I:10:10", "SNAP", // 10/10 full
				"UF:11:110", "SNAP", // miss on full table: forces growth 10 -> 20!
				"R:1", "R:6", "R:11", "SNAP",
			},
		},
		{
			name:   "scan_cursors_default_count_stale_gen_and_foreign_cursor",
			n:      8,
			satNum: 0, // <= 0 defaults to 0.5
			satDen: 1,
			mode:   2,
			ops: []string{
				"SC:0:2", "SCF:2", // empty table
				"I:10:1", "I:20:2", "I:30:3", "I:40:4", "SNAP", // size 8, len 4, gen 0
				"SC:0:0", "SC:0:-5", "SC:0:3", // count <= 0 -> 10; count 3 -> cursor (0,3)
				"SC:" + enc(0, 3) + ":3",
				"SC:" + enc(0, 6) + ":3",
				"SC:" + enc(0, 999) + ":3", // out-of-range pos -> empty, 0
				"SCF:1", "SCF:3", "SCF:20",
				"I:50:5", "SNAP", // triggers grow -> size 16, gen 1!
				"SC:" + enc(0, 3) + ":4", // stale gen 0 cursor restarts at 0 with gen 1!
				"SC:" + enc(1, 4) + ":4",
				"T", "SNAP", // Truncate bumps gen -> 2
				"I:60:6", "SNAP",
				"SC:" + enc(1, 4) + ":4", // stale gen 1 cursor restarts at 0 with gen 2!
			},
		},
		{
			name:   "wrap_backward_shift_home_equals_gap",
			n:      5,
			satNum: 1,
			satDen: 1,
			mode:   3, // keys 4, 11, 18 all have hash 4 -> home 4 -> slots 4, 0, 1!
			ops: []string{
				"I:4:40", "I:11:110", "I:18:180", "SNAP", // slots 4, 0, 1
				"D:4", "SNAP", // gap=4, hf=0, home=4 == gap (wrapped gap > hf!) -> MUST shift 11 to slot 4 and 18 to slot 0!
				"S:11", "S:18", "S:4",
				"EQS:11=0,18=0", "EQS:11=0,99=0",
			},
		},
		{
			name:   "batches_deletefunc_clone_walk",
			n:      5,
			satNum: 1,
			satDen: 2,
			mode:   1,
			ops: []string{
				"IS:1=1,2=2,3=3,4=4,5=5,2=22", "SNAP",
				"II:6=6,7=7", "SNAP",
				"WK:4", "AL:4", "VL:5",
				"CS:1,4,7", "CA:99,5",
				"CL:8:80", "CL:3:300", "SNAP",
				"DF:2:0", "SNAP",
				"DS:1,5,99", "SNAP",
			},
		},
	}

	sats := [][2]int{{0, 1}, {1, 4}, {1, 2}, {3, 4}, {1, 1}, {2, 1}}
	sizes := []int{5, 7, 8}
	for i := 0; i < 24; i++ {
		s := sats[i%len(sats)]
		traces = append(traces, trace{
			name:   fmt.Sprintf("rand_%d", i),
			n:      sizes[i%len(sizes)],
			satNum: s[0],
			satDen: s[1],
			mode:   i % 4,
			ops:    genGrowTrace(int64(9301+i), 85),
		})
	}

	runs := make([][]string, len(traces))
	for i, tr := range traces {
		args := []string{
			"hgrow",
			strconv.Itoa(tr.n),
			strconv.Itoa(tr.satNum),
			strconv.Itoa(tr.satDen),
			strconv.Itoa(tr.mode),
		}
		args = append(args, tr.ops...)
		runs[i] = args
	}
	gotDafny := p9RunMany(t, runs)
	for i, tr := range traces {
		wantGo := runGoHashGrow(t, tr.n, tr.satNum, tr.satDen, tr.mode, tr.ops)
		if gotDafny[i] != wantGo {
			t.Errorf("hash_grow trace %s (n=%d sat=%d/%d mode=%d):\n  dafny: %s\n  go:    %s",
				tr.name, tr.n, tr.satNum, tr.satDen, tr.mode, gotDafny[i], wantGo)
		}
	}
}

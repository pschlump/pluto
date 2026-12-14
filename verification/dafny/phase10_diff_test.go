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
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/cuckoo"
	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/hash_set"
	"github.com/pschlump/pluto/iter_util"
	"github.com/pschlump/pluto/map_util"
	"github.com/pschlump/pluto/set_util"
	"github.com/pschlump/pluto/set_view"
)

// Phase 10's Dafny models (cuckoo.dfy, hash_set.dfy, set_view.dfy,
// set_util.dfy, map_util.dfy, iter_util.dfy, g_lib.dfy) differentially tested
// against the seven Pluto Go packages.

var (
	p10Once   sync.Once
	p10Bin    string
	p10Prefix []string
	p10Err    error
)

// PLUTO_PHASE10_DRIVER, when set, is a prebuilt phase10_driver.dll so repeated
// runs (such as the seeded-bug check) skip `dafny build`.
const p10DriverOverride = "PLUTO_PHASE10_DRIVER"

func buildPhase10Driver(t *testing.T) (string, []string) {
	t.Helper()
	p10Once.Do(func() {
		if built := os.Getenv(p10DriverOverride); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p10Bin = dotnetBin
			p10Prefix = []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p10Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p10-*")
		if err != nil {
			p10Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase10_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase10_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p10Err = fmt.Errorf("dafny build --target:cs phase10_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p10Bin = dotnetBin
			p10Prefix = []string{outBase + ".dll"}
			return
		}
		p10Bin = outBase
	})
	if p10Err != nil {
		if _, ok := p10Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p10Err)
		}
		t.Fatal(p10Err)
	}
	return p10Bin, p10Prefix
}

func p10RunMany(t *testing.T, runs [][]string) []string {
	t.Helper()
	bin, prefix := buildPhase10Driver(t)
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
// Shared helpers matching Phase10DiffDriver
// -----------------------------------------------------------------------------

type p10KV struct {
	k int
	v int
}

func p10KVEq(a, b p10KV) bool { return a.k == b.k }

func p10ModPos(x, m int) int {
	r := x % m
	if r < 0 {
		r += m
	}
	return r
}

func p10HashNat(mode int) func(p10KV) uint64 {
	switch mode {
	case 0:
		return func(p10KV) uint64 { return 0 }
	case 1:
		return func(x p10KV) uint64 { return uint64(p10ModPos(x.k, 3)) }
	default:
		return func(x p10KV) uint64 { return uint64(p10ModPos(x.k*17+5, 1000003)) }
	}
}

func p10HashBv(mode int) func(p10KV) uint64 {
	switch mode {
	case 0:
		return func(x p10KV) uint64 {
			u := uint64(x.k)
			m := u * 0x9E3779B97F4A7C15
			return m ^ (m >> 27)
		}
	case 1:
		return func(x p10KV) uint64 {
			b := uint64(p10ModPos(x.k, 8))
			return (b << 12) | (b << 8) | (b << 4) | b
		}
	case 2:
		return func(p10KV) uint64 { return 0 }
	default:
		return func(x p10KV) uint64 {
			q := x.k / 4
			if x.k < 0 && x.k%4 != 0 {
				q-- // Dafny Euclidean floor division
			}
			return uint64(p10ModPos(x.k, 4)) | (uint64(p10ModPos(q, 4)) << 4)
		}
	}
}

func p10Bool(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func p10KVStr(x p10KV) string { return fmt.Sprintf("%d=%d", x.k, x.v) }

func p10SortKVs(s []p10KV) []p10KV {
	cp := append([]p10KV(nil), s...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].k != cp[j].k {
			return cp[i].k < cp[j].k
		}
		return cp[i].v < cp[j].v
	})
	return cp
}

func p10KVSeqStr(s []p10KV) string {
	if len(s) == 0 {
		return "-"
	}
	parts := make([]string, len(s))
	for i, x := range s {
		parts[i] = p10KVStr(x)
	}
	return strings.Join(parts, ",")
}

func p10IntSeqStr(s []int) string {
	if len(s) == 0 {
		return "-"
	}
	parts := make([]string, len(s))
	for i, x := range s {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ",")
}

func p10IntSeqsStr(ss [][]int) string {
	if len(ss) == 0 {
		return "_"
	}
	parts := make([]string, len(ss))
	for i, s := range ss {
		parts[i] = "[" + p10IntSeqStr(s) + "]"
	}
	return strings.Join(parts, "|")
}

func p10Atoi(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func p10ParseInts(s string) []int {
	if s == "" || s == "-" {
		return nil
	}
	ps := strings.Split(s, ",")
	out := make([]int, len(ps))
	for i, p := range ps {
		out[i] = p10Atoi(p)
	}
	return out
}

func p10ParseKVs(s string) []p10KV {
	if s == "" || s == "-" {
		return nil
	}
	ps := strings.Split(s, ",")
	out := make([]p10KV, 0, len(ps))
	for _, p := range ps {
		kv := strings.Split(p, "=")
		if len(kv) >= 2 {
			out = append(out, p10KV{k: p10Atoi(kv[0]), v: p10Atoi(kv[1])})
		} else {
			out = append(out, p10KV{k: p10Atoi(p), v: 0})
		}
	}
	return out
}

func p10ParseKeys(s string) []p10KV {
	if s == "" || s == "-" {
		return nil
	}
	ps := strings.Split(s, ",")
	out := make([]p10KV, len(ps))
	for i, p := range ps {
		out[i] = p10KV{k: p10Atoi(p)}
	}
	return out
}

// -----------------------------------------------------------------------------
// 1. Cuckoo differential test
// -----------------------------------------------------------------------------

func cuckooGenStr(ht *cuckoo.HashTab[p10KV]) string {
	if ht.Len() == 0 {
		return "-"
	}
	_, next := ht.Scan(0, 1)
	return strconv.FormatUint(next>>32, 10)
}

func runGoCuckoo(n, gNum, gDen, sNum, sDen, mode int, ops []string) string {
	gAt := 0.0
	if gDen > 0 {
		gAt = float64(gNum) / float64(gDen)
	}
	sAt := 0.0
	if sDen > 0 {
		sAt = float64(sNum) / float64(sDen)
	}
	ht := cuckoo.NewHashTabFunc(p10KVEq, p10HashBv(mode), n, gAt, sAt)
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "I":
			k, v := p10Atoi(parts[1]), p10Atoi(parts[2])
			added, ok := false, true
			func() {
				defer func() {
					if recover() != nil {
						ok = false
					}
				}()
				added = ht.Insert(p10KV{k: k, v: v})
			}()
			out = append(out, p10Bool(added)+":"+p10Bool(ok))
		case "S":
			rv, ok := ht.Search(p10KV{k: p10Atoi(parts[1])})
			if !ok {
				out = append(out, "_")
			} else {
				out = append(out, p10KVStr(rv))
			}
		case "D":
			out = append(out, p10Bool(ht.Delete(p10KV{k: p10Atoi(parts[1])})))
		case "C":
			out = append(out, p10Bool(ht.Contains(p10KV{k: p10Atoi(parts[1])})))
		case "L":
			info := ht.Info()
			out = append(out, fmt.Sprintf("%d:%d:%s:%d:%d:%d",
				ht.Len(), ht.Capacity(), p10Bool(ht.IsEmpty()), info.Grows, info.Shrinks, info.Forced))
		case "T":
			ht.Truncate()
			out = append(out, "ok")
		case "SL":
			out = append(out, p10KVSeqStr(ht.Slice()))
		case "IS":
			ch, ok := false, true
			func() {
				defer func() {
					if recover() != nil {
						ok = false
					}
				}()
				ch = ht.InsertSlice(p10ParseKVs(parts[1]))
			}()
			out = append(out, p10Bool(ch)+":"+p10Bool(ok))
		case "DS":
			out = append(out, p10Bool(ht.DeleteSlice(p10ParseKeys(parts[1]))))
		case "DF":
			m, r := p10Atoi(parts[1]), p10Atoi(parts[2])
			out = append(out, p10Bool(ht.DeleteFunc(func(x p10KV) bool { return p10ModPos(x.k, m) == r })))
		case "CS":
			out = append(out, p10Bool(ht.ContainsSlice(p10ParseKeys(parts[1]))))
		case "CA":
			out = append(out, p10Bool(ht.ContainsAny(p10ParseKeys(parts[1]))))
		case "WK":
			lim := p10Atoi(parts[1])
			visited := 0
			comp := ht.Walk(func(_ int, x p10KV) bool {
				visited++
				return x.k != lim
			})
			out = append(out, fmt.Sprintf("%s:%d", p10Bool(comp), visited))
		case "CL":
			dup := ht.Clone()
			var dupPairs []string
			for slot, x := range dup.All() {
				dupPairs = append(dupPairs, fmt.Sprintf("%d:%s", slot, p10KVStr(x)))
			}
			dupSnap := "-"
			if len(dupPairs) > 0 {
				dupSnap = strings.Join(dupPairs, ",")
			}
			eqBefore := ht.Equal(dup)
			added, ok := false, true
			func() {
				defer func() {
					if recover() != nil {
						ok = false
					}
				}()
				added = dup.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})
			}()
			eqAfter := ht.Equal(dup)
			out = append(out, fmt.Sprintf("%s:%s:%s:%s|%s",
				p10Bool(eqBefore), p10Bool(added), p10Bool(ok), p10Bool(eqAfter), dupSnap))
		case "EQS":
			other := cuckoo.NewHashTabFunc(p10KVEq, p10HashBv(mode), n, gAt, sAt)
			other.InsertSlice(p10ParseKVs(parts[1]))
			out = append(out, p10Bool(ht.Equal(other)))
		case "SC":
			cur, _ := strconv.ParseUint(parts[1], 10, 64)
			cnt := p10Atoi(parts[2])
			items, next := ht.Scan(cur, cnt)
			out = append(out, fmt.Sprintf("%d|%s", next, p10KVSeqStr(items)))
		case "SCF":
			cnt := p10Atoi(parts[1])
			var all []p10KV
			cur := uint64(0)
			for {
				batch, next := ht.Scan(cur, cnt)
				all = append(all, batch...)
				if next == 0 {
					break
				}
				cur = next
			}
			out = append(out, p10KVSeqStr(all))
		case "SNAP":
			info := ht.Info()
			var pairs []string
			for slot, x := range ht.All() {
				pairs = append(pairs, fmt.Sprintf("%d:%s", slot, p10KVStr(x)))
			}
			pairStr := "-"
			if len(pairs) > 0 {
				pairStr = strings.Join(pairs, ",")
			}
			out = append(out, fmt.Sprintf("%d:%d:%d:%d:%d:%s|%s",
				info.Capacity, info.Len, info.Grows, info.Shrinks, info.Forced, cuckooGenStr(ht), pairStr))
		}
	}
	return strings.Join(out, ";")
}

func TestPhase10CuckooDiff(t *testing.T) {
	type trace struct {
		name                   string
		n, gN, gD, sN, sD, mod int
		ops                    []string
	}
	enc := func(gen, pos uint64) string { return strconv.FormatUint((gen<<32)|pos, 10) }

	// Build a grow-and-shrink trace: n=256, growAt=1/16 (16 elements -> grows to 512),
	// shrinkAt=1/32 (16 -> deletes below 16 on 512 shrinks back to 256!).
	growShrinkOps := make([]string, 0, 60)
	for i := 1; i <= 18; i++ {
		growShrinkOps = append(growShrinkOps, fmt.Sprintf("I:%d:%d", i, i*10))
	}
	growShrinkOps = append(growShrinkOps, "L", "SNAP", "SCF:17")
	for i := 1; i <= 5; i++ {
		growShrinkOps = append(growShrinkOps, fmt.Sprintf("D:%d", i), "L")
	}
	growShrinkOps = append(growShrinkOps, "SNAP", "SC:"+enc(0, 5)+":10", "SC:"+enc(1, 5)+":10", "SC:"+enc(2, 5)+":10")

	// Forced kick-chain & rollback trace with colliding cluster hashes (mode 1: 8 distinct
	// hashes with identical nibbles -> at most 8 slots at size 256; inserting 9 forces resize!).
	kickOps := []string{
		"I:0:1", "I:1:2", "I:2:3", "I:3:4", "I:4:5", "I:5:6", "I:6:7", "I:7:8", "SNAP",
		"I:8:9", "L", "SNAP", // 9th key in same 8-slot cluster triggers kick-limit rollback & forced resize -> panics on mode 1!
	}

	traces := []trace{
		{
			name: "hash0_legal_and_second_hash0_rollback_panic",
			n:    5, gN: 0, gD: 1, sN: 0, sD: 1, mod: 2, // all hash == 0
			ops: []string{
				"L", "S:1", "D:1", "SNAP",
				"I:1:100", "S:1", "I:1:200", "S:1", "SNAP", // legal hash 0 + in-place replace!
				"I:2:300", "SNAP", // 2nd distinct key with hash 0 -> fails & rolls back (only 1 slot 0)!
				"D:1", "L", "SNAP",
			},
		},
		{
			name: "grow_shrink_hysteresis_and_scan_stale_gen",
			n:    5, gN: 1, gD: 16, sN: 1, sD: 20, mod: 0, // sAt=1/20 > gAt/2=1/32 -> clamped to 1/32!
			ops: growShrinkOps,
		},
		{
			name: "kick_chain_cluster_rollback",
			n:    5, gN: 85, gD: 100, sN: 20, sD: 100, mod: 1,
			ops: kickOps,
		},
		{
			name: "batches_clone_equal_walk_truncate",
			n:    300, gN: 0, gD: 1, sN: 0, sD: 1, mod: 0, // nextPow2(300) == 512
			ops: []string{
				"L",
				"IS:1=10,2=20,3=30,4=40,2=25,5=50", "SNAP",
				"CS:1,2,5", "CS:1,99", "CA:99,3", "CA:99,100",
				"WK:3", "CL:6:60", "CL:2:299",
				"EQS:1=0,2=0,3=0,4=0,5=0", "EQS:1=0,2=0,3=0,4=0,99=0",
				"DF:2:0", "SNAP",
				"DS:1,5,99", "SNAP",
				"T", "L", "SNAP",
				"I:7:70", "SC:0:0", "SC:0:999", "SNAP",
			},
		},
	}

	// 12 randomized traces under mode 0 (spread) and mode 3 (small-pair collisions -> heavy kicks).
	for i := 0; i < 12; i++ {
		rng := rand.New(rand.NewSource(int64(10100 + i)))
		ops := make([]string, 0, 90)
		mode := 0
		if i%3 == 0 {
			mode = 3
		}
		keyRange := 40
		if mode == 3 {
			keyRange = 12 // stays within 16 distinct hashes -> exercises kick chains without panicking
		}
		for s := 0; s < 80; s++ {
			k := rng.Intn(keyRange)
			switch rng.Intn(7) {
			case 0, 1, 2:
				ops = append(ops, fmt.Sprintf("I:%d:%d", k, s+1))
			case 3:
				ops = append(ops, fmt.Sprintf("S:%d", k))
			case 4:
				ops = append(ops, fmt.Sprintf("D:%d", k))
			case 5:
				ops = append(ops, fmt.Sprintf("C:%d", k))
			case 6:
				if s%14 == 0 {
					ops = append(ops, "SNAP")
				} else {
					ops = append(ops, fmt.Sprintf("WK:%d", k))
				}
			}
		}
		ops = append(ops, "L", "SCF:25", "SNAP")
		traces = append(traces, trace{
			name: fmt.Sprintf("rand_%d_m%d", i, mode),
			n:    5, gN: 1, gD: 8, sN: 1, sD: 32, mod: mode,
			ops: ops,
		})
	}

	runs := make([][]string, len(traces))
	for i, tr := range traces {
		args := []string{
			"cuckoo", strconv.Itoa(tr.n),
			strconv.Itoa(tr.gN), strconv.Itoa(tr.gD),
			strconv.Itoa(tr.sN), strconv.Itoa(tr.sD),
			strconv.Itoa(tr.mod),
		}
		args = append(args, tr.ops...)
		runs[i] = args
	}
	gotDafny := p10RunMany(t, runs)
	for i, tr := range traces {
		wantGo := runGoCuckoo(tr.n, tr.gN, tr.gD, tr.sN, tr.sD, tr.mod, tr.ops)
		if gotDafny[i] != wantGo {
			t.Errorf("cuckoo trace %s:\n  dafny: %s\n  go:    %s", tr.name, gotDafny[i], wantGo)
		}
	}
}

// -----------------------------------------------------------------------------
// 2. HashSet differential test
// -----------------------------------------------------------------------------

func runGoHashSet(mode int, ops []string) string {
	a := hash_set.NewHashSetFunc(p10KVEq, p10HashNat(mode))
	b := hash_set.NewHashSetFunc(p10KVEq, p10HashNat(mode))
	var z hash_set.HashSet[p10KV]
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "IA":
			out = append(out, p10Bool(a.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})))
		case "IB":
			out = append(out, p10Bool(b.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})))
		case "DA":
			out = append(out, p10Bool(a.Delete(p10KV{k: p10Atoi(parts[1])})))
		case "DB":
			out = append(out, p10Bool(b.Delete(p10KV{k: p10Atoi(parts[1])})))
		case "CA":
			out = append(out, p10Bool(a.Contains(p10KV{k: p10Atoi(parts[1])})))
		case "DF":
			m, r := p10Atoi(parts[1]), p10Atoi(parts[2])
			out = append(out, p10Bool(a.DeleteFunc(func(x p10KV) bool { return p10ModPos(x.k, m) == r })))
		case "REL":
			out = append(out, fmt.Sprintf("%s:%s:%s:%s:%s:%s",
				p10Bool(a.Equal(b)), p10Bool(a.IsSubsetOf(b)), p10Bool(a.IsProperSubsetOf(b)),
				p10Bool(a.IsSupersetOf(b)), p10Bool(a.IsProperSupersetOf(b)), p10Bool(a.IsDisjointWith(b))))
		case "ALG":
			u := hash_set.UnionOf(a, b)
			inter := hash_set.IntersectionOf(a, b)
			diff := hash_set.DifferenceOf(a, b)
			sym := hash_set.SymmetricDifferenceOf(a, b)
			out = append(out, fmt.Sprintf("%s|%s|%s|%s",
				p10KVSeqStr(p10SortKVs(u.Slice())),
				p10KVSeqStr(p10SortKVs(inter.Slice())),
				p10KVSeqStr(p10SortKVs(diff.Slice())),
				p10KVSeqStr(p10SortKVs(sym.Slice()))))
		case "ADOPT_U":
			z.Union(a, b)
			out = append(out, p10KVSeqStr(p10SortKVs(z.Slice())))
		case "SELF_U":
			a.Union(a, a)
			out = append(out, p10KVSeqStr(p10SortKVs(a.Slice())))
		case "SELF_M":
			a.Minus(a, a)
			out = append(out, p10KVSeqStr(p10SortKVs(a.Slice())))
		case "SNAP":
			out = append(out, fmt.Sprintf("%s|%s|%s",
				p10KVSeqStr(p10SortKVs(a.Slice())),
				p10KVSeqStr(p10SortKVs(b.Slice())),
				p10KVSeqStr(p10SortKVs(z.Slice()))))
		}
	}
	return strings.Join(out, ";")
}

func TestPhase10HashSetDiff(t *testing.T) {
	type trace struct {
		name string
		mode int
		ops  []string
	}
	traces := []trace{
		{
			name: "algebra_relations_adoption_and_aliasing",
			mode: 1,
			ops: []string{
				"REL", "ALG", "ADOPT_U",
				"IA:1:10", "IA:2:20", "IA:3:30",
				"IB:2:200", "IB:3:300", "IB:4:400",
				"REL", "ALG", "ADOPT_U", "SNAP",
				"DA:1", "REL", "ALG",
				"DB:4", "REL",
				"SELF_U", "SNAP",
				"SELF_M", "REL", "SNAP",
				"IA:5:50", "IA:6:60", "DF:2:0", "SNAP",
			},
		},
	}
	for i := 0; i < 8; i++ {
		rng := rand.New(rand.NewSource(int64(10200 + i)))
		var ops []string
		for s := 0; s < 50; s++ {
			k := rng.Intn(12)
			switch rng.Intn(9) {
			case 0, 1:
				ops = append(ops, fmt.Sprintf("IA:%d:%d", k, s))
			case 2, 3:
				ops = append(ops, fmt.Sprintf("IB:%d:%d", k, s))
			case 4:
				ops = append(ops, fmt.Sprintf("DA:%d", k))
			case 5:
				ops = append(ops, fmt.Sprintf("DB:%d", k))
			case 6:
				ops = append(ops, "REL")
			case 7:
				ops = append(ops, "ALG")
			case 8:
				ops = append(ops, "ADOPT_U")
			}
		}
		ops = append(ops, "REL", "ALG", "SNAP")
		traces = append(traces, trace{name: fmt.Sprintf("rand_%d", i), mode: i % 3, ops: ops})
	}

	runs := make([][]string, len(traces))
	for i, tr := range traces {
		runs[i] = append([]string{"hset", strconv.Itoa(tr.mode)}, tr.ops...)
	}
	gotDafny := p10RunMany(t, runs)
	for i, tr := range traces {
		wantGo := runGoHashSet(tr.mode, tr.ops)
		if gotDafny[i] != wantGo {
			t.Errorf("hash_set trace %s:\n  dafny: %s\n  go:    %s", tr.name, gotDafny[i], wantGo)
		}
	}
}

// -----------------------------------------------------------------------------
// 3. SetView & MutableView differential tests
// -----------------------------------------------------------------------------

func runGoSetView(kind string, ops []string) string {
	left := hash_set.NewHashSetFunc(p10KVEq, p10HashNat(2))
	right := hash_set.NewHashSetFunc(p10KVEq, p10HashNat(2))
	var view *set_view.SetView[p10KV]
	switch kind {
	case "U":
		view = set_view.Union[p10KV](left, right)
	case "I":
		view = set_view.Intersection[p10KV](left, right)
	case "D":
		view = set_view.Difference[p10KV](left, right)
	default:
		view = set_view.SymmetricDifference[p10KV](left, right)
	}
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "IL":
			out = append(out, p10Bool(left.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})))
		case "IR":
			out = append(out, p10Bool(right.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})))
		case "DL":
			out = append(out, p10Bool(left.Delete(p10KV{k: p10Atoi(parts[1])})))
		case "DR":
			out = append(out, p10Bool(right.Delete(p10KV{k: p10Atoi(parts[1])})))
		case "C":
			out = append(out, p10Bool(view.Contains(p10KV{k: p10Atoi(parts[1])})))
		case "SNAP":
			var items []p10KV
			for v := range view.All() {
				items = append(items, v)
			}
			out = append(out, fmt.Sprintf("%d:%s|%s", view.Len(), p10Bool(view.IsEmpty()), p10KVSeqStr(p10SortKVs(items))))
		}
	}
	return strings.Join(out, ";")
}

func runGoMutableView(filtered bool, lo, hi int, ops []string) string {
	backing := hash_set.NewHashSetFunc(p10KVEq, p10HashNat(2))
	var view *set_view.MutableView[p10KV]
	if filtered {
		view = set_view.Filter[p10KV](backing, func(x p10KV) bool { return lo <= x.k && x.k <= hi })
	} else {
		view = set_view.Wrap[p10KV](backing)
	}
	var out []string
	for _, op := range ops {
		parts := strings.Split(op, ":")
		switch parts[0] {
		case "BI":
			out = append(out, p10Bool(backing.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})))
		case "I":
			added, err := view.Insert(p10KV{k: p10Atoi(parts[1]), v: p10Atoi(parts[2])})
			out = append(out, p10Bool(added)+":"+p10Bool(err != nil))
		case "D":
			out = append(out, p10Bool(view.Delete(p10KV{k: p10Atoi(parts[1])})))
		case "C":
			out = append(out, p10Bool(view.Contains(p10KV{k: p10Atoi(parts[1])})))
		case "T":
			view.Truncate()
			out = append(out, "ok")
		case "SNAP":
			var vm []p10KV
			for v := range view.All() {
				vm = append(vm, v)
			}
			out = append(out, fmt.Sprintf("%d:%s|%s|%s",
				view.Len(), p10Bool(view.IsEmpty()),
				p10KVSeqStr(p10SortKVs(vm)), p10KVSeqStr(p10SortKVs(backing.Slice()))))
		}
	}
	return strings.Join(out, ";")
}

func TestPhase10SetViewDiff(t *testing.T) {
	// Algebraic views across all 4 kinds.
	ops := []string{
		"SNAP", "C:1",
		"IL:1:10", "IL:2:20", "IL:3:30", "SNAP",
		"IR:2:20", "IR:3:30", "IR:4:40", "SNAP",
		"C:1", "C:2", "C:4", "C:9",
		"DL:2", "DR:4", "SNAP",
		"IR:1:10", "SNAP",
	}
	kinds := []string{"U", "I", "D", "SD"}
	runs := make([][]string, 0, 8)
	for _, k := range kinds {
		runs = append(runs, append([]string{"sview", k}, ops...))
	}

	// MutableView: unfiltered Wrap and filtered [0..5] with live backing mutations.
	mOps := []string{
		"SNAP",
		"BI:-2:1", "BI:2:2", "BI:8:3", "SNAP",
		"I:-1:4", "I:3:5", "I:3:6", "I:9:7", "SNAP",
		"C:-2", "C:2", "C:3", "C:8",
		"D:-2", "D:8", "D:2", "SNAP", // D:-2 and D:8 must NOT delete hidden elements in filtered view!
		"T", "SNAP", // filtered Truncate deletes only [0..5], preserving -2 and 8!
	}
	runs = append(runs, append([]string{"mview", "W", "0", "0"}, mOps...))
	runs = append(runs, append([]string{"mview", "F", "0", "5"}, mOps...))

	gotDafny := p10RunMany(t, runs)
	for i, k := range kinds {
		want := runGoSetView(k, ops)
		if gotDafny[i] != want {
			t.Errorf("set_view kind %s:\n  dafny: %s\n  go:    %s", k, gotDafny[i], want)
		}
	}
	if want := runGoMutableView(false, 0, 0, mOps); gotDafny[4] != want {
		t.Errorf("mutable_view Wrap:\n  dafny: %s\n  go:    %s", gotDafny[4], want)
	}
	if want := runGoMutableView(true, 0, 5, mOps); gotDafny[5] != want {
		t.Errorf("mutable_view Filter[0..5]:\n  dafny: %s\n  go:    %s", gotDafny[5], want)
	}
}

// -----------------------------------------------------------------------------
// 4. SetUtil differential test
// -----------------------------------------------------------------------------

func TestPhase10SetUtilDiff(t *testing.T) {
	type cartCase struct {
		lim    int
		inputs [][]int
	}
	cartCases := []cartCase{
		{-1, nil},
		{0, nil},
		{-1, [][]int{{1, 2}, {}}},
		{-1, [][]int{{1, 2}, {3, 4}}},
		{2, [][]int{{1, 2}, {3, 4}}},
		{-1, [][]int{{1, 2}, {10}, {7, 8, 9}}},
		{4, [][]int{{1, 2, 3}, {4, 5}}},
	}
	type powCase struct {
		lim  int
		vals []int
	}
	powCases := []powCase{
		{-1, nil},
		{0, []int{1, 2}},
		{-1, []int{10}},
		{-1, []int{1, 2, 3}},
		{5, []int{1, 2, 3}},
		{-1, []int{4, 5, 6, 7}},
	}

	var runs [][]string
	for _, c := range cartCases {
		args := []string{"sutil", "cart", strconv.Itoa(c.lim)}
		for _, in := range c.inputs {
			args = append(args, p10IntSeqStr(in))
		}
		runs = append(runs, args)
	}
	for _, p := range powCases {
		runs = append(runs, []string{"sutil", "pow", strconv.Itoa(p.lim), p10IntSeqStr(p.vals)})
	}

	gotDafny := p10RunMany(t, runs)
	idx := 0
	for _, c := range cartCases {
		var tuples [][]int
		for tup := range set_util.Cartesian(c.inputs...) {
			if c.lim >= 0 && len(tuples) >= c.lim {
				break
			}
			tuples = append(tuples, tup)
		}
		want := p10IntSeqsStr(tuples)
		if gotDafny[idx] != want {
			t.Errorf("Cartesian(lim=%d, %v):\n  dafny: %s\n  go:    %s", c.lim, c.inputs, gotDafny[idx], want)
		}
		idx++
	}
	for _, p := range powCases {
		var subs [][]int
		for sub := range set_util.PowerSet(p.vals) {
			if p.lim >= 0 && len(subs) >= p.lim {
				break
			}
			subs = append(subs, sub)
		}
		want := p10IntSeqsStr(subs)
		if gotDafny[idx] != want {
			t.Errorf("PowerSet(lim=%d, %v):\n  dafny: %s\n  go:    %s", p.lim, p.vals, gotDafny[idx], want)
		}
		idx++
	}
}

// -----------------------------------------------------------------------------
// 5. MapUtil differential test
// -----------------------------------------------------------------------------

func formatIntMap(m map[int]int) string {
	if len(m) == 0 {
		return "-"
	}
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	parts := make([]string, len(ks))
	for i, k := range ks {
		parts[i] = fmt.Sprintf("%d=%d", k, m[k])
	}
	return strings.Join(parts, ",")
}

func formatDiffMap(m map[int]map_util.ValueDifference[int]) string {
	if len(m) == 0 {
		return "-"
	}
	ks := make([]int, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Ints(ks)
	parts := make([]string, len(ks))
	for i, k := range ks {
		parts[i] = fmt.Sprintf("%d=%d/%d", k, m[k].Left, m[k].Right)
	}
	return strings.Join(parts, ",")
}

func TestPhase10MapUtilDiff(t *testing.T) {
	uidxCases := []string{
		"-",
		"1=10",
		"3=30,1=10,2=20",
		"1=10,2=20,1=99", // duplicate key -> error!
		"-5=1,0=2,5=3",
	}
	diffCases := [][2]string{
		{"-", "-"},
		{"1=10,2=20", "-"},
		{"-", "2=20,3=30"},
		{"1=10,2=20,3=30", "2=20,3=99,4=40"},
		{"-1=5,0=0,7=7,8=8", "-1=5,0=1,8=8,9=9"},
	}

	var runs [][]string
	for _, s := range uidxCases {
		runs = append(runs, []string{"mutil", "uidx", s})
	}
	for _, d := range diffCases {
		runs = append(runs, []string{"mutil", "diff", d[0], d[1]})
	}
	gotDafny := p10RunMany(t, runs)

	idx := 0
	for _, s := range uidxCases {
		kvs := p10ParseKVs(s)
		m, err := map_util.UniqueIndex(kvs, func(x p10KV) int { return x.k })
		want := "0|_"
		if err == nil {
			var got []p10KV
			for v := range m.Values() {
				got = append(got, v)
			}
			want = "1|" + p10KVSeqStr(p10SortKVs(got))
		}
		if gotDafny[idx] != want {
			t.Errorf("UniqueIndex(%s):\n  dafny: %s\n  go:    %s", s, gotDafny[idx], want)
		}
		idx++
	}
	for _, d := range diffCases {
		lm := map[int]int{}
		for _, kv := range p10ParseKVs(d[0]) {
			lm[kv.k] = kv.v
		}
		rm := map[int]int{}
		for _, kv := range p10ParseKVs(d[1]) {
			rm[kv.k] = kv.v
		}
		res := map_util.Difference(lm, rm)
		want := fmt.Sprintf("%s;%s;%s;%s",
			formatIntMap(res.Common), formatDiffMap(res.Differing),
			formatIntMap(res.LeftOnly), formatIntMap(res.RightOnly))
		if gotDafny[idx] != want {
			t.Errorf("Difference(%s, %s):\n  dafny: %s\n  go:    %s", d[0], d[1], gotDafny[idx], want)
		}
		idx++
	}
}

// -----------------------------------------------------------------------------
// 6. IterUtil differential test
// -----------------------------------------------------------------------------

func TestPhase10IterUtilDiff(t *testing.T) {
	type opsCase struct {
		a, b      []int
		k, partSz int
	}
	opsCases := []opsCase{
		{nil, nil, 0, 2},
		{[]int{42}, nil, 0, 1},
		{[]int{10, 20}, []int{10, 30}, 1, 2},
		{[]int{1, 2, 3}, []int{1, 2, 3}, 2, 2},
		{[]int{1, 2, 3, 4, 5}, []int{2, 4, 6}, 3, 3},
		{[]int{-2, 0, 2, 1, 1, 3}, []int{3, -2}, 10, 4},
	}
	type peekCase struct {
		src  []int
		cmds []string
	}
	peekCases := []peekCase{
		{nil, []string{"P", "N", "C", "C"}},
		{[]int{10, 20, 30}, []string{"P", "P", "N", "N", "P", "C", "P", "N", "C"}},
		{[]int{7, 8}, []string{"N", "P", "P", "N", "P", "N", "C"}},
	}

	var runs [][]string
	for _, c := range opsCases {
		runs = append(runs, []string{"iutil", "ops", p10IntSeqStr(c.a), p10IntSeqStr(c.b), strconv.Itoa(c.k), strconv.Itoa(c.partSz)})
	}
	for _, p := range peekCases {
		args := []string{"iutil", "peek", p10IntSeqStr(p.src)}
		args = append(args, p.cmds...)
		runs = append(runs, args)
	}
	gotDafny := p10RunMany(t, runs)

	optStr := func(v int, ok bool) string {
		if !ok {
			return "_"
		}
		return strconv.Itoa(v)
	}
	idx := 0
	for _, c := range opsCases {
		cat := iter_util.ToSlice(iter_util.Concat(iter_util.FromSlice(c.a), iter_util.FromSlice(c.b)))
		flt := iter_util.ToSlice(iter_util.Filter(iter_util.FromSlice(cat), func(x int) bool { return x%2 == 0 }))
		mapped := iter_util.ToSlice(iter_util.Map(iter_util.FromSlice(cat), func(x int) int { return x*3 + 1 }))
		pulled := 0
		counted := func(yield func(int) bool) {
			for _, v := range cat {
				pulled++
				if !yield(v) {
					return
				}
			}
		}
		tk := iter_util.ToSlice(iter_util.Take(counted, c.k))
		sk := iter_util.ToSlice(iter_util.Skip(iter_util.FromSlice(cat), c.k))
		parts := iter_util.ToSlice(iter_util.Partition(iter_util.FromSlice(cat), c.partSz))
		fr := iter_util.Frequency(iter_util.FromSlice(cat))
		eqSame := iter_util.ElementsEqual(iter_util.FromSlice(c.a), iter_util.FromSlice(c.b))
		fst, fstOK := iter_util.First(iter_util.FromSlice(c.a))
		lst, lstOK := iter_util.Last(iter_util.FromSlice(c.a))
		onlPulled := 0
		countedA := func(yield func(int) bool) {
			for _, v := range c.a {
				onlPulled++
				if !yield(v) {
					return
				}
			}
		}
		onl, onlOK := iter_util.Only(countedA)
		atV, atOK := iter_util.At(iter_util.FromSlice(c.a), c.k)
		atNeg, atNegOK := iter_util.At(iter_util.FromSlice(c.a), -1)
		emp := iter_util.IsEmpty(iter_util.FromSlice(c.a))
		ln := iter_util.Len(iter_util.FromSlice(c.a))
		want := fmt.Sprintf("%s;%s;%s;%s:%d;%s;%s;%s;%s;%s:%s:%s/%d:%s:%s:%s:%d",
			p10IntSeqStr(cat), p10IntSeqStr(flt), p10IntSeqStr(mapped),
			p10IntSeqStr(tk), pulled, p10IntSeqStr(sk),
			p10IntSeqsStr(parts), formatIntMap(fr), p10Bool(eqSame),
			optStr(fst, fstOK), optStr(lst, lstOK), optStr(onl, onlOK), onlPulled,
			optStr(atV, atOK), optStr(atNeg, atNegOK), p10Bool(emp), ln)
		if gotDafny[idx] != want {
			t.Errorf("iter_util ops case %d:\n  dafny: %s\n  go:    %s", idx, gotDafny[idx], want)
		}
		idx++
	}
	for _, p := range peekCases {
		cur := iter_util.NewPeeking(slices.Values(p.src))
		var out []string
		for _, cmd := range p.cmds {
			switch cmd {
			case "P":
				v, ok := cur.Peek()
				out = append(out, optStr(v, ok))
			case "N":
				v, ok := cur.Next()
				out = append(out, optStr(v, ok))
			case "C":
				cur.Close()
				out = append(out, "C:1")
			}
		}
		cur.Close()
		want := strings.Join(out, ";")
		if gotDafny[idx] != want {
			t.Errorf("iter_util peek(%v, %v):\n  dafny: %s\n  go:    %s", p.src, p.cmds, gotDafny[idx], want)
		}
		idx++
	}
}

// -----------------------------------------------------------------------------
// 7. GLib differential test
// -----------------------------------------------------------------------------

func TestPhase10GLibDiff(t *testing.T) {
	type sliceCase struct {
		s      []int
		needle int
		pos    int
	}
	sliceCases := []sliceCase{
		{nil, 3, 0},
		{[]int{5}, 5, 0},
		{[]int{3, 1, 4, 1, 5, 9, 2, 6, 5}, 5, 2},
		{[]int{-4, -1, -4, 0, 2, -1}, -4, -1},
		{[]int{2, 2, 2}, 2, 5},
	}
	type geomCase struct {
		ax, ay, bx, by, cx, cy int
		rx0, ry0, rx1, ry1     int
	}
	geomCases := []geomCase{
		{0, 0, 1, 0, 0, 1, 0, 0, 5, 5},     // CCW +1, inside xmin/ymin boundary
		{5, 3, 1, 0, 0, 1, 0, 0, 5, 5},     // on xmax closed boundary
		{0, 0, 0, 1, 1, 0, 2, 2, 5, 5},     // CW -1, outside corner
		{1, 1, 2, 2, 3, 3, 0, 0, 2, 2},     // collinear 0
		{0, 0, 3, 4, 3, 4, -2, -2, 2, 2},   // degenerate b == c -> CCW 0
		{0, 0, -2, 0, 2, 0, 5, 5, 1, 1},    // horizontal polar + inverted rect!
		{2, 3, 2, -1, -4, 3, 1, 1, 4, 4},   // upper vs lower half-plane polar
		{-3, -4, 1, 2, -5, -1, 0, 0, 3, 3}, // negative coords
	}

	var runs [][]string
	for _, c := range sliceCases {
		runs = append(runs, []string{"glib", "slice", p10IntSeqStr(c.s), strconv.Itoa(c.needle), strconv.Itoa(c.pos)})
	}
	for _, g := range geomCases {
		runs = append(runs, []string{
			"glib", "geom",
			strconv.Itoa(g.ax), strconv.Itoa(g.ay),
			strconv.Itoa(g.bx), strconv.Itoa(g.by),
			strconv.Itoa(g.cx), strconv.Itoa(g.cy),
			strconv.Itoa(g.rx0), strconv.Itoa(g.ry0),
			strconv.Itoa(g.rx1), strconv.Itoa(g.ry1),
		})
	}
	gotDafny := p10RunMany(t, runs)

	idx := 0
	for _, c := range sliceCases {
		want := fmt.Sprintf("%d;%d;%d;%s;%s;%s;%s;%d;%d",
			g_lib.MinArray(c.s), g_lib.MaxArray(c.s), g_lib.LocationInArray(c.s, c.needle),
			p10Bool(g_lib.InArray(c.s, c.needle)),
			p10IntSeqStr(g_lib.RemoveAt(c.s, c.pos)),
			p10IntSeqStr(g_lib.RemoveComparable(c.s, c.needle)),
			p10IntSeqStr(g_lib.Unique(c.s)),
			g_lib.Pow(c.needle, c.pos),
			g_lib.Abs(c.needle))
		if gotDafny[idx] != want {
			t.Errorf("g_lib slice case %d:\n  dafny: %s\n  go:    %s", idx, gotDafny[idx], want)
		}
		idx++
	}
	for _, g := range geomCases {
		a := g_lib.Point2D{X: float64(g.ax), Y: float64(g.ay)}
		b := g_lib.Point2D{X: float64(g.bx), Y: float64(g.by)}
		c := g_lib.Point2D{X: float64(g.cx), Y: float64(g.cy)}
		r := g_lib.RectHV{Xmin: float64(g.rx0), Ymin: float64(g.ry0), Xmax: float64(g.rx1), Ymax: float64(g.ry1)}
		r2 := g_lib.RectHV{Xmin: float64(g.bx), Ymin: float64(g.by), Xmax: float64(g.cx), Ymax: float64(g.cy)}
		want := fmt.Sprintf("%d;%d;%d;%d;%d;%d;%s;%s;%d",
			int(a.DistanceSquaredTo(b)),
			int(g_lib.Area2(a, b, c)),
			g_lib.CompareXY(a, b),
			g_lib.CompareYX(a, b),
			g_lib.CCW(a, b, c),
			a.PolarOrder()(b, c),
			p10Bool(r.Contains(a)),
			p10Bool(r.Intersects(r2)),
			int(r.DistanceSquaredTo(a)))
		if gotDafny[idx] != want {
			t.Errorf("g_lib geom case %d:\n  dafny: %s\n  go:    %s", idx, gotDafny[idx], want)
		}
		idx++
	}
}

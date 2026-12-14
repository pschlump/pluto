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

	"github.com/pschlump/pluto/binary_search_st"
	"github.com/pschlump/pluto/fenwick_tree"
	"github.com/pschlump/pluto/range_map"
	"github.com/pschlump/pluto/range_set"
	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/segment_tree"
	"github.com/pschlump/pluto/sparse_vector"
)

var (
	p7Once   sync.Once
	p7Bin    string
	p7Prefix []string
	p7Err    error
)

func buildPhase7Driver(t *testing.T) (string, []string) {
	t.Helper()
	p7Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p7Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p7-*")
		if err != nil {
			p7Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase7_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase7_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p7Err = fmt.Errorf("dafny build --target:cs phase7_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p7Bin = dotnetBin
			p7Prefix = []string{outBase + ".dll"}
			return
		}
		p7Bin = outBase
	})
	if p7Err != nil {
		if _, ok := p7Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p7Err)
		}
		t.Fatal(p7Err)
	}
	return p7Bin, p7Prefix
}

// The driver's printing, in Go.

func p7Flag(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func p7Value(v int, found bool) string {
	if found {
		return strconv.Itoa(v)
	}
	return "_"
}

func p7Pair(k, v int, found bool) string {
	if found {
		return fmt.Sprintf("%d:%d", k, v)
	}
	return "_"
}

func p7Ints(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// p7Signed is what the range tests instantiate.
type p7Signed interface {
	~int | ~int8
}

// p7FormatRange prints a range as the driver does: [3,7), (3,7], (-inf,7],
// [3,+inf), (-inf,+inf).
func p7FormatRange[T p7Signed](r ranges.Range[T]) string {
	var b strings.Builder
	lower, lowerBound, hasLower := r.LowerBound()
	upper, upperBound, hasUpper := r.UpperBound()
	if hasLower {
		if lowerBound == ranges.OpenBound {
			b.WriteString("(")
		} else {
			b.WriteString("[")
		}
		fmt.Fprint(&b, lower)
	} else {
		b.WriteString("(-inf")
	}
	b.WriteString(",")
	if hasUpper {
		fmt.Fprint(&b, upper)
		if upperBound == ranges.OpenBound {
			b.WriteString(")")
		} else {
			b.WriteString("]")
		}
	} else {
		b.WriteString("+inf)")
	}
	return b.String()
}

// p7Range builds the range of kind K: C [a,b], H [a,b), J (a,b], O (a,b),
// G [a,+inf), g (a,+inf), L (-inf,b], l (-inf,b), A (-inf,+inf) — the
// validating constructors the Dafny driver calls.
func p7Range[T p7Signed](kind string, a, b T) ranges.Range[T] {
	switch kind {
	case "C":
		return ranges.Closed[T](a, b)
	case "H":
		return ranges.ClosedOpen[T](a, b)
	case "J":
		return ranges.OpenClosed[T](a, b)
	case "O":
		return ranges.Open[T](a, b)
	case "G":
		return ranges.AtLeast[T](a)
	case "g":
		return ranges.GreaterThan[T](a)
	case "L":
		return ranges.AtMost[T](b)
	case "l":
		return ranges.LessThan[T](b)
	}
	return ranges.All[T]()
}

// p7RangeOK reports whether the validating constructors accept the range:
// the ends in order, and not equal and open on both sides.  [a,a) and
// (a,a] are accepted — and empty.
func p7RangeOK[T p7Signed](kind string, a, b T) bool {
	switch kind {
	case "C", "H", "J", "O":
		return a < b || (a == b && kind != "O")
	case "G", "g", "L", "l", "A":
		return true
	}
	return false
}

func p7Clamp[T p7Signed](v, lo, hi T) T {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

var p7Kinds = []string{"C", "H", "J", "O", "G", "g", "L", "l", "A"}

// p7RangeArgs returns the driver's three arguments for a random range of a
// random kind with its ends in lo..hi, or nil for one the constructors
// reject (which is not an operation).
func p7RangeArgs(r *rand.Rand, lo, hi int) []string {
	kind := p7Kinds[r.Intn(len(p7Kinds))]
	end := func() int { return r.Intn(hi-lo+1) + lo }
	switch kind {
	case "A":
		return []string{"A", "0", "0"}
	case "G", "g":
		return []string{kind, strconv.Itoa(end()), "0"}
	case "L", "l":
		return []string{kind, "0", strconv.Itoa(end())}
	}
	a, b := end(), end()
	if a > b || (a == b && r.Intn(2) == 0) {
		a, b = b, a
	}
	if !p7RangeOK(kind, a, b) {
		return nil
	}
	return []string{kind, strconv.Itoa(a), strconv.Itoa(b)}
}

// p7Domain is the checked domain lo..hi, as the Dafny model's Dom(lo, hi).
func p7Domain[T p7Signed](lo, hi T) ranges.DiscreteDomain[T] {
	var zero T
	return ranges.DiscreteDomain[T]{
		NextFunc: func(v T) (T, bool) {
			if v == hi {
				return zero, false
			}
			return v + 1, true
		},
		PrevFunc: func(v T) (T, bool) {
			if v == lo {
				return zero, false
			}
			return v - 1, true
		},
		DistanceFunc: func(a, b T) (uint64, bool) {
			if a > b {
				return 0, false
			}
			return uint64(b - a), true
		},
		MinFunc: func() (T, bool) { return lo, true },
		MaxFunc: func() (T, bool) { return hi, true },
	}
}

// TestBinarySearchSTDifferentialAgainstDafny replays randomized traces over
// the verified symbol table — Put / Get / Delete / Contains / FindMin /
// FindMax / DeleteAtHead / DeleteAtTail / Truncate / Lower / Higher / Floor /
// Ceil / Rank / AtIndex / Span / CountRange / DeleteRange / DeleteFunc and
// the three iterators with early stopping — and compares every result,
// including the half-open index range span computes and how many entries an
// iterator visits before and including the one that refuses it.
func TestBinarySearchSTDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7201))

	fixed := []string{
		"",
		"p 3 5 p 1 4 p 7 2 al g 3 g 9 d 1 mn mx lo 6 hi 6 fl 6 ce 6 rk 5 ai 1 sp 1 7 cr 1 7 dr 5 9 al dh dt al n",
		"mn mx g 1 d 1 dh dt t c 0 al p 2 0 p 2 9 g 2 rk 2 fl 2 ce 2 lo 2 hi 2",
		"p 0 0 p 1 1 p 2 2 p 3 3 p 4 4 p 5 5 va 2 vb 2 vr 1 4 3 vr 9 1 0 al df 2 al df 7 al dr 2 3 al n",
	}
	for ci, line := range fixed {
		var ops []string
		if line != "" {
			ops = strings.Fields(line)
		}
		st := binary_search_st.NewBinarySearchST[int, int]()
		args, out := stTrace(t, st, ops)
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("binary_search_st fixed case %d mismatch:\n  Go:    %s\n  Dafny: %s", ci, got, want)
		}
	}

	for trial := 0; trial < 12; trial++ {
		var ops []string
		key := func() string { return strconv.Itoa(rng.Intn(11) - 3) }
		value := func() string { return strconv.Itoa(rng.Intn(19) - 9) }
		for step := 0; step < 90; step++ {
			switch rng.Intn(100) {
			case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
				ops = append(ops, "p", key(), value())
			case 28, 29:
				ops = append(ops, "g", key())
			case 30, 31, 32:
				ops = append(ops, "d", key())
			case 33, 34:
				ops = append(ops, "c", key())
			case 35:
				ops = append(ops, "mn")
			case 36:
				ops = append(ops, "mx")
			case 37, 38:
				ops = append(ops, "dh")
			case 39, 40:
				ops = append(ops, "dt")
			case 41:
				if step == 60 {
					ops = append(ops, "t")
				}
			case 42, 43:
				ops = append(ops, "lo", key())
			case 44, 45:
				ops = append(ops, "hi", key())
			case 46, 47:
				ops = append(ops, "fl", key())
			case 48, 49:
				ops = append(ops, "ce", key())
			case 50, 51:
				ops = append(ops, "rk", key())
			case 52, 53:
				ops = append(ops, "ai", strconv.Itoa(rng.Intn(12)-1))
			case 54, 55:
				ops = append(ops, "sp", key(), key())
			case 56, 57:
				ops = append(ops, "cr", key(), key())
			case 58, 59, 60:
				ops = append(ops, "dr", key(), key())
			case 61, 62:
				ops = append(ops, "df", strconv.Itoa(1+rng.Intn(5)))
			case 63, 64, 65:
				ops = append(ops, "va", key())
			case 66, 67, 68:
				ops = append(ops, "vb", key())
			case 69, 70, 71:
				ops = append(ops, "vr", key(), key(), key())
			case 72, 73:
				ops = append(ops, "al")
			case 74, 75:
				ops = append(ops, "n")
			}
		}
		ops = append(ops, "al", "n", "mn", "mx", "rk", "0", "ai", "0")
		st := binary_search_st.NewBinarySearchST[int, int]()
		args, out := stTrace(t, st, ops)
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("binary_search_st trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  ops:   %s", trial, got, want, strings.Join(ops, " "))
		}
	}
}

// stTrace applies ops (the driver's grammar) to st, returning the driver's
// arguments and the output it has to print.
func stTrace(t *testing.T, st *binary_search_st.BinarySearchST[int, int], ops []string) ([]string, []string) {
	t.Helper()
	args := []string{"st"}
	var out []string
	i := 0
	next := func() string {
		if i >= len(ops) {
			t.Fatalf("binary_search_st trace ran out of arguments: %s", strings.Join(ops, " "))
		}
		s := ops[i]
		i++
		return s
	}
	num := func(s string) int {
		v, err := strconv.Atoi(s)
		if err != nil {
			t.Fatalf("binary_search_st trace: %v", err)
		}
		return v
	}
	for i < len(ops) {
		switch next() {
		case "p":
			ks, vs := next(), next()
			st.Put(num(ks), num(vs))
			args = append(args, "p", ks, vs)
		case "g":
			ks := next()
			v, ok := st.Get(num(ks))
			args = append(args, "g", ks)
			out = append(out, "g"+p7Value(v, ok))
		case "d":
			ks := next()
			ok := st.Delete(num(ks))
			args = append(args, "d", ks)
			out = append(out, "d"+p7Flag(ok))
		case "c":
			ks := next()
			ok := st.Contains(num(ks))
			args = append(args, "c", ks)
			out = append(out, "c"+p7Flag(ok))
		case "mn":
			k, v, ok := st.FindMin()
			args = append(args, "mn")
			out = append(out, "n"+p7Pair(k, v, ok))
		case "mx":
			k, v, ok := st.FindMax()
			args = append(args, "mx")
			out = append(out, "x"+p7Pair(k, v, ok))
		case "dh":
			ok := st.DeleteAtHead()
			args = append(args, "dh")
			out = append(out, "h"+p7Flag(ok))
		case "dt":
			ok := st.DeleteAtTail()
			args = append(args, "dt")
			out = append(out, "t"+p7Flag(ok))
		case "t":
			st.Truncate()
			args = append(args, "t")
		case "lo", "hi", "fl", "ce":
			op := ops[i-1]
			ks := next()
			var k, v int
			var ok bool
			switch op {
			case "lo":
				k, v, ok = st.Lower(num(ks))
			case "hi":
				k, v, ok = st.Higher(num(ks))
			case "fl":
				k, v, ok = st.Floor(num(ks))
			default:
				k, v, ok = st.Ceil(num(ks))
			}
			args = append(args, op, ks)
			out = append(out, strings.ToUpper(op[:1])+p7Pair(k, v, ok))
		case "rk":
			ks := next()
			rank, ok := st.Rank(num(ks))
			args = append(args, "rk", ks)
			out = append(out, fmt.Sprintf("R%d:%s", rank, p7Flag(ok)))
		case "ai":
			is := next()
			k, v, ok := st.AtIndex(num(is))
			args = append(args, "ai", is)
			out = append(out, "A"+p7Pair(k, v, ok))
		case "sp":
			// span's half-open range [a, b): a keys sort below lo, b sort
			// at or below hi.
			los, his := next(), next()
			lo, hi := num(los), num(his)
			a, b := 0, 0
			for _, k := range st.Keys() {
				if k < lo {
					a++
				}
				if k <= hi {
					b++
				}
			}
			args = append(args, "sp", los, his)
			out = append(out, fmt.Sprintf("S%d:%d", a, b))
		case "cr":
			los, his := next(), next()
			n := st.CountRange(num(los), num(his))
			args = append(args, "cr", los, his)
			out = append(out, fmt.Sprintf("N%d", n))
		case "dr":
			los, his := next(), next()
			deleted := st.DeleteRange(num(los), num(his))
			args = append(args, "dr", los, his)
			out = append(out, fmt.Sprintf("D%d", deleted))
		case "df":
			ms := next()
			m := num(ms)
			deleted := st.DeleteFunc(func(k, v int) bool { return (k+v)%m == 0 })
			args = append(args, "df", ms)
			out = append(out, "X"+p7Flag(deleted))
		case "va", "vb":
			op := ops[i-1]
			ls := next()
			limit := num(ls)
			completed, count := true, 0
			visit := func(k, _ int) bool {
				count++
				if (op == "va" && k > limit) || (op == "vb" && k < limit) {
					completed = false
					return false
				}
				return true
			}
			if op == "va" {
				for k, v := range st.All() {
					if !visit(k, v) {
						break
					}
				}
			} else {
				for k, v := range st.Backward() {
					if !visit(k, v) {
						break
					}
				}
			}
			args = append(args, op, ls)
			tag := "U"
			if op == "vb" {
				tag = "W"
			}
			out = append(out, tag+p7Flag(completed)+":"+strconv.Itoa(count))
		case "vr":
			los, his, ls := next(), next(), next()
			limit := num(ls)
			completed, count := true, 0
			for k, _ := range st.Range(num(los), num(his)) {
				count++
				if k > limit {
					completed = false
					break
				}
			}
			args = append(args, "vr", los, his, ls)
			out = append(out, "V"+p7Flag(completed)+":"+strconv.Itoa(count))
		case "al":
			var parts []string
			for k, v := range st.All() {
				parts = append(parts, fmt.Sprintf("%d:%d", k, v))
			}
			args = append(args, "al")
			out = append(out, "T["+strings.Join(parts, ",")+"]")
		case "n":
			args = append(args, "n")
			out = append(out, "l"+strconv.Itoa(st.Len()))
		default:
			t.Fatalf("binary_search_st trace: unknown op %q", ops[i-1])
		}
	}
	return args, out
}

// TestFenwickTreeDifferentialAgainstDafny replays randomized Add / Sum /
// RangeSum / Value / Set traces — indices in and out of range, negative
// deltas — over trees built from a size and from data, and compares every
// result, including what Sum returns past the end.
func TestFenwickTreeDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7202))

	for trial := 0; trial < 16; trial++ {
		n := 1 + rng.Intn(14)
		var ft *fenwick_tree.FenwickTree[int]
		args := []string{}
		if trial%2 == 0 {
			ft = fenwick_tree.NewFenwickTree[int](n)
			args = append(args, "fw", strconv.Itoa(n))
		} else {
			data := make([]int, n)
			ds := make([]string, n)
			for i := range data {
				data[i] = rng.Intn(19) - 9
				ds[i] = strconv.Itoa(data[i])
			}
			ft = fenwick_tree.NewFenwickTreeFrom[int](data)
			args = append(args, "fwf", strconv.Itoa(n))
			args = append(args, ds...)
		}
		var out []string
		for step := 0; step < 70; step++ {
			index := func() string { return strconv.Itoa(rng.Intn(n+3) - 1) }
			value := func() string { return strconv.Itoa(rng.Intn(19) - 9) }
			switch rng.Intn(10) {
			case 0, 1, 2, 3:
				is, vs := index(), value()
				ok := ft.Add(num7(is), num7(vs))
				args = append(args, "a", is, vs)
				out = append(out, "a"+p7Flag(ok))
			case 4, 5:
				is := index()
				rv := ft.Sum(num7(is))
				args = append(args, "s", is)
				out = append(out, "s"+strconv.Itoa(rv))
			case 6:
				los, his := index(), index()
				rv, ok := ft.RangeSum(num7(los), num7(his))
				args = append(args, "r", los, his)
				out = append(out, fmt.Sprintf("r%d:%s", rv, p7Flag(ok)))
			case 7, 8:
				is := index()
				rv, ok := ft.Value(num7(is))
				args = append(args, "v", is)
				out = append(out, fmt.Sprintf("v%d:%s", rv, p7Flag(ok)))
			case 9:
				is, vs := index(), value()
				ok := ft.Set(num7(is), num7(vs))
				args = append(args, "e", is, vs)
				out = append(out, "e"+p7Flag(ok))
			}
		}
		args = append(args, "n", "m")
		out = append(out, "n"+strconv.Itoa(ft.Len()), "m"+p7Flag(ft.IsEmpty()))
		for i := -1; i <= n; i++ {
			is := strconv.Itoa(i)
			rv, ok := ft.Value(i)
			args = append(args, "v", is)
			out = append(out, fmt.Sprintf("v%d:%s", rv, p7Flag(ok)))
		}
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("fenwick_tree trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}
}

func num7(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

// TestSegmentTreeDifferentialAgainstDafny replays randomized Update / Query /
// Value traces — half-open ranges in and out of order — over sum segment
// trees and compares every result.
func TestSegmentTreeDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7203))

	for trial := 0; trial < 14; trial++ {
		n := 1 + rng.Intn(17)
		data := make([]int, n)
		ds := make([]string, n)
		for i := range data {
			data[i] = rng.Intn(19) - 9
			ds[i] = strconv.Itoa(data[i])
		}
		st := segment_tree.NewSegmentTree[int](data)
		args := append([]string{"sg", strconv.Itoa(n)}, ds...)
		var out []string
		for step := 0; step < 80; step++ {
			index := func() string { return strconv.Itoa(rng.Intn(n+3) - 1) }
			switch rng.Intn(8) {
			case 0, 1, 2, 3:
				is, vs := index(), strconv.Itoa(rng.Intn(19)-9)
				ok := st.Update(num7(is), num7(vs))
				args = append(args, "u", is, vs)
				out = append(out, "u"+p7Flag(ok))
			case 4, 5:
				los, his := index(), index()
				rv, ok := st.Query(num7(los), num7(his))
				args = append(args, "q", los, his)
				out = append(out, fmt.Sprintf("q%d:%s", rv, p7Flag(ok)))
			case 6:
				is := index()
				rv, ok := st.Value(num7(is))
				args = append(args, "v", is)
				out = append(out, fmt.Sprintf("v%d:%s", rv, p7Flag(ok)))
			case 7:
				args = append(args, "n", "m")
				out = append(out, "n"+strconv.Itoa(st.Len()), "m"+p7Flag(st.IsEmpty()))
			}
		}
		for i := -1; i <= n; i++ {
			is := strconv.Itoa(i)
			rv, ok := st.Value(i)
			args = append(args, "v", is)
			out = append(out, fmt.Sprintf("v%d:%s", rv, p7Flag(ok)))
		}
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("segment_tree trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}
}

// TestSparseVectorDifferentialAgainstDafny replays randomized traces over two
// sparse vectors of one dimension — Put / Get / NNz / Dense / Dot with a
// dense vector / DotSparse / Scale / Plus / Axpy (with the other vector, and
// with a vector as its own operand) / Clone — with zero values (which unmap a
// slot) and out-of-range indices, and compares every result.  Self-aliasing
// ends with the self-elimination v.Axpy(-1, v), which unmaps every slot.
func TestSparseVectorDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7204))

	// Hand-traced traces; the first is the package's own TestAxpyAlias witness
	// (self-alias Axpy, then self-elimination), seen through the driver.
	fixed := [][]string{
		{},
		{"px", "0", "1", "px", "2", "3", "px", "3", "-2", "sx", "2", "dnx", "sx", "-1", "dnx", "zx"},
		{"py", "1", "4", "sy", "-3", "dny", "sy", "0", "dny", "zy"},
		{"px", "0", "5", "py", "2", "3", "sx", "2", "sy", "2", "dnx", "dny", "ax", "-1", "dnx", "sx", "-1", "dnx"},
	}
	for ci, ops := range fixed {
		x := sparse_vector.NewSparseVector[int](4)
		y := sparse_vector.NewSparseVector[int](4)
		args, out := svFixedTrace(t, x, y, ops)
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("sparse_vector fixed case %d mismatch:\n  Go:    %s\n  Dafny: %s", ci, got, want)
		}
	}

	for trial := 0; trial < 12; trial++ {
		d := 1 + rng.Intn(9)
		x := sparse_vector.NewSparseVector[int](d)
		y := sparse_vector.NewSparseVector[int](d)
		args := []string{"sv", strconv.Itoa(d)}
		var out []string
		for step := 0; step < 70; step++ {
			index := func() string { return strconv.Itoa(rng.Intn(d+3) - 1) }
			value := func() string { return strconv.Itoa(rng.Intn(7) - 3) }
			switch rng.Intn(16) {
			case 0, 1, 2, 3:
				is, vs := index(), value()
				ok := x.Put(num7(is), num7(vs))
				args = append(args, "px", is, vs)
				out = append(out, "px"+p7Flag(ok))
			case 4, 5, 6:
				is, vs := index(), value()
				ok := y.Put(num7(is), num7(vs))
				args = append(args, "py", is, vs)
				out = append(out, "py"+p7Flag(ok))
			case 7:
				is := index()
				rv, ok := x.Get(num7(is))
				args = append(args, "gx", is)
				out = append(out, fmt.Sprintf("gx%d:%s", rv, p7Flag(ok)))
			case 8:
				is := index()
				rv, ok := y.Get(num7(is))
				args = append(args, "gy", is)
				out = append(out, fmt.Sprintf("gy%d:%s", rv, p7Flag(ok)))
			case 9:
				args = append(args, "zx", "zy")
				out = append(out, "zx"+strconv.Itoa(x.NNz()), "zy"+strconv.Itoa(y.NNz()))
			case 10:
				args = append(args, "dnx", "dny")
				out = append(out, "x"+p7Ints(x.Dense()), "y"+p7Ints(y.Dense()))
			case 11:
				dense := make([]int, d)
				ds := make([]string, d)
				for i := range dense {
					dense[i] = rng.Intn(7) - 3
					ds[i] = strconv.Itoa(dense[i])
				}
				args = append(args, "dt")
				args = append(args, ds...)
				out = append(out, "t"+strconv.Itoa(x.Dot(dense)))
			case 12:
				args = append(args, "ds")
				out = append(out, "s"+strconv.Itoa(x.DotSparse(y)))
			case 13:
				as := strconv.Itoa(rng.Intn(7) - 3)
				args = append(args, "sc", as)
				out = append(out, "c"+p7Ints(x.Scale(num7(as)).Dense()))
			case 14:
				switch rng.Intn(5) {
				case 0:
					args = append(args, "pl")
					out = append(out, "p"+p7Ints(x.Plus(y).Dense()))
				case 1:
					as := strconv.Itoa(rng.Intn(7) - 3)
					x.Axpy(num7(as), y)
					args = append(args, "ax", as)
					out = append(out, "a"+p7Ints(x.Dense()))
				case 2:
					args = append(args, "cl")
					out = append(out, "l"+p7Ints(x.Clone().Dense()))
				case 3:
					// A vector as its own operand: x ← x + α·x.
					as := strconv.Itoa(rng.Intn(5) - 2)
					x.Axpy(num7(as), x)
					args = append(args, "sx", as)
					out = append(out, "sx"+p7Ints(x.Dense()))
				case 4:
					as := strconv.Itoa(rng.Intn(5) - 2)
					y.Axpy(num7(as), y)
					args = append(args, "sy", as)
					out = append(out, "sy"+p7Ints(y.Dense()))
				}
			case 15:
				args = append(args, "dnx")
				out = append(out, "x"+p7Ints(x.Dense()))
			}
		}
		args = append(args, "dnx", "dny", "ds", "cl")
		out = append(out, "x"+p7Ints(x.Dense()), "y"+p7Ints(y.Dense()),
			"s"+strconv.Itoa(x.DotSparse(y)), "l"+p7Ints(x.Clone().Dense()))
		// Self-elimination: v.Axpy(-1, v) is the zero vector, every slot unmapped.
		x.Axpy(-1, x)
		y.Axpy(-1, y)
		args = append(args, "sx", "-1", "sy", "-1", "zx", "zy")
		out = append(out, "sx"+p7Ints(x.Dense()), "sy"+p7Ints(y.Dense()),
			"zx"+strconv.Itoa(x.NNz()), "zy"+strconv.Itoa(y.NNz()))
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("sparse_vector trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}
}

// svFixedTrace applies a hand-traced trace (Put, the two self-aliased Axpys,
// Axpy with the other vector, NNz and Dense) to two vectors of dimension 4,
// returning the driver's arguments and the output it has to print.
func svFixedTrace(t *testing.T, x, y *sparse_vector.SparseVector[int], ops []string) ([]string, []string) {
	t.Helper()
	args := []string{"sv", "4"}
	var out []string
	i := 0
	next := func() string {
		if i >= len(ops) {
			t.Fatalf("sparse_vector trace ran out of arguments: %s", strings.Join(ops, " "))
		}
		s := ops[i]
		i++
		return s
	}
	for i < len(ops) {
		op := next()
		args = append(args, op)
		switch op {
		case "px", "py":
			is, vs := next(), next()
			ok := false
			if op == "px" {
				ok = x.Put(num7(is), num7(vs))
			} else {
				ok = y.Put(num7(is), num7(vs))
			}
			args = append(args, is, vs)
			out = append(out, op+p7Flag(ok))
		case "sx":
			as := next()
			x.Axpy(num7(as), x)
			args = append(args, as)
			out = append(out, op+p7Ints(x.Dense()))
		case "sy":
			as := next()
			y.Axpy(num7(as), y)
			args = append(args, as)
			out = append(out, op+p7Ints(y.Dense()))
		case "ax":
			as := next()
			x.Axpy(num7(as), y)
			args = append(args, as)
			out = append(out, "a"+p7Ints(x.Dense()))
		case "dnx":
			out = append(out, "x"+p7Ints(x.Dense()))
		case "dny":
			out = append(out, "y"+p7Ints(y.Dense()))
		case "zx":
			out = append(out, op+strconv.Itoa(x.NNz()))
		case "zy":
			out = append(out, op+strconv.Itoa(y.NNz()))
		default:
			t.Fatalf("sparse_vector trace: unknown op %q", op)
		}
	}
	return args, out
}

// TestRangesDifferentialAgainstDafny compares pairs of ranges of every kind
// — bounded on both sides, one side, neither, empty forms, and ones the
// constructors reject — on IsEmpty / Contains / Encloses / IsConnected /
// Intersection / Span / Equal, and then the contiguous sets of ranges over
// a small domain, a signed 64-bit one and a signed 8-bit one, on IsEmpty /
// Len / Contains / Rank / All with early stopping / the canonical range.
func TestRangesDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7205))

	// Pairs of ranges.
	for trial := 0; trial < 60; trial++ {
		spec := func() []string {
			kind := p7Kinds[rng.Intn(len(p7Kinds))]
			end := func() int { return rng.Intn(9) - 4 }
			switch kind {
			case "A":
				return []string{"A", "0", "0"}
			case "G", "g":
				return []string{kind, strconv.Itoa(end()), "0"}
			case "L", "l":
				return []string{kind, "0", strconv.Itoa(end())}
			}
			return []string{kind, strconv.Itoa(end()), strconv.Itoa(end())}
		}
		ka, kb := spec(), spec()
		v := rng.Intn(11) - 5
		args := []string{"rg"}
		args = append(args, ka...)
		args = append(args, kb...)
		args = append(args, strconv.Itoa(v))
		out := "x"
		if p7RangeOK(ka[0], num7(ka[1]), num7(ka[2])) && p7RangeOK(kb[0], num7(kb[1]), num7(kb[2])) {
			a := p7Range(ka[0], num7(ka[1]), num7(ka[2]))
			b := p7Range(kb[0], num7(kb[1]), num7(kb[2]))
			out = "e" + p7Flag(a.IsEmpty()) + p7Flag(b.IsEmpty())
			out += ";c" + p7Flag(a.Contains(v)) + p7Flag(b.Contains(v))
			out += ";n" + p7Flag(a.Encloses(b)) + p7Flag(b.Encloses(a))
			connected := a.IsConnected(b)
			out += ";k" + p7Flag(connected)
			if connected {
				out += ";i" + p7FormatRange(a.Intersection(b))
			} else {
				out += ";ix"
			}
			out += ";s" + p7FormatRange(a.Span(b))
			out += ";q" + p7Flag(a.Equal(b))
		}
		if got, want := out, runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("ranges pair trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}

	// Contiguous sets.
	csTrace := func(t *testing.T, lo, hi int, kind string, a, b int, ops []string) ([]string, string) {
		t.Helper()
		args := []string{"cs", strconv.Itoa(lo), strconv.Itoa(hi), kind, strconv.Itoa(a), strconv.Itoa(b)}
		out := "x"
		ca, cb := p7Clamp(a, lo, hi), p7Clamp(b, lo, hi)
		if !p7RangeOK(kind, ca, cb) {
			// The driver reports the rejected range and ignores the rest.
			return append(args, ops...), out
		}
		set := ranges.NewContiguousSet(p7Range(kind, ca, cb), p7Domain(lo, hi))
		var parts []string
		i := 0
		next := func() string {
			s := ops[i]
			i++
			return s
		}
		for i < len(ops) {
			switch next() {
			case "e":
				args = append(args, "e")
				parts = append(parts, "e"+p7Flag(set.IsEmpty()))
			case "l":
				n, ok := set.Len()
				args = append(args, "l")
				parts = append(parts, fmt.Sprintf("l%d:%s", n, p7Flag(ok)))
			case "g":
				args = append(args, "g")
				parts = append(parts, "g"+p7FormatRange(set.Range()))
			case "c":
				vs := next()
				args = append(args, "c", vs)
				parts = append(parts, "c"+p7Flag(set.Contains(p7Clamp(num7(vs), lo, hi))))
			case "r":
				vs := next()
				rank, ok := set.Rank(p7Clamp(num7(vs), lo, hi))
				args = append(args, "r", vs)
				parts = append(parts, fmt.Sprintf("r%d:%s", rank, p7Flag(ok)))
			case "a":
				ls := next()
				limit := p7Clamp(num7(ls), lo, hi)
				completed, count := true, 0
				for value := range set.All() {
					count++
					if value > limit {
						completed = false
						break
					}
				}
				args = append(args, "a", ls)
				parts = append(parts, "a"+p7Flag(completed)+":"+strconv.Itoa(count))
			}
		}
		return args, strings.Join(parts, ";")
	}
	for trial := 0; trial < 40; trial++ {
		var lo, hi int
		switch trial % 3 {
		case 0:
			lo, hi = -6, 5
		case 1:
			lo, hi = 0, 7
		default:
			lo, hi = -9, 0
		}
		kind := p7Kinds[rng.Intn(len(p7Kinds))]
		a, b := rng.Intn(2*hi-2*lo+7)+2*lo-3, rng.Intn(2*hi-2*lo+7)+2*lo-3
		var ops []string
		for step := 0; step < 12; step++ {
			switch rng.Intn(6) {
			case 0:
				ops = append(ops, "e")
			case 1:
				ops = append(ops, "l")
			case 2:
				ops = append(ops, "g")
			case 3:
				ops = append(ops, "c", strconv.Itoa(rng.Intn(2*hi-2*lo+7)+2*lo-3))
			case 4:
				ops = append(ops, "r", strconv.Itoa(rng.Intn(2*hi-2*lo+7)+2*lo-3))
			case 5:
				ops = append(ops, "a", strconv.Itoa(rng.Intn(2*hi-2*lo+7)+2*lo-3))
			}
		}
		ops = append(ops, "e", "l", "g", "c", strconv.Itoa(lo), "c", strconv.Itoa(hi))
		args, out := csTrace(t, lo, hi, kind, a, b, ops)
		if got, want := out, runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("ranges set trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}

	// The same over Go's signed 8-bit domain: unbounded ends resolve to the
	// type's extremes, and the exclusive end just past them empties the set.
	for _, spec := range [][5]string{
		{"A", "0", "0", "e l g c -128 c 127 a 127", "a -129"},
		{"g", "-128", "0", "e l g r -128 r 127", ""},
		{"l", "0", "-128", "e l g", ""},
		{"L", "0", "127", "e l g a 127", ""},
		{"G", "127", "0", "e l g r 127", ""},
		{"C", "-128", "127", "e l g", ""},
		{"O", "-3", "-3", "x", ""},
		{"H", "5", "5", "e l g c 5", ""},
	} {
		kind, a, b := spec[0], int8(num7(spec[1])), int8(num7(spec[2]))
		var ops []string
		for _, line := range spec[3:] {
			ops = append(ops, strings.Fields(line)...)
		}
		args := []string{"cs", "-128", "127", kind, spec[1], spec[2]}
		out := "x"
		if p7RangeOK(kind, a, b) {
			set := ranges.NewContiguousSet(p7Range(kind, a, b), ranges.SignedDomain[int8]())
			var parts []string
			i := 0
			next := func() string {
				s := ops[i]
				i++
				return s
			}
			for i < len(ops) {
				switch next() {
				case "e":
					args = append(args, "e")
					parts = append(parts, "e"+p7Flag(set.IsEmpty()))
				case "l":
					n, ok := set.Len()
					args = append(args, "l")
					parts = append(parts, fmt.Sprintf("l%d:%s", n, p7Flag(ok)))
				case "g":
					args = append(args, "g")
					parts = append(parts, "g"+p7FormatRange(set.Range()))
				case "c":
					vs := next()
					args = append(args, "c", vs)
					parts = append(parts, "c"+p7Flag(set.Contains(int8(p7Clamp(num7(vs), -128, 127)))))
				case "r":
					vs := next()
					rank, ok := set.Rank(int8(p7Clamp(num7(vs), -128, 127)))
					args = append(args, "r", vs)
					parts = append(parts, fmt.Sprintf("r%d:%s", rank, p7Flag(ok)))
				case "a":
					ls := next()
					limit := int8(p7Clamp(num7(ls), -128, 127))
					completed, count := true, 0
					for value := range set.All() {
						count++
						if value > limit {
							completed = false
							break
						}
					}
					args = append(args, "a", ls)
					parts = append(parts, "a"+p7Flag(completed)+":"+strconv.Itoa(count))
				}
			}
			out = strings.Join(parts, ";")
		}
		if got, want := out, runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("ranges int8 case %v mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", spec, got, want, strings.Join(args, " "))
		}
	}
}

// TestRangeSetDifferentialAgainstDafny replays randomized Add / Remove /
// Contains / RangeContaining / Encloses traces over a coalescing range set
// and compares every result, including the exact fragments Remove leaves
// and the ranges the set ends up storing, in order.
func TestRangeSetDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7206))

	for trial := 0; trial < 14; trial++ {
		set := range_set.NewRangeSet[int]()
		args := []string{"rs"}
		var out []string
		for step := 0; step < 80; step++ {
			switch rng.Intn(10) {
			case 0, 1, 2, 3:
				if r := p7RangeArgs(rng, -4, 8); r != nil {
					set.Add(p7Range(r[0], num7(r[1]), num7(r[2])))
					args = append(args, "a")
					args = append(args, r...)
				}
			case 4, 5:
				if r := p7RangeArgs(rng, -4, 8); r != nil {
					set.Remove(p7Range(r[0], num7(r[1]), num7(r[2])))
					args = append(args, "r")
					args = append(args, r...)
				}
			case 6:
				vs := strconv.Itoa(rng.Intn(15) - 5)
				args = append(args, "c", vs)
				out = append(out, "c"+p7Flag(set.Contains(num7(vs))))
			case 7:
				vs := strconv.Itoa(rng.Intn(15) - 5)
				r, found := set.RangeContaining(num7(vs))
				args = append(args, "rc", vs)
				if found {
					out = append(out, "r"+p7FormatRange(r))
				} else {
					out = append(out, "rx")
				}
			case 8:
				// Encloses takes an empty operand too: it is always enclosed.
				kind := p7Kinds[rng.Intn(len(p7Kinds))]
				a, b := rng.Intn(13)-4, rng.Intn(13)-4
				if kind == "A" || p7RangeOK(kind, a, b) {
					value := p7Range(kind, a, b)
					args = append(args, "e", kind, strconv.Itoa(a), strconv.Itoa(b))
					out = append(out, "e"+p7Flag(set.Encloses(value)))
				}
			case 9:
				var parts []string
				for _, r := range set.Slice() {
					parts = append(parts, p7FormatRange(r))
				}
				args = append(args, "l", "n", "m")
				out = append(out, "l["+strings.Join(parts, ",")+"]",
					"n"+strconv.Itoa(set.Len()), "m"+p7Flag(set.IsEmpty()))
			}
		}
		var parts []string
		for _, r := range set.Slice() {
			parts = append(parts, p7FormatRange(r))
		}
		args = append(args, "l", "n", "m")
		out = append(out, "l["+strings.Join(parts, ",")+"]",
			"n"+strconv.Itoa(set.Len()), "m"+p7Flag(set.IsEmpty()))
		for v := -6; v <= 10; v++ {
			vs := strconv.Itoa(v)
			r, found := set.RangeContaining(v)
			args = append(args, "c", vs, "rc", vs)
			out = append(out, "c"+p7Flag(set.Contains(v)))
			if found {
				out = append(out, "r"+p7FormatRange(r))
			} else {
				out = append(out, "rx")
			}
		}
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("range_set trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}
}

// TestRangeMapDifferentialAgainstDafny replays randomized Put / Remove / Get /
// RangeContaining traces over a range map and compares every result,
// including the exact fragments Put and Remove leave with their values, and
// touching neighbours kept apart.
func TestRangeMapDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase7Driver(t)
	rng := rand.New(rand.NewSource(7207))

	for trial := 0; trial < 14; trial++ {
		m := range_map.NewRangeMap[int, int]()
		args := []string{"rm"}
		var out []string
		for step := 0; step < 80; step++ {
			switch rng.Intn(10) {
			case 0, 1, 2, 3, 4:
				if r := p7RangeArgs(rng, -4, 8); r != nil {
					vs := strconv.Itoa(rng.Intn(5) - 2)
					m.Put(p7Range(r[0], num7(r[1]), num7(r[2])), num7(vs))
					args = append(args, "p")
					args = append(args, r...)
					args = append(args, vs)
				}
			case 5, 6:
				if r := p7RangeArgs(rng, -4, 8); r != nil {
					m.Remove(p7Range(r[0], num7(r[1]), num7(r[2])))
					args = append(args, "r")
					args = append(args, r...)
				}
			case 7:
				vs := strconv.Itoa(rng.Intn(15) - 5)
				v, ok := m.Get(num7(vs))
				args = append(args, "g", vs)
				out = append(out, "g"+p7Value(v, ok))
			case 8:
				vs := strconv.Itoa(rng.Intn(15) - 5)
				r, v, ok := m.RangeContaining(num7(vs))
				args = append(args, "rc", vs)
				if ok {
					out = append(out, "r"+p7FormatRange(r)+":"+strconv.Itoa(v))
				} else {
					out = append(out, "rx")
				}
			case 9:
				var parts []string
				for _, e := range m.EntriesSlice() {
					parts = append(parts, p7FormatRange(e.Range)+":"+strconv.Itoa(e.Value))
				}
				args = append(args, "l", "n", "m")
				out = append(out, "l["+strings.Join(parts, ",")+"]",
					"n"+strconv.Itoa(m.Len()), "m"+p7Flag(m.IsEmpty()))
			}
		}
		var parts []string
		for _, e := range m.EntriesSlice() {
			parts = append(parts, p7FormatRange(e.Range)+":"+strconv.Itoa(e.Value))
		}
		args = append(args, "l", "n", "m")
		out = append(out, "l["+strings.Join(parts, ",")+"]",
			"n"+strconv.Itoa(m.Len()), "m"+p7Flag(m.IsEmpty()))
		for v := -6; v <= 10; v++ {
			vs := strconv.Itoa(v)
			val, ok := m.Get(v)
			r, rv, rok := m.RangeContaining(v)
			args = append(args, "g", vs, "rc", vs)
			out = append(out, "g"+p7Value(val, ok))
			if rok {
				out = append(out, "r"+p7FormatRange(r)+":"+strconv.Itoa(rv))
			} else {
				out = append(out, "rx")
			}
		}
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("range_map trial %d mismatch:\n  Go:    %s\n  Dafny: %s\n  args:  %s", trial, got, want, strings.Join(args, " "))
		}
	}
}

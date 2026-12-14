/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package iter_util_int provides concrete int wrappers and go2lean specs
// directly calling pluto/iter_util's push-iterator combinators and consumers.
// (ElementsEqual and NewPeeking rely on stdlib iter.Pull coroutines and are
// covered by verification/dafny/iter_util.dfy + phase10_diff_test.go.)
package iter_util_int

import "github.com/pschlump/pluto/iter_util"

func isEven(x int) bool { return x%2 == 0 }
func triple(x int) int  { return x * 3 }

// --- Spec-only pure helpers ---

func specSliceEq(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func specCount(xs []int, k int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		if xs[i] == k {
			n++
		}
	}
	return n
}

// --- Targets and specs ---

func ConcatSlice(a, b []int) []int {
	return iter_util.ToSlice(iter_util.Concat(iter_util.FromSlice(a), iter_util.FromSlice(b)))
}

// go2lean:spec ConcatSlice
func SpecConcatSlice(a, b, got []int) bool {
	if len(got) != len(a)+len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if got[i] != a[i] {
			return false
		}
	}
	for i := 0; i < len(b); i++ {
		if got[len(a)+i] != b[i] {
			return false
		}
	}
	return true
}

func FilterEven(xs []int) []int {
	return iter_util.ToSlice(iter_util.Filter(iter_util.FromSlice(xs), isEven))
}

// go2lean:spec FilterEven
func SpecFilterEven(xs, got []int) bool {
	pos := 0
	for i := 0; i < len(xs); i++ {
		if xs[i]%2 == 0 {
			if pos >= len(got) || got[pos] != xs[i] {
				return false
			}
			pos++
		}
	}
	return pos == len(got)
}

func MapTriple(xs []int) []int {
	return iter_util.ToSlice(iter_util.Map(iter_util.FromSlice(xs), triple))
}

// go2lean:spec MapTriple
func SpecMapTriple(xs, got []int) bool {
	if len(got) != len(xs) {
		return false
	}
	for i := 0; i < len(xs); i++ {
		if got[i] != xs[i]*3 {
			return false
		}
	}
	return true
}

func TakeSkipSplit(xs []int, n int) (prefix, suffix []int) {
	if n < 0 {
		n = 0
	}
	prefix = iter_util.ToSlice(iter_util.Take(iter_util.FromSlice(xs), n))
	suffix = iter_util.ToSlice(iter_util.Skip(iter_util.FromSlice(xs), n))
	return
}

// go2lean:spec TakeSkipSplit
func SpecTakeSkipSplit(xs []int, n int, prefix, suffix []int) bool {
	k := n
	if k < 0 {
		k = 0
	}
	if k > len(xs) {
		k = len(xs)
	}
	return specSliceEq(prefix, xs[:k]) && specSliceEq(suffix, xs[k:])
}

func PartitionFlattens(xs []int, size int) (flat []int, chunks int, sizesOk bool) {
	if size <= 0 {
		size = 1
	}
	if size > 8 {
		size = 8
	}
	parts := iter_util.ToSlice(iter_util.Partition(iter_util.FromSlice(xs), size))
	chunks = len(parts)
	sizesOk = true
	for i := 0; i < len(parts); i++ {
		if len(parts[i]) == 0 || len(parts[i]) > size {
			sizesOk = false
		}
		if i+1 < len(parts) && len(parts[i]) != size {
			sizesOk = false
		}
		flat = append(flat, parts[i]...)
	}
	return
}

// go2lean:spec PartitionFlattens
func SpecPartitionFlattens(xs []int, size int, flat []int, chunks int, sizesOk bool) bool {
	s := size
	if s <= 0 {
		s = 1
	}
	if s > 8 {
		s = 8
	}
	wantChunks := 0
	if len(xs) > 0 {
		wantChunks = (len(xs) + s - 1) / s
	}
	return sizesOk && chunks == wantChunks && specSliceEq(flat, xs)
}

func FrequencyOf(xs []int, k int) int {
	freq := iter_util.Frequency(iter_util.FromSlice(xs))
	return freq[k]
}

// go2lean:spec FrequencyOf
func SpecFrequencyOf(xs []int, k int, got int) bool {
	return got == specCount(xs, k)
}

func Consumers(xs []int, idx int) (fst int, fstOk bool, lst int, lstOk bool, only int, onlyOk bool, at int, atOk bool, emp bool, ln int) {
	fst, fstOk = iter_util.First(iter_util.FromSlice(xs))
	lst, lstOk = iter_util.Last(iter_util.FromSlice(xs))
	only, onlyOk = iter_util.Only(iter_util.FromSlice(xs))
	at, atOk = iter_util.At(iter_util.FromSlice(xs), idx)
	emp = iter_util.IsEmpty(iter_util.FromSlice(xs))
	ln = iter_util.Len(iter_util.FromSlice(xs))
	return
}

// go2lean:spec Consumers
func SpecConsumers(xs []int, idx int, fst int, fstOk bool, lst int, lstOk bool, only int, onlyOk bool, at int, atOk bool, emp bool, ln int) bool {
	n := len(xs)
	okFst := fstOk == (n > 0) && (!fstOk || fst == xs[0])
	okLst := lstOk == (n > 0) && (!lstOk || lst == xs[n-1])
	okOnly := onlyOk == (n == 1) && (!onlyOk || only == xs[0])
	okAt := atOk == (0 <= idx && idx < n) && (!atOk || at == xs[idx])
	return okFst && okLst && okOnly && okAt && emp == (n == 0) && ln == n
}

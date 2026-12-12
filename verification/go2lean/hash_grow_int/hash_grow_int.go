/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hash_grow_int provides concrete wrappers and go2lean specs directly
// calling pluto/hash_grow.HashTab[T]: growth across thresholds, hash-0 remap,
// full-table forced growth, backward-shift deletion reachability, Upsert,
// GetOrInsert, Remove, UpsertFunc, Scan full coverage, Truncate, Clone/Equal,
// and DeleteFunc.  Target helpers and spec oracles are strictly disjoint.
package hash_grow_int

import "github.com/pschlump/pluto/hash_grow"

type kvPair struct {
	k int
	v int
}

func eqInt(a, b int) bool {
	return a == b
}

func hashMod4(a int) uint64 {
	return uint64(a & 3)
}

func hashZero(_ int) uint64 {
	return 0
}

func eqKV(a, b kvPair) bool {
	return a.k == b.k
}

func hashKV(a kvPair) uint64 {
	return uint64(a.k & 3)
}

func buildGrow(xs []int) *hash_grow.HashTab[int] {
	ht := hash_grow.NewHashTabFunc(eqInt, hashMod4, 5, 0.5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht
}

func buildZeroFull(xs []int) *hash_grow.HashTab[int] {
	ht := hash_grow.NewHashTabFunc(eqInt, hashZero, 5, 1.0)
	for i := 0; i < len(xs); i++ {
		ht.Insert(xs[i])
	}
	return ht
}

func buildKVTable(xs []int) *hash_grow.HashTab[kvPair] {
	ht := hash_grow.NewHashTabFunc(eqKV, hashKV, 5, 0.5)
	for i := 0; i < len(xs); i++ {
		ht.Insert(kvPair{k: xs[i], v: 10})
	}
	return ht
}

// --- Spec-only pure helpers ---

func specHas(xs []int, k int) bool {
	for i := 0; i < len(xs); i++ {
		if xs[i] == k {
			return true
		}
	}
	return false
}

func specDistinct(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specHasEven(xs []int) bool {
	for i := 0; i < len(xs); i++ {
		if xs[i]%2 == 0 {
			return true
		}
	}
	return false
}

func specDistinctOdd(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ {
		if xs[i]%2 == 0 {
			continue
		}
		first := true
		for j := 0; j < i; j++ {
			if xs[j] == xs[i] {
				first = false
			}
		}
		if first {
			n++
		}
	}
	return n
}

func specB2I(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Targets and specs ---

// InsertSearchGrow: Search agrees with membership after inserts and automatic growth.
func InsertSearchGrow(xs []int, k int) (val int, found bool, count int) {
	ht := buildGrow(xs)
	val, found = ht.Search(k)
	count = ht.Len()
	return
}

// go2lean:spec InsertSearchGrow
func SpecInsertSearchGrow(xs []int, k int, val int, found bool, count int) bool {
	want := specHas(xs, k)
	return found == want && (!found || val == k) && count == specDistinct(xs)
}

// HashZeroRemapFullGrow: hash 0 remaps cleanly and a 100%-full table forces growth.
func HashZeroRemapFullGrow(xs []int, k int) (found bool, count int) {
	ht := buildZeroFull(xs)
	return ht.Contains(k), ht.Len()
}

// go2lean:spec HashZeroRemapFullGrow
func SpecHashZeroRemapFullGrow(xs []int, k int, found bool, count int) bool {
	return found == specHas(xs, k) && count == specDistinct(xs)
}

// BackwardShiftDelete: deleting k from a dense zero-hash cluster removes k
// while keeping every remaining element reachable by Search.
func BackwardShiftDelete(xs []int, k int) (deleted bool, still bool, allOthersFound bool, count int) {
	ht := buildZeroFull(xs)
	deleted = ht.Delete(k)
	still = ht.Contains(k)
	allOthersFound = true
	for i := 0; i < len(xs); i++ {
		if xs[i] != k && !ht.Contains(xs[i]) {
			allOthersFound = false
		}
	}
	count = ht.Len()
	return
}

// go2lean:spec BackwardShiftDelete
func SpecBackwardShiftDelete(xs []int, k int, deleted bool, still bool, allOthersFound bool, count int) bool {
	want := specHas(xs, k)
	return deleted == want && !still && allOthersFound && count == specDistinct(xs)-specB2I(want)
}

// UpsertReturnsOld: Upsert replaces an existing element and returns the old payload.
func UpsertReturnsOld(xs []int, k int) (replaced bool, oldVal int, newVal int, count int) {
	ht := buildKVTable(xs)
	old, rep := ht.Upsert(kvPair{k: k, v: 20})
	replaced = rep
	oldVal = old.v
	got, _ := ht.Search(kvPair{k: k})
	newVal = got.v
	count = ht.Len()
	return
}

// go2lean:spec UpsertReturnsOld
func SpecUpsertReturnsOld(xs []int, k int, replaced bool, oldVal int, newVal int, count int) bool {
	had := specHas(xs, k)
	return replaced == had &&
		(!had || oldVal == 10) &&
		(had || oldVal == 0) &&
		newVal == 20 &&
		count == specDistinct(xs)+specB2I(!had)
}

// GetOrInsertKeepsExisting: GetOrInsert never overwrites an existing element.
func GetOrInsertKeepsExisting(xs []int, k int) (found bool, gotVal int, storedVal int, count int) {
	ht := buildKVTable(xs)
	ex, ok := ht.GetOrInsert(kvPair{k: k, v: 20})
	found = ok
	gotVal = ex.v
	got, _ := ht.Search(kvPair{k: k})
	storedVal = got.v
	count = ht.Len()
	return
}

// go2lean:spec GetOrInsertKeepsExisting
func SpecGetOrInsertKeepsExisting(xs []int, k int, found bool, gotVal int, storedVal int, count int) bool {
	had := specHas(xs, k)
	wantVal := 20
	if had {
		wantVal = 10
	}
	return found == had && gotVal == wantVal && storedVal == wantVal && count == specDistinct(xs)+specB2I(!had)
}

// RemoveReturnsValue: Remove deletes k and returns its stored payload.
func RemoveReturnsValue(xs []int, k int) (found bool, remVal int, still bool, count int) {
	ht := buildKVTable(xs)
	rem, ok := ht.Remove(kvPair{k: k})
	found = ok
	remVal = rem.v
	still = ht.Contains(kvPair{k: k})
	count = ht.Len()
	return
}

// go2lean:spec RemoveReturnsValue
func SpecRemoveReturnsValue(xs []int, k int, found bool, remVal int, still bool, count int) bool {
	had := specHas(xs, k)
	return found == had && (!had || remVal == 10) && (had || remVal == 0) && !still && count == specDistinct(xs)-specB2I(had)
}

// UpsertFuncUpdatesPayload: UpsertFunc bumps an existing payload or inserts a new one.
func UpsertFuncUpdatesPayload(xs []int, k int) (resVal int, storedVal int, count int) {
	ht := buildKVTable(xs)
	res := ht.UpsertFunc(kvPair{k: k}, func(existing kvPair, found bool) kvPair {
		if found {
			return kvPair{k: k, v: existing.v + 5}
		}
		return kvPair{k: k, v: 7}
	})
	resVal = res.v
	got, _ := ht.Search(kvPair{k: k})
	storedVal = got.v
	count = ht.Len()
	return
}

// go2lean:spec UpsertFuncUpdatesPayload
func SpecUpsertFuncUpdatesPayload(xs []int, k int, resVal int, storedVal int, count int) bool {
	had := specHas(xs, k)
	if had {
		return resVal == 15 && storedVal == 15 && count == specDistinct(xs)
	}
	return resVal == 7 && storedVal == 7 && count == specDistinct(xs)+1
}

// ScanFullCoverage: scanning from cursor 0 to cursor 0 yields every stored element once.
func ScanFullCoverage(xs []int, batch int) (count int, allFound bool) {
	if batch > 16 {
		batch = 16
	}
	ht := buildGrow(xs)
	var seen []int
	cur := uint64(0)
	for {
		items, next := ht.Scan(cur, batch)
		seen = append(seen, items...)
		if next == 0 {
			break
		}
		cur = next
	}
	count = len(seen)
	allFound = true
	for i := 0; i < len(xs); i++ {
		hit := false
		for j := 0; j < len(seen); j++ {
			if seen[j] == xs[i] {
				hit = true
			}
		}
		if !hit {
			allFound = false
		}
	}
	return
}

// go2lean:spec ScanFullCoverage
func SpecScanFullCoverage(xs []int, batch int, count int, allFound bool) bool {
	return count == specDistinct(xs) && allFound
}

// TruncateClearsAndResetsScan: Truncate empties the table and terminates Scan immediately.
func TruncateClearsAndResetsScan(xs []int) (before int, empty bool, scanLen int, scanNext uint64) {
	ht := buildGrow(xs)
	before = ht.Len()
	ht.Truncate()
	items, next := ht.Scan(0, 5)
	return before, ht.IsEmpty(), len(items), next
}

// go2lean:spec TruncateClearsAndResetsScan
func SpecTruncateClearsAndResetsScan(xs []int, before int, empty bool, scanLen int, scanNext uint64) bool {
	return before == specDistinct(xs) && empty && scanLen == 0 && scanNext == 0
}

// CloneEqualIndependent: Clone equals the original and mutating the clone leaves the original unchanged.
func CloneEqualIndependent(xs []int, extra int) (eqBefore bool, eqAfter bool, origHas bool) {
	ht := buildGrow(xs)
	dup := ht.Clone()
	eqBefore = ht.Equal(dup)
	dup.Insert(extra)
	eqAfter = ht.Equal(dup)
	origHas = ht.Contains(extra)
	return
}

// go2lean:spec CloneEqualIndependent
func SpecCloneEqualIndependent(xs []int, extra int, eqBefore bool, eqAfter bool, origHas bool) bool {
	had := specHas(xs, extra)
	return eqBefore && eqAfter == had && origHas == had
}

// DeleteFuncEven: DeleteFunc removes exactly the even elements.
func DeleteFuncEven(xs []int) (changed bool, count int) {
	ht := buildGrow(xs)
	changed = ht.DeleteFunc(func(x int) bool { return x%2 == 0 })
	count = ht.Len()
	return
}

// go2lean:spec DeleteFuncEven
func SpecDeleteFuncEven(xs []int, changed bool, count int) bool {
	return changed == specHasEven(xs) && count == specDistinctOdd(xs)
}

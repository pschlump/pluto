/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package sparse_vector_int provides concrete int wrappers and go2lean
// specs directly calling pluto/sparse_vector.SparseVector[int].  A vector of
// dimension 1..64 is filled from the front of a slice, a zero put unmapping
// its slot; the specs re-derive every answer over that slice.  For any other
// dimension nothing is built: each function returns without one, and each
// spec states that result itself — the two share no helper, so that go2lean's
// mutants of a guard are seen by the spec.
package sparse_vector_int

import "github.com/pschlump/pluto/sparse_vector"

// at is what fill(xs) puts at slot i: xs[i], or nothing.
func at(xs []int, i int) int {
	if 0 <= i && i < len(xs) {
		return xs[i]
	}
	return 0
}

// PutDense: putting xs at slots 0.. and materializing gives xs back on a
// zero background of the vector's dimension.
func PutDense(d int, xs []int) []int {
	if d < 1 || d > 64 {
		return nil
	}
	v := sparse_vector.NewSparseVector[int](d)
	for i := 0; i < len(xs) && i < d; i++ {
		v.Put(i, xs[i])
	}
	return v.Dense()
}

// SpecPutDense.
//
// go2lean:spec PutDense
func SpecPutDense(d int, xs []int, ret []int) bool {
	if d < 1 || d > 64 {
		return ret == nil
	}
	if len(ret) != d {
		return false
	}
	for i := 0; i < d; i++ {
		if ret[i] != at(xs, i) {
			return false
		}
	}
	return true
}

// PutZeroUnmaps: a zero put unmaps the slot; Put is accepted exactly in
// range.
func PutZeroUnmaps(d, i int) (accepted bool, okGet bool, nnz int) {
	if d < 1 || d > 64 {
		return false, false, 0
	}
	v := sparse_vector.NewSparseVector[int](d)
	accepted = v.Put(i, 5)
	if accepted {
		v.Put(i, 0)
		_, okGet = v.Get(i)
	}
	return accepted, okGet, v.NNz()
}

// SpecPutZeroUnmaps.
//
// go2lean:spec PutZeroUnmaps
func SpecPutZeroUnmaps(d, i int, accepted bool, okGet bool, nnz int) bool {
	if d < 1 || d > 64 {
		return accepted == false && okGet == false && nnz == 0
	}
	return accepted == (0 <= i && i < d) && okGet == false && nnz == 0
}

// GetReportsPut: a non-zero put is read back with true; nothing else is.
func GetReportsPut(d, i, x int) (putOK bool, val int, ok bool) {
	if d < 1 || d > 64 {
		return false, 0, false
	}
	v := sparse_vector.NewSparseVector[int](d)
	putOK = v.Put(i, x)
	val, ok = v.Get(i)
	return
}

// SpecGetReportsPut.
//
// go2lean:spec GetReportsPut
func SpecGetReportsPut(d, i, x int, putOK bool, val int, ok bool) bool {
	if d < 1 || d > 64 {
		return putOK == false && val == 0 && ok == false
	}
	mapped := 0 <= i && i < d && x != 0
	return putOK == (0 <= i && i < d) && ok == mapped && (ok == false || val == x)
}

// DotIsInnerProduct: Dot with a dense vector is the inner product.
func DotIsInnerProduct(d int, xs, ys []int) (sum int) {
	if d < 1 || d > 64 {
		return 0
	}
	v := sparse_vector.NewSparseVector[int](d)
	for i := 0; i < len(xs) && i < d; i++ {
		v.Put(i, xs[i])
	}
	dense := make([]int, d)
	for i := 0; i < len(ys) && i < d; i++ {
		dense[i] = ys[i]
	}
	return v.Dot(dense)
}

// SpecDotIsInnerProduct.
//
// go2lean:spec DotIsInnerProduct
func SpecDotIsInnerProduct(d int, xs, ys []int, sum int) bool {
	if d < 1 || d > 64 {
		return sum == 0
	}
	want := 0
	for i := 0; i < d; i++ {
		want += at(xs, i) * at(ys, i)
	}
	return sum == want
}

// ScaleGet: Scale multiplies every entry and leaves the original alone.
func ScaleGet(d, i, x, alpha int) (putOK bool, scaled int, scaledOK bool, original int, originalOK bool) {
	if d < 1 || d > 64 {
		return false, 0, false, 0, false
	}
	v := sparse_vector.NewSparseVector[int](d)
	putOK = v.Put(i, x)
	scaled, scaledOK = v.Scale(alpha).Get(i)
	original, originalOK = v.Get(i)
	return
}

// SpecScaleGet.
//
// go2lean:spec ScaleGet
func SpecScaleGet(d, i, x, alpha int, putOK bool, scaled int, scaledOK bool, original int, originalOK bool) bool {
	if d < 1 || d > 64 {
		return putOK == false && scaled == 0 && scaledOK == false && original == 0 && originalOK == false
	}
	mapped := 0 <= i && i < d && x != 0
	return putOK == (0 <= i && i < d) &&
		scaledOK == (mapped && x*alpha != 0) && (scaledOK == false || scaled == x*alpha) &&
		originalOK == mapped && (originalOK == false || original == x)
}

// PlusAdds: Plus is the pointwise sum on a vector of the same dimension.
func PlusAdds(d int, xs, ys []int) []int {
	if d < 1 || d > 64 {
		return nil
	}
	v, w := sparse_vector.NewSparseVector[int](d), sparse_vector.NewSparseVector[int](d)
	for i := 0; i < d; i++ {
		if i < len(xs) {
			v.Put(i, xs[i])
		}
		if i < len(ys) {
			w.Put(i, ys[i])
		}
	}
	return v.Plus(w).Dense()
}

// SpecPlusAdds.
//
// go2lean:spec PlusAdds
func SpecPlusAdds(d int, xs, ys []int, ret []int) bool {
	if d < 1 || d > 64 {
		return ret == nil
	}
	if len(ret) != d {
		return false
	}
	for i := 0; i < d; i++ {
		if ret[i] != at(xs, i)+at(ys, i) {
			return false
		}
	}
	return true
}

// AxpyAdds: Axpy adds alpha times the other vector in place; the other is
// unchanged.
func AxpyAdds(d, i, x, y, alpha int) (after int, ok bool, other int, otherOK bool) {
	if d < 1 || d > 64 {
		return 0, false, 0, false
	}
	v, w := sparse_vector.NewSparseVector[int](d), sparse_vector.NewSparseVector[int](d)
	v.Put(i, x)
	w.Put(i, y)
	v.Axpy(alpha, w)
	after, ok = v.Get(i)
	other, otherOK = w.Get(i)
	return
}

// SpecAxpyAdds.
//
// go2lean:spec AxpyAdds
func SpecAxpyAdds(d, i, x, y, alpha int, after int, ok bool, other int, otherOK bool) bool {
	if d < 1 || d > 64 {
		return after == 0 && ok == false && other == 0 && otherOK == false
	}
	total := 0
	if 0 <= i && i < d {
		total = x + alpha*y
	}
	mapped := 0 <= i && i < d && total != 0
	return ok == mapped && (ok == false || after == total) &&
		otherOK == (0 <= i && i < d && y != 0) && (otherOK == false || other == y)
}

// AxpySelf: a vector as its own operand — v.Axpy(alpha, v) — maps the slot
// to v + alpha*v; alpha = -1 unmaps it.  (The loop ranges the vector's own
// map, only ever overwriting or deleting the key it stands on.)
func AxpySelf(d, i, x, alpha int) (after int, ok bool) {
	if d < 1 || d > 64 {
		return 0, false
	}
	v := sparse_vector.NewSparseVector[int](d)
	v.Put(i, x)
	v.Axpy(alpha, v)
	after, ok = v.Get(i)
	return
}

// SpecAxpySelf.
//
// go2lean:spec AxpySelf
func SpecAxpySelf(d, i, x, alpha int, after int, ok bool) bool {
	if d < 1 || d > 64 {
		return after == 0 && ok == false
	}
	total := 0
	if 0 <= i && i < d {
		total = x + alpha*x
	}
	return ok == (0 <= i && i < d && total != 0) && (ok == false || after == total)
}

// CloneIsIndependent: a clone reads the same and its NNz counts the same.
func CloneIsIndependent(d int, xs []int) (same bool, nnz int, cloneNnz int) {
	if d < 1 || d > 64 {
		return true, 0, 0
	}
	v := sparse_vector.NewSparseVector[int](d)
	for i := 0; i < len(xs) && i < d; i++ {
		v.Put(i, xs[i])
	}
	c := v.Clone()
	same = true
	for i := 0; i < d; i++ {
		a, aOK := v.Get(i)
		b, bOK := c.Get(i)
		if aOK != bOK || a != b {
			same = false
		}
	}
	return same, v.NNz(), c.NNz()
}

// SpecCloneIsIndependent: the clone holds the same entries, and both count
// the non-zero ones among xs' first d slots.
//
// go2lean:spec CloneIsIndependent
func SpecCloneIsIndependent(d int, xs []int, same bool, nnz int, cloneNnz int) bool {
	if d < 1 || d > 64 {
		return same && nnz == 0 && cloneNnz == 0
	}
	want := 0
	for i := 0; i < d && i < len(xs); i++ {
		if xs[i] != 0 {
			want++
		}
	}
	return same && nnz == want && cloneNnz == want
}

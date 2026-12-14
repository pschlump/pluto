/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package sparse_vector_int_test

import (
	"slices"
	"testing"

	"github.com/pschlump/pluto/sparse_vector"
	"github.com/pschlump/pluto/verification/go2lean/sparse_vector_int"
)

// family is every slice of length 0..3 over alphabet (duplicates included).
func family(alphabet []int) [][]int {
	out := [][]int{nil}
	cur := [][]int{nil}
	for n := 1; n <= 3; n++ {
		var next [][]int
		for _, p := range cur {
			for _, v := range alphabet {
				next = append(next, append(append([]int{}, p...), v))
			}
		}
		out = append(out, next...)
		cur = next
	}
	return out
}

// TestSpecsHold checks every go2lean spec of this package against the
// library, over dimensions 0..3, slices of 0..3 slots drawn from -1, 0, 2,
// and indices in -1..3.
func TestSpecsHold(t *testing.T) {
	xs := family([]int{-1, 0, 2})
	for d := 0; d <= 3; d++ {
		for _, x := range xs {
			if r := sparse_vector_int.PutDense(d, x); !sparse_vector_int.SpecPutDense(d, x, r) {
				t.Fatalf("PutDense(%d, %v) = %v", d, x, r)
			}
			same, nnz, cloneNnz := sparse_vector_int.CloneIsIndependent(d, x)
			if !sparse_vector_int.SpecCloneIsIndependent(d, x, same, nnz, cloneNnz) {
				t.Fatalf("CloneIsIndependent(%d, %v) = (%v, %d, %d)", d, x, same, nnz, cloneNnz)
			}
			for _, y := range xs {
				if r := sparse_vector_int.PlusAdds(d, x, y); !sparse_vector_int.SpecPlusAdds(d, x, y, r) {
					t.Fatalf("PlusAdds(%d, %v, %v) = %v", d, x, y, r)
				}
				if got := sparse_vector_int.DotIsInnerProduct(d, x, y); !sparse_vector_int.SpecDotIsInnerProduct(d, x, y, got) {
					t.Fatalf("DotIsInnerProduct(%d, %v, %v) = %d", d, x, y, got)
				}
			}
		}
		for i := -1; i <= 3; i++ {
			for _, x := range []int{-1, 0, 2} {
				accepted, okGet, nnz := sparse_vector_int.PutZeroUnmaps(d, i)
				if !sparse_vector_int.SpecPutZeroUnmaps(d, i, accepted, okGet, nnz) {
					t.Fatalf("PutZeroUnmaps(%d, %d) = (%v, %v, %d)", d, i, accepted, okGet, nnz)
				}
				putOK, val, ok := sparse_vector_int.GetReportsPut(d, i, x)
				if !sparse_vector_int.SpecGetReportsPut(d, i, x, putOK, val, ok) {
					t.Fatalf("GetReportsPut(%d, %d, %d) = (%v, %d, %v)", d, i, x, putOK, val, ok)
				}
				for _, alpha := range []int{-2, 0, 3} {
					putOK, scaled, scaledOK, original, originalOK := sparse_vector_int.ScaleGet(d, i, x, alpha)
					if !sparse_vector_int.SpecScaleGet(d, i, x, alpha, putOK, scaled, scaledOK, original, originalOK) {
						t.Fatalf("ScaleGet(%d, %d, %d, %d) = (%v, %d, %v, %d, %v)", d, i, x, alpha, putOK, scaled, scaledOK, original, originalOK)
					}
					after, ok, other, otherOK := sparse_vector_int.AxpyAdds(d, i, x, x+1, alpha)
					if !sparse_vector_int.SpecAxpyAdds(d, i, x, x+1, alpha, after, ok, other, otherOK) {
						t.Fatalf("AxpyAdds(%d, %d, %d, %d, %d) = (%d, %v, %d, %v)", d, i, x, x+1, alpha, after, ok, other, otherOK)
					}
				}
			}
		}
	}
}

// TestAxpySelfIsWellDefined checks the self-aliased Axpy on the real Go
// code — Go's own TestAxpyAlias witness and the self-elimination — so that
// the spec AxpySelf states is seen to hold on hand-traced values too.
func TestAxpySelfIsWellDefined(t *testing.T) {
	if after, ok := sparse_vector_int.AxpySelf(4, 2, 3, 2); !ok || after != 9 {
		t.Fatalf("AxpySelf(4, 2, 3, 2) = (%d, %v), want (9, true): v.Axpy(2, v) leaves 3v", after, ok)
	}
	if after, ok := sparse_vector_int.AxpySelf(4, 3, -2, 2); !ok || after != -6 {
		t.Fatalf("AxpySelf(4, 3, -2, 2) = (%d, %v), want (-6, true)", after, ok)
	}
	if after, ok := sparse_vector_int.AxpySelf(4, 0, 1, -1); ok || after != 0 {
		t.Fatalf("AxpySelf(4, 0, 1, -1) = (%d, %v), want (0, false): v.Axpy(-1, v) unmaps the slot", after, ok)
	}
	for d := 0; d <= 5; d++ {
		for i := -1; i <= 5; i++ {
			for _, x := range []int{-2, 0, 3} {
				for _, alpha := range []int{-2, -1, 0, 1, 3} {
					after, ok := sparse_vector_int.AxpySelf(d, i, x, alpha)
					if !sparse_vector_int.SpecAxpySelf(d, i, x, alpha, after, ok) {
						t.Fatalf("AxpySelf(%d, %d, %d, %d) = (%d, %v)", d, i, x, alpha, after, ok)
					}
				}
			}
		}
	}
}

// TestGo2leanWitnesses pins, on the real Go code, the two inputs go2lean
// v0.1.3 reports against CloneIsIndependent and PlusAdds (seed 42, trials 9
// and 1).  go2lean does not model maps.Copy — "call to maps.Copy ignored
// (no result, effects not modelled)" — so in its model a clone, and the
// receiver's share of a sum, come back empty.  The library is right: both
// specs hold on these exact inputs, and on every input of the window
// TestSpecsHold covers.
func TestGo2leanWitnesses(t *testing.T) {
	if same, nnz, cloneNnz := sparse_vector_int.CloneIsIndependent(1, []int{-9223372036854775807, 0, 1}); !same || nnz != 1 || cloneNnz != 1 {
		t.Fatalf("CloneIsIndependent(1, [-max, 0, 1]) = (%v, %d, %d), want (true, 1, 1)", same, nnz, cloneNnz)
	}
	want := []int{-8, 6, 4, 6, 6, 0, 0}
	if got := sparse_vector_int.PlusAdds(7, []int{-7, 4}, []int{-1, 2, 4, 6, 6}); !slices.Equal(got, want) {
		t.Fatalf("PlusAdds(7, [-7, 4], [-1, 2, 4, 6, 6]) = %v, want %v", got, want)
	}
}

// TestAxpySelfHandTraced is the whole self-alias witness of the package's own
// TestAxpyAlias, through the wrapper's building blocks: {0:1, 2:3, 3:-2},
// v.Axpy(2, v) gives {0:3, 2:9, 3:-6}, and v.Axpy(-1, v) the zero vector.
func TestAxpySelfHandTraced(t *testing.T) {
	v := sparse_vector.NewSparseVector[int](4)
	v.Put(0, 1)
	v.Put(2, 3)
	v.Put(3, -2)
	v.Axpy(2, v)
	if got := v.Dense(); !slices.Equal(got, []int{3, 0, 9, -6}) {
		t.Fatalf("v.Axpy(2, v) left %v, want [3 0 9 -6]", got)
	}
	v.Axpy(-1, v)
	if got := v.Dense(); !slices.Equal(got, []int{0, 0, 0, 0}) || v.NNz() != 0 {
		t.Fatalf("v.Axpy(-1, v) left %v (NNz %d), want the zero vector", got, v.NNz())
	}
}

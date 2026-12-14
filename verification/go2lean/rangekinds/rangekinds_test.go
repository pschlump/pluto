/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package rangekinds_test

import (
	"testing"

	"github.com/pschlump/pluto/ranges"
	"github.com/pschlump/pluto/verification/go2lean/rangekinds"
)

// TestOraclesAgreeWithRanges checks the arithmetic oracles against the
// library itself, exhaustively over every kind, ends in -3..3 and points in
// -4..4 — the go2lean specs of the range wrappers are only as good as these.
func TestOraclesAgreeWithRanges(t *testing.T) {
	domain := ranges.SignedDomain[int]()
	for kind := 0; kind < 9; kind++ {
		for a := -3; a <= 3; a++ {
			for b := -3; b <= 3; b++ {
				if !rangekinds.Valid(kind, a, b) {
					continue
				}
				r := rangekinds.Make(kind, a, b)
				for v := -4; v <= 4; v++ {
					if got, want := r.Contains(v), rangekinds.In(kind, a, b, v); got != want {
						t.Fatalf("In(kind %d, %d, %d, %d): library %v, oracle %v", kind, a, b, v, got, want)
					}
				}
				set := ranges.NewContiguousSet(r, domain)
				n, ok := set.Len()
				count, fits := rangekinds.Count(kind, a, b)
				if ok != fits || (fits && n != count) {
					t.Fatalf("Count(kind %d, %d, %d): library (%d, %v), oracle (%d, %v)", kind, a, b, n, ok, count, fits)
				}
				// The whole line is not empty, though its size does not fit.
				if set.IsEmpty() != (fits && count == 0) {
					t.Fatalf("set.IsEmpty of kind %d, %d, %d: library %v, oracle %v", kind, a, b, set.IsEmpty(), fits && count == 0)
				}
				if rangekinds.Empty(kind, a, b) != r.IsEmpty() {
					t.Fatalf("Empty(kind %d, %d, %d): library %v, oracle %v", kind, a, b, r.IsEmpty(), rangekinds.Empty(kind, a, b))
				}
				for v := -4; v <= 4; v++ {
					if got, want := set.Contains(v), rangekinds.In(kind, a, b, v); got != want {
						t.Fatalf("set.Contains(%d) of kind %d, %d, %d: library %v, oracle %v", v, kind, a, b, got, want)
					}
					rank, ok := set.Rank(v)
					if ok != rangekinds.In(kind, a, b, v) || (ok && rank != uint64(v-rangekinds.First(kind, a))) {
						t.Fatalf("set.Rank(%d) of kind %d, %d, %d: library (%d, %v)", v, kind, a, b, rank, ok)
					}
				}
				for kind2 := 0; kind2 < 9; kind2++ {
					for c := -3; c <= 3; c++ {
						for d := -3; d <= 3; d++ {
							if !rangekinds.Valid(kind2, c, d) {
								continue
							}
							s := rangekinds.Make(kind2, c, d)
							if got, want := r.Encloses(s), rangekinds.Encloses(kind, a, b, kind2, c, d); got != want {
								t.Fatalf("Encloses(%d,%d,%d; %d,%d,%d): library %v, oracle %v", kind, a, b, kind2, c, d, got, want)
							}
							if got, want := r.IsConnected(s), rangekinds.Connected(kind, a, b, kind2, c, d); got != want {
								t.Fatalf("Connected(%d,%d,%d; %d,%d,%d): library %v, oracle %v", kind, a, b, kind2, c, d, got, want)
							}
							if r.IsConnected(s) {
								for v := -4; v <= 4; v++ {
									if got, want := r.Intersection(s).Contains(v),
										rangekinds.In(kind, a, b, v) && rangekinds.In(kind2, c, d, v); got != want {
										t.Fatalf("Intersection(%d,%d,%d; %d,%d,%d).Contains(%d): library %v, oracle %v", kind, a, b, kind2, c, d, v, got, want)
									}
								}
							}
							for v := -4; v <= 4; v++ {
								if got, want := r.Span(s).Contains(v),
									rangekinds.SpanIn(kind, a, b, kind2, c, d, v); got != want {
									t.Fatalf("Span(%d,%d,%d; %d,%d,%d).Contains(%d): library %v, oracle %v", kind, a, b, kind2, c, d, v, got, want)
								}
							}
						}
					}
				}
			}
		}
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package linked_hash_map_int_test

import (
	"testing"

	"github.com/pschlump/pluto/verification/go2lean/linked_hash_map_int"
)

func TestSpecsHold(t *testing.T) {
	values := []int{-3, 0, 2, 9}
	for _, a := range values {
		for _, b := range values {
			for _, c := range values {
				for _, d := range values {
					n, p, same := linked_hash_map_int.FirstInsertionOrder(a, b, c, d)
					if !linked_hash_map_int.SpecFirstInsertionOrder(a, b, c, d, n, p, same) {
						t.Fatalf("FirstInsertionOrder(%d,%d,%d,%d)", a, b, c, d)
					}
					keys, vals := linked_hash_map_int.UpdateDoesNotMove(a, b, c)
					if !linked_hash_map_int.SpecUpdateDoesNotMove(a, b, c, keys, vals) {
						t.Fatalf("UpdateDoesNotMove(%d,%d,%d)", a, b, c)
					}
				}
			}
		}
	}
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package table_int provides concrete int wrappers for pluto/table.
package table_int

import "github.com/pschlump/pluto/table"

func eqInt(a, b int) bool   { return a == b }
func hashMod4(a int) uint64 { return uint64(a & 3) }
func compareInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func TreeRoundTrip(a, b int) (minimum int, found bool, length int) {
	t := table.NewTreeTableFunc[int, int, int](compareInt, compareInt)
	t.Put(1, 0, a)
	t.Put(0, 0, b)
	cells := t.Cells()
	for cell := range cells {
		return cell.Row, true, t.Len()
	}
	return 0, false, t.Len()
}

// go2lean:spec TreeRoundTrip
func SpecTreeRoundTrip(a, b int, minimum int, found bool, length int) bool {
	return minimum == 0 && found && length == 2
}

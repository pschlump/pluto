/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package table_gobra_test

import (
	"fmt"
	"iter"
	"math/rand"
	"sort"
	"testing"

	"github.com/pschlump/pluto/table"
)

type gobraTable struct {
	row0, col0, value0 int
	row1, col1, value1 int
	size               int
}

func (t *gobraTable) Put(row, column, value int) {
	if t.size > 0 && t.row0 == row && t.col0 == column {
		t.value0 = value
	} else if t.size == 2 && t.row1 == row && t.col1 == column {
		t.value1 = value
	} else if t.size == 0 {
		t.row0, t.col0, t.value0 = row, column, value
		t.size = 1
	} else {
		t.row1, t.col1, t.value1 = row, column, value
		t.size = 2
	}
}

func (t *gobraTable) Delete(row, column int) bool {
	if t.size > 0 && t.row0 == row && t.col0 == column {
		if t.size == 2 {
			t.row0, t.col0, t.value0 = t.row1, t.col1, t.value1
		}
		t.size--
		return true
	}
	if t.size == 2 && t.row1 == row && t.col1 == column {
		t.size = 1
		return true
	}
	return false
}

func (t *gobraTable) cells() []table.Cell[int, int, int] {
	if t.size == 0 {
		return nil
	}
	if t.size == 1 {
		return []table.Cell[int, int, int]{{Row: t.row0, Column: t.col0, Value: t.value0}}
	}
	return []table.Cell[int, int, int]{{Row: t.row0, Column: t.col0, Value: t.value0}, {Row: t.row1, Column: t.col1, Value: t.value1}}
}

type p13GobraTable struct {
	put      func(int, int, int) (int, bool, error)
	delete   func(int, int) (int, bool, error)
	len      func() int
	cells    func() iter.Seq[table.Cell[int, int, int]]
	cellView func(int, int) *table.CellView[int, int, int]
}

func TestGobraTableDifferential(t *testing.T) {
	eq := func(a, b int) bool { return a == b }
	hash := func(a int) uint64 { return uint64(a & 3) }
	compare := func(a, b int) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	}
	rng := rand.New(rand.NewSource(13011))
	for variant := 0; variant < 3; variant++ {
		for trial := 0; trial < 80; trial++ {
			var g gobraTable
			var p p13GobraTable
			switch variant {
			case 0:
				t := table.NewHashTableFunc[int, int, int](eq, hash, eq, hash)
				p = p13GobraTable{
					put:    func(r, c, v int) (int, bool, error) { old, found := t.Put(r, c, v); return old, found, nil },
					delete: func(r, c int) (int, bool, error) { old, found := t.Delete(r, c); return old, found, nil },
					len:    t.Len, cells: t.Cells, cellView: t.CellView,
				}
			case 1:
				t := table.NewTreeTableFunc[int, int, int](compare, compare)
				p = p13GobraTable{
					put:    func(r, c, v int) (int, bool, error) { old, found := t.Put(r, c, v); return old, found, nil },
					delete: func(r, c int) (int, bool, error) { old, found := t.Delete(r, c); return old, found, nil },
					len:    t.Len, cells: t.Cells, cellView: t.CellView,
				}
			default:
				t := table.NewArrayTableFunc[int, int, int]([]int{0, 1}, []int{0, 1}, eq, hash, eq, hash)
				p = p13GobraTable{put: t.Put, delete: t.Delete, len: t.Len, cells: t.Cells, cellView: t.CellView}
			}
			for step := 0; step < 80; step++ {
				r, c := rng.Intn(2), rng.Intn(2)
				contains := g.size > 0 && g.row0 == r && g.col0 == c || g.size == 2 && g.row1 == r && g.col1 == c
				op := rng.Intn(6)
				if g.size == 2 && !contains && op < 3 {
					op = 3 + rng.Intn(3)
				}
				switch op {
				case 0, 1:
					g.Put(r, c, step)
					if _, _, err := p.put(r, c, step); err != nil {
						t.Fatal(err)
					}
				case 2:
					g.Put(r, c, step)
					if _, _, err := p.cellView(r, c).Put(step); err != nil {
						t.Fatal(err)
					}
				case 3, 4:
					gd := g.Delete(r, c)
					_, pd, err := p.delete(r, c)
					if err != nil || gd != pd {
						t.Fatalf("Delete mismatch: %v %v %v", gd, pd, err)
					}
				default:
					gd := g.Delete(r, c)
					_, pd, err := p.cellView(r, c).Delete()
					if err != nil || gd != pd {
						t.Fatalf("view Delete mismatch: %v %v %v", gd, pd, err)
					}
				}
				var cells []table.Cell[int, int, int]
				for cell := range p.cells() {
					cells = append(cells, cell)
				}
				if p.len() != g.size || p13CellSnapshot(cells) != p13CellSnapshot(g.cells()) {
					t.Fatalf("variant %d step %d: production=%v model=%v", variant, step, cells, g.cells())
				}
			}
		}
	}
}

func p13CellSnapshot(cells []table.Cell[int, int, int]) string {
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].Row != cells[j].Row {
			return cells[i].Row < cells[j].Row
		}
		if cells[i].Column != cells[j].Column {
			return cells[i].Column < cells[j].Column
		}
		return cells[i].Value < cells[j].Value
	})
	return fmt.Sprint(cells)
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package immutable_gobra_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/immutable"
)

type gobraList struct{ values []int }

func newGobraList(input []int) *gobraList {
	return &gobraList{values: append([]int(nil), input...)}
}

func (l *gobraList) Slice() []int { return append([]int(nil), l.values...) }

func (l *gobraList) SubList(start, end int) *gobraList {
	values := make([]int, end-start)
	for i := 0; i < end-start; i++ {
		values[i] = l.values[start+i]
	}
	return &gobraList{values: values}
}

func TestGobraImmutableListDifferential(t *testing.T) {
	inputs := [][]int{nil, {}, {1}, {3, 1, 4, 1, 5}, {-2, 0, 9, -7}}
	for _, input := range inputs {
		g := newGobraList(input)
		p := immutable.NewList(input)
		if !slices.Equal(g.Slice(), p.Slice()) {
			t.Fatalf("NewList(%v) mismatch", input)
		}
		for start := 0; start <= len(input); start++ {
			for end := start; end <= len(input); end++ {
				gs := g.SubList(start, end)
				ps := p.SubList(start, end)
				if !slices.Equal(gs.Slice(), ps.Slice()) {
					t.Fatalf("SubList(%v,%d,%d): gobra=%v pluto=%v", input, start, end, gs.Slice(), ps.Slice())
				}
				mutated := ps.Slice()
				if len(mutated) > 0 {
					mutated[0] = 999
					if reflect.DeepEqual(mutated, ps.Slice()) {
						t.Fatalf("Slice exposed immutable backing for %v", input)
					}
				}
			}
		}
		if len(input) > 0 {
			input[0] = 999
			if p.Slice()[0] == 999 {
				t.Fatal("NewList retained caller backing slice")
			}
		}
	}
}

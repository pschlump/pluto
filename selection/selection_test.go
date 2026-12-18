package selection

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

type intSelection struct {
	name string
	call func([]int, int) (int, error)
}

var intSelections = []intSelection{
	{name: "quickselect", call: Select[int]},
	{name: "BFPRT", call: SelectBFPRT[int]},
	{name: "introselect", call: SelectIntro[int]},
}

func checkIntSelection(t *testing.T, algorithm intSelection, original []int, k int) {
	t.Helper()
	data := slices.Clone(original)
	got, err := algorithm.call(data, k)
	if err != nil {
		t.Fatalf("%s: n=%d k=%d: %v", algorithm.name, len(original), k, err)
	}
	ordered := slices.Clone(original)
	slices.Sort(ordered)
	if got != ordered[k] || data[k] != ordered[k] {
		t.Fatalf("%s: n=%d k=%d: got value=%d slot=%d, want %d", algorithm.name, len(original), k, got, data[k], ordered[k])
	}
	for i, value := range data {
		if i < k && cmp.Compare(value, got) > 0 || i > k && cmp.Compare(value, got) < 0 {
			t.Fatalf("%s: n=%d k=%d: partition violated at %d: %v", algorithm.name, len(original), k, i, data)
		}
	}
	slices.Sort(data)
	if !slices.Equal(data, ordered) {
		t.Fatalf("%s: n=%d k=%d: result is not a permutation", algorithm.name, len(original), k)
	}
}

func TestEveryKSmall(t *testing.T) {
	for n := 1; n <= 65; n++ {
		original := make([]int, n)
		for i := range original {
			original[i] = (i*37+n*11)%19 - 9
		}
		for _, algorithm := range intSelections {
			for k := range n {
				checkIntSelection(t, algorithm, original, k)
			}
		}
	}
}

func TestExhaustivePermutations(t *testing.T) {
	for n := 1; n <= 7; n++ {
		data := make([]int, n)
		var generate func(int)
		generate = func(position int) {
			if position == n {
				for _, algorithm := range intSelections {
					for k := range n {
						checkIntSelection(t, algorithm, data, k)
					}
				}
				return
			}
			for value := 1; value <= n; value++ {
				if slices.Contains(data[:position], value) {
					continue
				}
				data[position] = value
				generate(position + 1)
			}
		}
		generate(0)
	}
}

func TestInvalidIndexDoesNotModifyData(t *testing.T) {
	original := []int{3, 1, 2}
	for _, algorithm := range intSelections {
		for _, data := range [][]int{nil, {}, slices.Clone(original)} {
			for _, k := range []int{-1, len(data), len(data) + 1} {
				work := slices.Clone(data)
				got, err := algorithm.call(work, k)
				if got != 0 || !errors.Is(err, ErrIndex) {
					t.Errorf("%s: len=%d k=%d: got (%d, %v), want (0, ErrIndex)", algorithm.name, len(data), k, got, err)
				}
				if !slices.Equal(work, data) {
					t.Errorf("%s: invalid k modified data: got %v want %v", algorithm.name, work, data)
				}
			}
		}
	}
}

func TestFuncInvalidIndexAndNilComparator(t *testing.T) {
	calls := []struct {
		name string
		call func([]int, int, func(int, int) int) (int, error)
	}{
		{name: "SelectFunc", call: SelectFunc[int]},
		{name: "SelectBFPRTFunc", call: SelectBFPRTFunc[int]},
		{name: "SelectIntroFunc", call: SelectIntroFunc[int]},
	}
	for _, test := range calls {
		data := []int{2, 1}
		got, err := test.call(data, -1, cmp.Compare[int])
		if got != 0 || !errors.Is(err, ErrIndex) || !slices.Equal(data, []int{2, 1}) {
			t.Errorf("%s: invalid k returned (%d, %v), data %v", test.name, got, err, data)
		}
		func() {
			defer func() {
				r := recover()
				if r == nil || !strings.Contains(r.(string), test.name) {
					t.Errorf("%s: nil comparator panic = %v", test.name, r)
				}
			}()
			test.call(nil, 0, nil)
		}()
	}
}

func TestSelectFuncRecordsAndDescending(t *testing.T) {
	type record struct {
		key int
		id  int
	}
	compareKey := func(a, b record) int { return cmp.Compare(a.key, b.key) }
	calls := []struct {
		name string
		call func([]record, int, func(record, record) int) (record, error)
	}{
		{name: "quickselect", call: SelectFunc[record]},
		{name: "BFPRT", call: SelectBFPRTFunc[record]},
		{name: "introselect", call: SelectIntroFunc[record]},
	}
	original := []record{{3, 0}, {1, 1}, {3, 2}, {2, 3}, {1, 4}, {4, 5}}
	for _, test := range calls {
		for k := range original {
			data := slices.Clone(original)
			got, err := test.call(data, k, compareKey)
			if err != nil {
				t.Fatalf("%s: k=%d: %v", test.name, k, err)
			}
			ordered := slices.Clone(original)
			slices.SortStableFunc(ordered, compareKey)
			if got.key != ordered[k].key || data[k] != got {
				t.Errorf("%s: k=%d: got %+v slot %+v, want key %d", test.name, k, got, data[k], ordered[k].key)
			}
			slices.SortFunc(data, func(a, b record) int {
				if c := compareKey(a, b); c != 0 {
					return c
				}
				return cmp.Compare(a.id, b.id)
			})
			slices.SortFunc(ordered, func(a, b record) int {
				if c := compareKey(a, b); c != 0 {
					return c
				}
				return cmp.Compare(a.id, b.id)
			})
			if !slices.Equal(data, ordered) {
				t.Errorf("%s: k=%d: satellite data lost", test.name, k)
			}
		}

	}
}

func TestSelectFuncDescending(t *testing.T) {
	calls := []struct {
		name string
		call func([]int, int, func(int, int) int) (int, error)
	}{
		{name: "quickselect", call: SelectFunc[int]},
		{name: "BFPRT", call: SelectBFPRTFunc[int]},
		{name: "introselect", call: SelectIntroFunc[int]},
	}
	ordered := []int{5, 5, 4, 4, 3, 2, 1, 1, 0}
	for _, test := range calls {
		for k := range ordered {
			data := []int{5, 1, 4, 1, 3, 2, 5, 0, 4}
			got, err := test.call(data, k, func(a, b int) int { return cmp.Compare(b, a) })
			if err != nil || got != ordered[k] {
				t.Errorf("%s: descending k=%d: got (%d, %v), want %d", test.name, k, got, err, ordered[k])
			}
		}
	}
}

func TestStringsAndFloats(t *testing.T) {
	stringsInput := []string{"pear", "apple", "fig", "apple", "date"}
	orderedStrings := []string{"apple", "apple", "date", "fig", "pear"}
	for _, algorithm := range intSelections {
		var call func([]string, int) (string, error)
		switch algorithm.name {
		case "quickselect":
			call = Select[string]
		case "BFPRT":
			call = SelectBFPRT[string]
		case "introselect":
			call = SelectIntro[string]
		}
		for k, want := range orderedStrings {
			got, err := call(slices.Clone(stringsInput), k)
			if err != nil || got != want {
				t.Errorf("%s: string k=%d: got (%q, %v), want %q", algorithm.name, k, got, err, want)
			}
		}
	}

	floatCalls := []func([]float64, int) (float64, error){Select[float64], SelectBFPRT[float64], SelectIntro[float64]}
	for _, call := range floatCalls {
		got, err := call([]float64{1, math.NaN(), -1}, 0)
		if err != nil || !math.IsNaN(got) {
			t.Errorf("NaN first order statistic: got (%v, %v)", got, err)
		}
	}
}

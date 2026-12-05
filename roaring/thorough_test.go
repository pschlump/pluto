package roaring

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"sort"
	"testing"
)

func sortedModel(model map[uint32]struct{}) []uint32 {
	result := make([]uint32, 0, len(model))
	for value := range model {
		result = append(result, value)
	}
	slices.Sort(result)
	return result
}

func TestDifferentialMutationModel(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	var bitmap Bitmap
	model := make(map[uint32]struct{})
	for step := 0; step < 20_000; step++ {
		value := rng.Uint32()
		if step%3 != 0 {
			value = uint32(rng.IntN(30_000))
		}
		_, present := model[value]
		if rng.IntN(3) == 0 {
			if changed := bitmap.Remove(value); changed != present {
				t.Fatalf("step=%d remove(%d)=%t present=%t", step, value, changed, present)
			}
			delete(model, value)
		} else {
			if changed := bitmap.Add(value); changed != !present {
				t.Fatalf("step=%d add(%d)=%t present=%t", step, value, changed, !present)
			}
			model[value] = struct{}{}
		}
		if !bitmap.validate() {
			t.Fatalf("invalid at step %d", step)
		}
		if step%500 == 0 {
			if !slices.Equal(bitmap.ToSlice(), sortedModel(model)) {
				t.Fatalf("model mismatch at step %d", step)
			}
		}
	}
	for value := uint32(0); value < 30_000; value += 97 {
		_, expected := model[value]
		if bitmap.Contains(value) != expected || bitmap.Rank(value) != uint64(len(filterLessEqual(sortedModel(model), value))) {
			t.Fatalf("query mismatch at %d", value)
		}
	}
}

func filterLessEqual(values []uint32, value uint32) []uint32 {
	return values[:sort.Search(len(values), func(index int) bool { return values[index] > value })]
}

func applyModel(left, right map[uint32]struct{}, op operation) map[uint32]struct{} {
	result := make(map[uint32]struct{})
	if op == union || op == xor || op == difference {
		for value := range left {
			_, inRight := right[value]
			if op == union || op == difference && !inRight || op == xor && !inRight {
				result[value] = struct{}{}
			}
		}
	}
	if op == union || op == xor {
		for value := range right {
			_, inLeft := left[value]
			if op == union || !inLeft {
				result[value] = struct{}{}
			}
		}
	}
	if op == intersect {
		for value := range left {
			if _, found := right[value]; found {
				result[value] = struct{}{}
			}
		}
	}
	return result
}

func TestDifferentialAlgebraModel(t *testing.T) {
	rng := rand.New(rand.NewPCG(100, 200))
	for trial := 0; trial < 100; trial++ {
		left, right := New(), New()
		leftModel, rightModel := map[uint32]struct{}{}, map[uint32]struct{}{}
		for n := 0; n < 5000; n++ {
			value := uint32(rng.IntN(20_000))
			if n%5 == 0 {
				value = rng.Uint32()
			}
			if rng.IntN(2) == 0 {
				left.Add(value)
				leftModel[value] = struct{}{}
			} else {
				right.Add(value)
				rightModel[value] = struct{}{}
			}
		}
		operations := []struct {
			name string
			op   operation
			got  *Bitmap
		}{
			{"intersection", intersect, left.Intersection(right)},
			{"union", union, left.Union(right)},
			{"difference", difference, left.Difference(right)},
			{"reverse difference", difference, right.Difference(left)},
			{"xor", xor, left.Xor(right)},
		}
		for _, test := range operations {
			modelLeft, modelRight := leftModel, rightModel
			if test.name == "reverse difference" {
				modelLeft, modelRight = rightModel, leftModel
			}
			want := sortedModel(applyModel(modelLeft, modelRight, test.op))
			if got := test.got.ToSlice(); !reflect.DeepEqual(got, want) || !test.got.validate() {
				t.Fatalf("trial=%d %s got %d values want %d valid=%t", trial, test.name, len(got), len(want), test.got.validate())
			}
		}
		if !left.Union(right).Equal(right.Union(left)) || !left.Xor(right).Equal(right.Xor(left)) {
			t.Fatal("commutative algebra mismatch")
		}
	}
}

func TestAlgebraConversionAndEmptyResults(t *testing.T) {
	left, right := New(), New()
	for value := uint32(0); value < 5000; value++ {
		left.Add(value)
		if value < 4097 {
			right.Add(value)
		}
	}
	if got := left.Intersection(right); got.Cardinality() != 4097 || got.containers[0].words == nil {
		t.Fatal("bitset intersection")
	}
	if got := left.Difference(right); got.Cardinality() != 903 || got.containers[0].words != nil {
		t.Fatal("bitset-array difference did not normalize")
	}
	if got := right.Difference(left); !got.IsEmpty() || len(got.containers) != 0 {
		t.Fatal("empty algebra result")
	}
	if got := left.Xor(right); got.Cardinality() != 903 || got.containers[0].words != nil {
		t.Fatal("mixed xor")
	}
}

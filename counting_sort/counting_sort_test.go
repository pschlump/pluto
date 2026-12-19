/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package counting_sort_test

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"sort"
	"sync"
	"testing"

	"github.com/pschlump/pluto/counting_sort"
)

type record struct {
	key    int
	serial int
	name   string
}

func TestSortNegativeKeysAndStability(t *testing.T) {
	input := []record{
		{key: 2, serial: 0, name: "two-first"},
		{key: -3, serial: 1, name: "negative-first"},
		{key: 2, serial: 2, name: "two-second"},
		{key: 0, serial: 3, name: "zero"},
		{key: -3, serial: 4, name: "negative-second"},
		{key: 2, serial: 5, name: "two-third"},
	}
	original := slices.Clone(input)
	got, err := counting_sort.Sort(input, -3, 2, func(value record) int { return value.key })
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []int{1, 4, 3, 0, 2, 5}
	for i, serial := range wantOrder {
		if got[i] != input[serial] {
			t.Fatalf("result[%d] = %#v, want original record %d", i, got[i], serial)
		}
	}
	if !slices.Equal(input, original) {
		t.Fatalf("input modified: got %#v, want %#v", input, original)
	}
	if len(got) > 0 && &got[0] == &input[0] {
		t.Fatal("result aliases input")
	}
}

func TestSortEmptySingleAndAllEqual(t *testing.T) {
	empty, err := counting_sort.Sort([]int(nil), 0, 0, func(value int) int { return value })
	if err != nil {
		t.Fatal(err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty result = %#v, want non-nil empty slice", empty)
	}

	single, err := counting_sort.Sort([]int{-7}, -7, -7, func(value int) int { return value })
	if err != nil || !slices.Equal(single, []int{-7}) {
		t.Fatalf("single result = %v, error = %v", single, err)
	}

	input := []record{{key: 4, serial: 0}, {key: 4, serial: 1}, {key: 4, serial: 2}, {key: 4, serial: 3}}
	got, err := counting_sort.Sort(input, 4, 4, func(value record) int { return value.key })
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, input) {
		t.Fatalf("all-equal order = %#v, want %#v", got, input)
	}
}

func TestSortByteRuneAndEnumerationKeys(t *testing.T) {
	t.Run("byte", func(t *testing.T) {
		input := []byte{255, 0, 128, 0, 7, 255}
		got, err := counting_sort.Sort(input, 0, 255, func(value byte) int { return int(value) })
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, []byte{0, 0, 7, 128, 255, 255}) {
			t.Fatalf("byte result = %v", got)
		}
	})

	t.Run("rune", func(t *testing.T) {
		input := []rune{'Ω', 'a', '界', 'a', 0, '\U0010FFFF'}
		got, err := counting_sort.Sort(input, 0, int(0x10FFFF), func(value rune) int { return int(value) })
		if err != nil {
			t.Fatal(err)
		}
		want := slices.Clone(input)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("rune result = %v, want %v", got, want)
		}
	})

	t.Run("enumeration", func(t *testing.T) {
		type color uint8
		const (
			red color = iota
			green
			blue
		)
		input := []color{blue, red, green, red}
		got, err := counting_sort.Sort(input, int(red), int(blue), func(value color) int { return int(value) })
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, []color{red, red, green, blue}) {
			t.Fatalf("enumeration result = %v", got)
		}
	})
}

func TestInvalidRanges(t *testing.T) {
	key := func(value int) int { return value }
	for _, test := range []struct {
		name     string
		min, max int
		want     error
	}{
		{name: "emptyRange", min: 1, max: 0, want: counting_sort.ErrInvalidRange},
		{name: "reversedExtremes", min: math.MaxInt, max: math.MinInt, want: counting_sort.ErrInvalidRange},
		{name: "aboveLimit", min: 0, max: counting_sort.MaxKeyRange, want: counting_sort.ErrRangeTooLarge},
		{name: "fullIntRange", min: math.MinInt, max: math.MaxInt, want: counting_sort.ErrRangeTooLarge},
		{name: "extremeSpan", min: math.MinInt, max: math.MaxInt - 1, want: counting_sort.ErrRangeTooLarge},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := counting_sort.Sort([]int{0}, test.min, test.max, key)
			if got != nil || !errors.Is(err, test.want) {
				t.Fatalf("result = %v, error = %v, want nil and %v", got, err, test.want)
			}
		})
	}
}

func TestOutOfRangeKeys(t *testing.T) {
	for _, test := range []struct {
		name string
		key  int
	}{
		{name: "below", key: -8},
		{name: "above", key: 8},
		{name: "minimumInt", key: math.MinInt},
		{name: "maximumInt", key: math.MaxInt},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := []int{0, 1, test.key, 2}
			original := slices.Clone(input)
			got, err := counting_sort.Sort(input, -2, 2, func(value int) int { return value })
			if got != nil || !errors.Is(err, counting_sort.ErrKeyOutOfRange) {
				t.Fatalf("result = %v, error = %v", got, err)
			}
			var keyErr *counting_sort.KeyError
			if !errors.As(err, &keyErr) {
				t.Fatalf("error type = %T, want *KeyError", err)
			}
			if keyErr.Index != 2 || keyErr.Key != test.key || keyErr.MinKey != -2 || keyErr.MaxKey != 2 {
				t.Fatalf("KeyError = %#v", keyErr)
			}
			if !slices.Equal(input, original) {
				t.Fatalf("input modified on error: %v", input)
			}
		})
	}
}

func TestNilKeyFunction(t *testing.T) {
	got, err := counting_sort.Sort([]int{1}, 0, 2, nil)
	if got != nil || !errors.Is(err, counting_sort.ErrNilKeyFunc) {
		t.Fatalf("result = %v, error = %v", got, err)
	}
}

func TestKeyFunctionCalledOncePerRecord(t *testing.T) {
	calls := 0
	input := []int{3, 1, 2, 1}
	_, err := counting_sort.Sort(input, 1, 3, func(value int) int {
		calls++
		return value
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != len(input) {
		t.Fatalf("key function calls = %d, want %d", calls, len(input))
	}
}

func TestRandomizedStableOracle(t *testing.T) {
	random := rand.New(rand.NewSource(42))
	for trial := 0; trial < 1000; trial++ {
		n := random.Intn(300)
		minKey := random.Intn(101) - 50
		width := random.Intn(40)
		maxKey := minKey + width
		input := make([]record, n)
		for i := range input {
			input[i] = record{key: minKey + random.Intn(width+1), serial: i, name: fmt.Sprintf("trial-%d-record-%d", trial, i)}
		}
		original := slices.Clone(input)
		want := slices.Clone(input)
		sort.SliceStable(want, func(i, j int) bool { return want[i].key < want[j].key })
		got, err := counting_sort.Sort(input, minKey, maxKey, func(value record) int { return value.key })
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("trial %d: stable result mismatch", trial)
		}
		if !slices.Equal(input, original) {
			t.Fatalf("trial %d: input modified", trial)
		}
	}
}

func TestConcurrentIndependentSorts(t *testing.T) {
	var wait sync.WaitGroup
	errorsFound := make(chan error, 8)
	for worker := 0; worker < cap(errorsFound); worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for iteration := 0; iteration < 100; iteration++ {
				input := []int{5, 1, 3, 1, 4, 2}
				got, err := counting_sort.Sort(input, 1, 5, func(value int) int { return value })
				if err != nil {
					errorsFound <- err
					return
				}
				if !slices.Equal(got, []int{1, 1, 2, 3, 4, 5}) {
					errorsFound <- fmt.Errorf("result = %v", got)
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Error(err)
	}
}

var benchmarkResult []int

func BenchmarkSort(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		for _, width := range []int{16, 256, 4096} {
			for _, algorithm := range []string{"counting", "stableComparison"} {
				b.Run(fmt.Sprintf("n=%d/k=%d/%s", n, width, algorithm), func(b *testing.B) {
					input := make([]int, n)
					state := uint32(42)
					for i := range input {
						state = state*1664525 + 1013904223
						input[i] = int(state>>8) % width
					}
					b.SetBytes(int64(n * 8))
					b.ReportAllocs()
					b.ResetTimer()
					for range b.N {
						if algorithm == "counting" {
							var err error
							benchmarkResult, err = counting_sort.Sort(input, 0, width-1, func(value int) int { return value })
							if err != nil {
								b.Fatal(err)
							}
						} else {
							benchmarkResult = slices.Clone(input)
							slices.SortStableFunc(benchmarkResult, func(a, b int) int { return a - b })
						}
					}
				})
			}
		}
	}
}

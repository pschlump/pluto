package selection

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
)

func TestRandomizedAgainstSort(t *testing.T) {
	random := rand.New(rand.NewPCG(42, 7))
	for range 600 {
		n := 1 + random.IntN(500)
		original := make([]int, n)
		for i := range original {
			original[i] = random.IntN(41) - 20
		}
		k := random.IntN(n)
		for _, algorithm := range intSelections {
			checkIntSelection(t, algorithm, original, k)
		}
	}
}

func TestNaivePivotAdversaries(t *testing.T) {
	const n = 20001
	shapes := map[string][]int{
		"sorted":    make([]int, n),
		"reverse":   make([]int, n),
		"organPipe": make([]int, n),
		"sawtooth":  make([]int, n),
		"allEqual":  make([]int, n),
	}
	for i := range n {
		shapes["sorted"][i] = i
		shapes["reverse"][i] = n - i
		shapes["organPipe"][i] = min(i, n-1-i)
		shapes["sawtooth"][i] = i % 17
		shapes["allEqual"][i] = 7
	}
	for _, original := range shapes {
		for _, k := range []int{0, n / 3, n / 2, n - 1} {
			for _, algorithm := range intSelections {
				checkIntSelection(t, algorithm, original, k)
			}
		}
	}
}

func TestForcedIntroselectFallback(t *testing.T) {
	random := rand.New(rand.NewPCG(9, 12))
	for _, n := range []int{17, 18, 31, 32, 127, 128, 1000, 4097} {
		original := make([]int, n)
		for i := range original {
			original[i] = random.IntN(31) - 15
		}
		ordered := slices.Clone(original)
		slices.Sort(ordered)
		for _, k := range []int{0, n / 3, n / 2, n - 1} {
			data := slices.Clone(original)
			got := selectIntro(data, 0, n-1, k, 0, cmp.Compare[int])
			if got != ordered[k] || data[k] != ordered[k] {
				t.Fatalf("forced fallback n=%d k=%d: got %d slot %d, want %d", n, k, got, data[k], ordered[k])
			}
			slices.Sort(data)
			if !slices.Equal(data, ordered) {
				t.Fatalf("forced fallback n=%d k=%d: not a permutation", n, k)
			}
		}
	}
}

func TestMedianOfMediansSmallGroups(t *testing.T) {
	for n := 1; n <= 100; n++ {
		original := make([]int, n)
		for i := range original {
			original[i] = (i*29 + n) % 23
		}
		data := slices.Clone(original)
		pivot := medianOfMedians(data, 0, n-1, cmp.Compare[int])
		if pivot < 0 || pivot >= n {
			t.Fatalf("n=%d: pivot index %d out of range", n, pivot)
		}
		slices.Sort(data)
		slices.Sort(original)
		if !slices.Equal(data, original) {
			t.Fatalf("n=%d: median-of-medians changed the multiset", n)
		}
	}
}

func TestConcurrentDisjointSlices(t *testing.T) {
	var wait sync.WaitGroup
	for worker := range 24 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for round := range 30 {
				data := []int{9, worker, round, 3, 3, -1, 8}
				k := round % len(data)
				ordered := slices.Clone(data)
				slices.Sort(ordered)
				for _, algorithm := range intSelections {
					work := slices.Clone(data)
					got, err := algorithm.call(work, k)
					if err != nil || got != ordered[k] {
						t.Errorf("worker=%d round=%d %s: got (%d, %v), want %d", worker, round, algorithm.name, got, err, ordered[k])
					}
				}
			}
		}()
	}
	wait.Wait()
}

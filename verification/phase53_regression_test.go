package verification

import (
	"math/rand"
	"sort"
	"testing"

	"github.com/pschlump/pluto/counting_sort"
	"github.com/pschlump/pluto/lcs_subsequence"
	"github.com/pschlump/pluto/selection"
)

func TestPhase53SequenceRegression(t *testing.T) {
	rng := rand.New(rand.NewSource(53))
	for trial := 0; trial < 150; trial++ {
		n := 1 + rng.Intn(70)
		values := make([]int, n)
		for i := range values {
			values[i] = rng.Intn(9) - 4
		}
		reference := append([]int(nil), values...)
		sort.Ints(reference)
		for k := 0; k < n; k++ {
			for _, choose := range []func([]int, int) (int, error){selection.Select[int], selection.SelectBFPRT[int], selection.SelectIntro[int]} {
				input := append([]int(nil), values...)
				got, err := choose(input, k)
				if err != nil || got != reference[k] {
					t.Fatalf("trial %d k %d: got %d, %v want %d", trial, k, got, err, reference[k])
				}
			}
		}

		type record struct {
			key, serial int
		}
		records := make([]record, n)
		for i, key := range values {
			records[i] = record{key: key, serial: i}
		}
		got, err := counting_sort.Sort(records, -4, 4, func(r record) int { return r.key })
		if err != nil {
			t.Fatal(err)
		}
		want := append([]record(nil), records...)
		sort.SliceStable(want, func(i, j int) bool { return want[i].key < want[j].key })
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("unstable counting output at %d: %#v != %#v", i, got, want)
			}
		}
	}
}

func TestPhase53LCSRegression(t *testing.T) {
	for maskA := 0; maskA < 128; maskA++ {
		a := phase53Bits(maskA)
		for maskB := 0; maskB < 128; maskB++ {
			b := phase53Bits(maskB)
			want := phase53LCSLength(a, b)
			witness := lcs_subsequence.Subsequence(a, b)
			if got := lcs_subsequence.Length(a, b); got != want || len(witness) != want {
				t.Fatalf("LCS(%v,%v): length %d witness %d want %d", a, b, got, len(witness), want)
			}
			if !phase53Subsequence(witness, a) || !phase53Subsequence(witness, b) {
				t.Fatalf("invalid witness %v for %v and %v", witness, a, b)
			}
			again := lcs_subsequence.Subsequence(a, b)
			for i := range witness {
				if witness[i] != again[i] {
					t.Fatalf("nondeterministic witness %v and %v", witness, again)
				}
			}
		}
	}
}

func phase53Bits(mask int) []int {
	var result []int
	for i := 0; i < 7; i++ {
		if mask&(1<<i) != 0 {
			result = append(result, i%3)
		}
	}
	return result
}

func phase53LCSLength(a, b []int) int {
	previous := make([]int, len(b)+1)
	for _, x := range a {
		current := make([]int, len(b)+1)
		for j, y := range b {
			if x == y {
				current[j+1] = previous[j] + 1
			} else {
				current[j+1] = max(previous[j+1], current[j])
			}
		}
		previous = current
	}
	return previous[len(b)]
}

func phase53Subsequence(sub, whole []int) bool {
	position := 0
	for _, value := range whole {
		if position < len(sub) && value == sub[position] {
			position++
		}
	}
	return position == len(sub)
}

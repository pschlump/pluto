package lcs_subsequence_test

import (
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	lcs "github.com/pschlump/pluto/lcs_subsequence"
)

func TestLength(t *testing.T) {
	tests := []struct {
		name string
		a, b []string
		want int
	}{
		{name: "both nil"},
		{name: "empty a", b: []string{"a"}},
		{name: "empty b", a: []string{"a"}},
		{name: "disjoint", a: []string{"a", "b"}, b: []string{"c", "d"}},
		{name: "identical", a: []string{"a", "b", "c"}, b: []string{"a", "b", "c"}, want: 3},
		{name: "classic", a: []string{"A", "G", "G", "T", "A", "B"}, b: []string{"G", "X", "T", "X", "A", "Y", "B"}, want: 4},
		{name: "repeated", a: []string{"a", "a", "a", "a"}, b: []string{"a", "a"}, want: 2},
		{name: "interleaved", a: []string{"a", "b", "c", "d"}, b: []string{"b", "a", "d", "c"}, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lcs.Length(tt.a, tt.b); got != tt.want {
				t.Fatalf("Length(%v, %v) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSubsequence(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{name: "empty"},
		{name: "disjoint", a: []int{1, 2}, b: []int{3, 4}},
		{name: "identical", a: []int{1, 2, 3}, b: []int{1, 2, 3}, want: []int{1, 2, 3}},
		{name: "gaps", a: []int{1, 9, 2, 8, 3}, b: []int{1, 7, 2, 6, 3}, want: []int{1, 2, 3}},
		{name: "repeated", a: []int{1, 1, 1, 1}, b: []int{1, 1}, want: []int{1, 1}},
		{name: "deterministic tie", a: []int{1, 2}, b: []int{2, 1}, want: []int{2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lcs.Subsequence(tt.a, tt.b); !slices.Equal(got, tt.want) {
				t.Fatalf("Subsequence(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestUnicodeRunes(t *testing.T) {
	a := []rune("🚀a🌟b🌍")
	b := []rune("x🚀🌟y🌍")
	want := []rune("🚀🌟🌍")
	if got := lcs.Length(a, b); got != len(want) {
		t.Fatalf("Length() = %d, want %d", got, len(want))
	}
	if got := lcs.Subsequence(a, b); !slices.Equal(got, want) {
		t.Fatalf("Subsequence() = %q, want %q", got, want)
	}
}

type record struct {
	key     int
	name    string
	payload []int
}

func recordEqual(a, b record) bool { return a.key == b.key }

func TestGenericValuesAndEquality(t *testing.T) {
	a := []record{{1, "a1", []int{1}}, {2, "a2", nil}, {1, "a3", []int{3}}, {3, "a4", nil}}
	b := []record{{9, "b0", nil}, {1, "b1", nil}, {2, "b2", nil}, {1, "b3", nil}, {3, "b4", nil}}
	want := []record{a[0], a[1], a[2], a[3]}
	if got := lcs.LengthFunc(a, b, recordEqual); got != len(want) {
		t.Fatalf("LengthFunc() = %d, want %d", got, len(want))
	}
	got := lcs.SubsequenceFunc(a, b, recordEqual)
	if !slices.EqualFunc(got, want, func(x, y record) bool { return x.name == y.name }) {
		t.Fatalf("SubsequenceFunc() = %v, want values %v", got, want)
	}
}

func TestEarliestMatchForSingleElementBase(t *testing.T) {
	a := []record{{1, "first", nil}, {1, "second", nil}}
	b := []record{{1, "other", nil}}
	got := lcs.SubsequenceFunc(a, b, recordEqual)
	if len(got) != 1 || got[0].name != "first" {
		t.Fatalf("SubsequenceFunc() = %v, want first matching value", got)
	}
}

func TestNilEqualityPanics(t *testing.T) {
	for _, tt := range []struct {
		name string
		call func()
	}{
		{name: "LengthFunc", call: func() { lcs.LengthFunc([]int{1}, []int{1}, nil) }},
		{name: "LengthFunc empty", call: func() { lcs.LengthFunc[int](nil, nil, nil) }},
		{name: "SubsequenceFunc", call: func() { lcs.SubsequenceFunc([]int{1}, []int{1}, nil) }},
		{name: "SubsequenceFunc empty", call: func() { lcs.SubsequenceFunc[int](nil, nil, nil) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			tt.call()
		})
	}
}

func TestInputsUnmodified(t *testing.T) {
	a := []int{1, 2, 1, 3, 2}
	b := []int{2, 1, 3, 1, 2}
	aBefore, bBefore := slices.Clone(a), slices.Clone(b)
	_ = lcs.Length(a, b)
	_ = lcs.Subsequence(a, b)
	if !slices.Equal(a, aBefore) || !slices.Equal(b, bBefore) {
		t.Fatalf("inputs modified: a=%v b=%v", a, b)
	}
}

func TestExhaustiveSmallSequences(t *testing.T) {
	sequences := binarySequencesThrough(5)
	for _, a := range sequences {
		for _, b := range sequences {
			want := oracleLength(a, b)
			if got := lcs.Length(a, b); got != want {
				t.Fatalf("Length(%v, %v) = %d, want %d", a, b, got, want)
			}
			got := lcs.Subsequence(a, b)
			validateSubsequence(t, a, b, got, want)
		}
	}
}

func TestRandomizedAgainstFullTable(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 17))
	for trial := 0; trial < 600; trial++ {
		a := randomSlice(rng, rng.IntN(61), 9)
		b := randomSlice(rng, rng.IntN(56), 9)
		want := oracleLength(a, b)
		if got := lcs.Length(a, b); got != want {
			t.Fatalf("trial %d: Length() = %d, want %d", trial, got, want)
		}
		got := lcs.Subsequence(a, b)
		validateSubsequence(t, a, b, got, want)
	}
}

func TestLargeLinearSpaceReconstruction(t *testing.T) {
	rng := rand.New(rand.NewPCG(91, 7))
	a := randomSlice(rng, 600, 11)
	b := randomSlice(rng, 500, 11)
	want := oracleLength(a, b)
	got := lcs.Subsequence(a, b)
	validateSubsequence(t, a, b, got, want)
	if len(got) != lcs.Length(a, b) {
		t.Fatalf("reconstructed length %d differs from Length() %d", len(got), lcs.Length(a, b))
	}
}

func TestConcurrentIndependentCalls(t *testing.T) {
	var wg sync.WaitGroup
	for worker := 0; worker < 32; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := []int{1, 2, 1, 3, 4, 2}
			b := []int{2, 1, 4, 3, 2}
			for iteration := 0; iteration < 100; iteration++ {
				got := lcs.Subsequence(a, b)
				validateSubsequence(t, a, b, got, oracleLength(a, b))
			}
		}()
	}
	wg.Wait()
}

func binarySequencesThrough(maxLength int) [][]int {
	result := [][]int{nil}
	for length := 1; length <= maxLength; length++ {
		for mask := 0; mask < 1<<length; mask++ {
			sequence := make([]int, length)
			for i := range sequence {
				sequence[i] = (mask >> i) & 1
			}
			result = append(result, sequence)
		}
	}
	return result
}

func randomSlice(rng *rand.Rand, length, alphabet int) []int {
	result := make([]int, length)
	for i := range result {
		result[i] = rng.IntN(alphabet)
	}
	return result
}

func oracleLength(a, b []int) int {
	width := len(b) + 1
	table := make([]int, (len(a)+1)*width)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			at := i*width + j
			if a[i-1] == b[j-1] {
				table[at] = table[(i-1)*width+j-1] + 1
			} else {
				table[at] = max(table[(i-1)*width+j], table[i*width+j-1])
			}
		}
	}
	return table[len(a)*width+len(b)]
}

func validateSubsequence(t *testing.T, a, b, sequence []int, wantLength int) {
	t.Helper()
	if len(sequence) != wantLength {
		t.Fatalf("Subsequence(%v, %v) returned length %d (%v), want %d", a, b, len(sequence), sequence, wantLength)
	}
	if !isSubsequence(sequence, a) || !isSubsequence(sequence, b) {
		t.Fatalf("Subsequence(%v, %v) returned invalid sequence %v", a, b, sequence)
	}
}

func isSubsequence(sequence, input []int) bool {
	position := 0
	for _, value := range input {
		if position < len(sequence) && sequence[position] == value {
			position++
		}
	}
	return position == len(sequence)
}

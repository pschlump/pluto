package edit_distance_test

import (
	"math/rand/v2"
	"testing"

	"github.com/pschlump/pluto/edit_distance"
)

func TestKnownDistances(t *testing.T) {
	for _, test := range []struct {
		a, b string
		want int
	}{{"", "", 0}, {"abc", "", 3}, {"kitten", "sitting", 3}, {"same", "same", 0}, {"🙂a", "🙂b", 1}, {"é", "e", 1}} {
		if got := edit_distance.Runes(test.a, test.b); got != test.want {
			t.Errorf("Runes(%q,%q)=%d want=%d", test.a, test.b, got, test.want)
		}
	}
	if edit_distance.Bytes([]byte{0, 255}, []byte{255, 0}) != 2 {
		t.Fatal("binary distance")
	}
}

func TestFullMatrixDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 99))
	alphabet := []rune{'a', 'b', 'é', '世', '🙂'}
	for trial := 0; trial < 500; trial++ {
		a, b := make([]rune, rng.IntN(12)), make([]rune, rng.IntN(12))
		for index := range a {
			a[index] = alphabet[rng.IntN(len(alphabet))]
		}
		for index := range b {
			b[index] = alphabet[rng.IntN(len(alphabet))]
		}
		want := fullMatrix(a, b)
		if got := edit_distance.Runes(string(a), string(b)); got != want {
			t.Fatalf("Runes(%q,%q)=%d want=%d", string(a), string(b), got, want)
		}
	}
}

func fullMatrix[T comparable](a, b []T) int {
	matrix := make([][]int, len(a)+1)
	for row := range matrix {
		matrix[row] = make([]int, len(b)+1)
		matrix[row][0] = row
	}
	for column := range matrix[0] {
		matrix[0][column] = column
	}
	for row, left := range a {
		for column, right := range b {
			cost := 0
			if left != right {
				cost = 1
			}
			matrix[row+1][column+1] = min(matrix[row][column]+cost, matrix[row][column+1]+1, matrix[row+1][column]+1)
		}
	}
	return matrix[len(a)][len(b)]
}

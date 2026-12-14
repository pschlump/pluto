package verification

import (
	"math"
	"slices"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/r_tree"
)

func TestPhase49RTreeRegression(t *testing.T) {
	tree := r_tree.New[int]()
	for index := 0; index < 40; index++ {
		x := float64(index % 8)
		y := float64(index / 8)
		if err := tree.Insert(g_lib.RectHV{Xmin: x, Ymin: y, Xmax: x + 1, Ymax: y + 1}, index); err != nil {
			t.Fatal(err)
		}
	}
	query := g_lib.RectHV{Xmin: 1, Ymin: 1, Xmax: 3, Ymax: 3}
	var before []int
	for _, value := range tree.Overlaps(query) {
		before = append(before, value)
	}
	if len(before) == 0 || slices.Collect(tree.All())[0].Value != 0 {
		t.Fatal("overlap or insertion order")
	}
	if err := tree.Insert(g_lib.RectHV{Xmin: math.NaN(), Xmax: 1, Ymax: 1}, -1); err != r_tree.ErrInvalidBounds {
		t.Fatal("invalid geometry accepted")
	}
	bounds := slices.Collect(tree.All())[0].Bounds
	if tree.Delete(bounds, 1) || !tree.Delete(bounds, 0) {
		t.Fatal("exact-entry deletion")
	}
}

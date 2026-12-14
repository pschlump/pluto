package dafny

import (
	"fmt"
	"iter"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/astar"
	"github.com/pschlump/pluto/vector_search"
)

func TestPhase44SearchAndDistance(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase44_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	edges := map[int][]astar.Edge[int]{0: {{Node: 1, Cost: 4}, {Node: 2, Cost: 1}}, 1: {{Node: 3, Cost: 1}}, 2: {{Node: 1, Cost: 2}, {Node: 3, Cost: 5}}}
	neighbors := func(node int) iter.Seq[astar.Edge[int]] {
		return func(yield func(astar.Edge[int]) bool) {
			for _, edge := range edges[node] {
				if !yield(edge) {
					return
				}
			}
		}
	}
	path, found, err := astar.Search(0, 3, neighbors, nil)
	if err != nil || !found || path.Cost != 4 {
		t.Fatalf("path=%+v found=%v err=%v", path, found, err)
	}
	pairs := []struct{ a, b []float64 }{{[]float64{0, 0}, []float64{0, 0}}, {[]float64{1, 0}, []float64{0, 0}}, {[]float64{-1, 0}, []float64{0, 0}}, {[]float64{2, 3}, []float64{-1, -1}}}
	want := []string{"path 4", "direct 4", "reopen 3", "stale true"}
	for i, pair := range pairs {
		distance, err := vector_search.EuclideanDistance(pair.a, pair.b)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, fmt.Sprintf("distance %d %d", i, int(distance*distance)))
	}
	quantizer, err := vector_search.TrainProductQuantizer([][]float64{{0}, {10}}, 1, 2, 1, 42)
	if err != nil {
		t.Fatal(err)
	}
	nearest, err := quantizer.Encode([]float64{9})
	if err != nil {
		t.Fatal(err)
	}
	tie, err := quantizer.Encode([]float64{5})
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := quantizer.Decode([]byte{1})
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, fmt.Sprintf("nearest %d", nearest[0]), fmt.Sprintf("tie %d", tie[0]), fmt.Sprintf("decode %d", int(decoded[0])))
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(lines), len(want))
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: %q != %q", i, lines[i], want[i])
		}
	}
}

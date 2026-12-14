package dafny

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/r_tree"
)

func TestPhase49RTreeDifferential(t *testing.T) {
	output, err := exec.Command("dafny", "run", "--no-verify", "phase49_driver.dfy").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(output)), "Dafny program verifier did not attempt verification")), "\n")
	if len(lines) != 3 {
		t.Fatalf("unexpected Dafny output %q", output)
	}

	tree := r_tree.New[int]()
	for index := 0; index < 17; index++ {
		bounds := g_lib.RectHV{Xmin: float64(index), Ymin: float64(index), Xmax: float64(index + 1), Ymax: float64(index + 1)}
		if err := tree.Insert(bounds, index); err != nil {
			t.Fatal(err)
		}
	}
	touching := g_lib.RectHV{Xmax: 1, Ymax: 1}.Intersects(g_lib.RectHV{Xmin: 1, Ymin: 1, Xmax: 2, Ymax: 2})
	if lines[0] != "touch 1" || !touching {
		t.Fatalf("touching-boundary mismatch: %q %v", lines[0], touching)
	}
	if lines[1] != "split 8,9" {
		t.Fatalf("split mismatch %q", lines[1])
	}
	eight := g_lib.RectHV{Xmin: 8, Ymin: 8, Xmax: 9, Ymax: 9}
	if !tree.Delete(eight, 8) {
		t.Fatal("exact-entry deletion failed")
	}
	query := g_lib.RectHV{Xmin: 2, Ymin: 2, Xmax: 12, Ymax: 12}
	var matches []string
	for _, value := range tree.Overlaps(query) {
		matches = append(matches, strconv.Itoa(value))
	}
	got := "matches " + strings.Join(matches, ",")
	if got != lines[2] {
		t.Fatalf("overlap mismatch\nDafny: %s\nGo:    %s", lines[2], got)
	}
}

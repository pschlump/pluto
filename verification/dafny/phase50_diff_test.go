package dafny

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/pschlump/pluto/hnsw"
)

func TestPhase50HNSWDifferential(t *testing.T) {
	output, err := exec.Command("dafny", "run", "--no-verify", "phase50_driver.dfy").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	text := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(output)), "Dafny program verifier did not attempt verification"))
	lines := strings.Split(text, "\n")
	if len(lines) != 2 || lines[0] != "caps 16,8" {
		t.Fatalf("unexpected Dafny output %q", output)
	}
	index, err := hnsw.New[int](hnsw.Config{Dim: 1, M: 8, EfConstruction: 20, Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	for id, vector := range [][]float64{{0}, {-1}, {1}} {
		if err := index.Add(id, vector); err != nil {
			t.Fatal(err)
		}
	}
	hits, err := index.Search([]float64{0}, 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, hit := range hits {
		ids = append(ids, strconv.Itoa(hit.ID))
	}
	if got := "kept " + strings.Join(ids, ","); got != lines[1] {
		t.Fatalf("Dafny %q, Go %q", lines[1], got)
	}
}

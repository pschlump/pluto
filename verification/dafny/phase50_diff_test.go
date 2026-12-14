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
	if len(lines) != 4 || lines[0] != "caps 16,8" || lines[2] != "live 2" || lines[3] != "memory same" {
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
	if err := index.Delete(2); err != nil {
		t.Fatal(err)
	}
	if got := "live " + strconv.Itoa(index.Len()); got != lines[2] {
		t.Fatalf("Dafny %q, Go %q", lines[2], got)
	}
	limited, err := hnsw.New[int](hnsw.Config{Dim: 1, MaxMemoryBytes: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := limited.Add(1, []float64{1}); err == nil {
		t.Fatal("memory limit accepted addition")
	}
	memory := "changed"
	if limited.MemoryBytes() == 0 {
		memory = "same"
	}
	if got := "memory " + memory; got != lines[3] {
		t.Fatalf("Dafny %q, Go %q", lines[3], got)
	}
}

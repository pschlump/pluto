package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/edit_distance"
)

func TestPhase43MatchingDistanceAndRankArithmetic(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase43_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	texts := []string{"0", "1", "01", "10", "010", "111"}
	patterns := []string{"0", "1", "01", "10", "11"}
	want := make([]string, 0, 74)
	for i, text := range texts {
		for j, pattern := range patterns {
			want = append(want, fmt.Sprintf("match %d %d %d", i, j, strings.Index(text, pattern)))
		}
	}
	for i, a := range texts {
		for j, b := range texts {
			want = append(want, fmt.Sprintf("edit %d %d %d", i, j, edit_distance.ByteStrings(a, b)))
		}
	}
	for rank := 0; rank < 8; rank++ {
		value := fmt.Sprintf("(2.0 / %d.0)", rank+61)
		if rank == 3 {
			value = "0.031250"
		}
		want = append(want, fmt.Sprintf("rrf %d %s", rank, value))
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(lines), len(want))
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: %q != %q", i, lines[i], want[i])
		}
	}
}

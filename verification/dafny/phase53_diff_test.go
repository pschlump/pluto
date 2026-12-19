package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/counting_sort"
	"github.com/pschlump/pluto/lcs_subsequence"
	"github.com/pschlump/pluto/selection"
)

func TestPhase53SequenceAlgorithms(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase53_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}

	values := []int{3, 1, 2, 1}
	quickInput := append([]int(nil), values...)
	bfprtInput := append([]int(nil), values...)
	introInput := append([]int(nil), values...)
	quick, err := selection.Select(quickInput, 1)
	if err != nil {
		t.Fatal(err)
	}
	bfprt, err := selection.SelectBFPRT(bfprtInput, 1)
	if err != nil {
		t.Fatal(err)
	}
	intro, err := selection.SelectIntro(introInput, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{fmt.Sprintf("select %d %d %d", quick, bfprt, intro)}

	type record struct {
		key   int
		label string
	}
	records := []record{{-1, "a"}, {2, "b"}, {-1, "c"}, {0, "d"}}
	sorted, err := counting_sort.Sort(records, -1, 2, func(r record) int { return r.key })
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range sorted {
		serial := map[string]int{"a": 0, "b": 1, "c": 2, "d": 3}[record.label]
		want = append(want, fmt.Sprintf("record %d %d", record.key, serial))
	}
	a := []int{1, 2, 3}
	b := []int{2, 3, 1}
	witness := lcs_subsequence.Subsequence(a, b)
	want = append(want, fmt.Sprintf("lcs %d %d", lcs_subsequence.Length(a, b), len(witness)))
	for _, value := range witness {
		want = append(want, fmt.Sprintf("witness %d", value))
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d\n%s", len(lines), len(want), out)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: %q != %q", i, lines[i], want[i])
		}
	}
}

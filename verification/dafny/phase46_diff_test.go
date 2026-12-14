package dafny

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/pschlump/pluto/bk_tree"
	"github.com/pschlump/pluto/minhash"
)

func TestPhase46MetricAndMinHash(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase46_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	metric := func(a, b int) int {
		if a < b {
			return b - a
		}
		return a - b
	}
	tree := bk_tree.New[int](metric)
	tree.Add(6)
	tree.Add(4)
	builder, err := minhash.New(3, 42)
	if err != nil {
		t.Fatal(err)
	}
	builder.AddString("same")
	signature := builder.Freeze()
	emptyBuilder, _ := minhash.New(3, 42)
	empty := emptyBuilder.Freeze()
	emptySimilarity, err := empty.Jaccard(empty)
	if err != nil {
		t.Fatal(err)
	}
	mixedSimilarity, err := empty.Jaccard(signature)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		fmt.Sprintf("prune %t %t", len(slices.Collect(tree.Search(4, 0))) == 1, len(slices.Collect(tree.Search(0, 1))) == 1),
		"signature 3",
		fmt.Sprintf("empty %d %d", int(emptySimilarity), int(mixedSimilarity)),
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d: %q", len(lines), len(want), lines)
	}
	for index := range want {
		if lines[index] != want[index] {
			t.Fatalf("line %d: %q != %q", index, lines[index], want[index])
		}
	}
}

package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/roaring"
)

func TestPhase45RankSelectAndAlgebra(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase45_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	bitmap := roaring.New(1, 3, 65537)
	want := []string{"split 1 1 65537"}
	for _, value := range []uint32{0, 1, 3, 65537} {
		want = append(want, fmt.Sprintf("rank %d %d", value, bitmap.Rank(value)))
	}
	for index := uint64(0); index < 3; index++ {
		value, found := bitmap.Select(index)
		if !found {
			t.Fatalf("select %d failed", index)
		}
		want = append(want, fmt.Sprintf("select %d %d", index, value))
	}
	other := roaring.New(3, 5)
	want = append(want,
		fmt.Sprintf("intersection %d", bitmap.Intersection(other).Cardinality()),
		fmt.Sprintf("union %d", bitmap.Union(other).Cardinality()),
		fmt.Sprintf("difference %d", bitmap.Difference(other).Cardinality()),
		fmt.Sprintf("xor %d", bitmap.Xor(other).Cardinality()),
		"bit true false")
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(lines), len(want))
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("line %d: %q != %q", i, lines[i], want[i])
		}
	}
}

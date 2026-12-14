package dafny

import (
	"bytes"
	"fmt"
	"math"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/count_min"
	"github.com/pschlump/pluto/ddsketch"
	"github.com/pschlump/pluto/hashing"
)

func TestPhase48CountMinDDSketchDifferential(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase48_driver.dfy")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, output)
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	left, _ := count_min.New[string](.1, .1, hashing.StringFunnel)
	right, _ := count_min.New[string](.1, .1, hashing.StringFunnel)
	for value, count := range map[string]uint64{"a": 2, "b": 3} {
		if err := left.Add(value, count); err != nil {
			t.Fatal(err)
		}
	}
	for value, count := range map[string]uint64{"a": 1, "b": 4} {
		if err := right.Add(value, count); err != nil {
			t.Fatal(err)
		}
	}
	if err := left.Merge(right); err != nil {
		t.Fatal(err)
	}
	sketch, _ := ddsketch.New(.01)
	for _, value := range []float64{-2, -1, 0, 1, 2} {
		if err := sketch.Add(value); err != nil {
			t.Fatal(err)
		}
	}
	var actual bytes.Buffer
	fmt.Fprintf(&actual, "total %d\n", left.Count())
	fmt.Fprintf(&actual, "rank %d\n", int(math.Floor(.5*float64(sketch.Count()-1))))
	want := strings.Join(lines, "\n") + "\n"
	if actual.String() != want {
		t.Fatalf("differential mismatch\nwant:\n%s\ngot:\n%s", want, actual.String())
	}
}

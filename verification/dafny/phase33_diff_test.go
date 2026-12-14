package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func TestPhase33FrameBlockAndOffsetArithmetic(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase33_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	want := make([]string, 0, 1292)
	for descriptor := 0; descriptor < 256; descriptor++ {
		base := 1 << uint(10+descriptor/8)
		want = append(want, fmt.Sprintf("window %d %d", descriptor, base+base/8*(descriptor%8)))
	}
	for last := 0; last < 2; last++ {
		for kind := 0; kind < 4; kind++ {
			for _, size := range []int{0, 1, 17, 65536, 131072} {
				want = append(want, fmt.Sprintf("block %d %d %d %d", last+2*kind+8*size, last, kind, size))
			}
		}
	}
	for value := 4; value < 1000; value++ {
		want = append(want, fmt.Sprintf("offset %d %d", value, value-3))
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

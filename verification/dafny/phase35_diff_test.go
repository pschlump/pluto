package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/lfu"
)

func TestPhase35PolicyDifferential(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase35_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	i := 0
	for counter := 0; counter <= 255; counter++ {
		for _, periods := range []int{0, 1, counter, counter + 1, 256} {
			want := counter
			if periods > 0 {
				want = counter - periods
				if want < 0 {
					want = 0
				}
			}
			line := fmt.Sprintf("decay %d %d %d", counter, periods, want)
			if i >= len(lines) || lines[i] != line {
				t.Fatalf("decay %d/%d: got %q want %q", counter, periods, lines[i], line)
			}
			i++
		}
	}
	for capacity := 1; capacity <= 512; capacity++ {
		window := capacity / 100
		if capacity%100 != 0 {
			window++
		}
		line := fmt.Sprintf("segments %d %d %d", capacity, window, (capacity-window)*80/100)
		if i >= len(lines) || lines[i] != line {
			t.Fatalf("segments %d: got %q want %q", capacity, lines[i], line)
		}
		i++
	}
	if i != len(lines) {
		t.Fatalf("got %d lines, consumed %d", len(lines), i)
	}
	counter := lfu.NewMorrisCounter()
	if got := counter.Decay(5); got != 0 {
		t.Fatalf("Go decay boundary = %d", got)
	}
}

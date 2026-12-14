package dafny

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/ppmd8"
)

func TestPhase34PropertiesDifferential(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase34_driver.dfy")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, out)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	i := 0
	for order := 2; order <= 16; order++ {
		for memory := 1; memory <= 256; memory++ {
			for restore := 0; restore <= 1; restore++ {
				packed := ppmd8.Props{Order: order, MemMB: memory, Restor: restore}.Bytes()
				v := int(packed[0]) | int(packed[1])<<8
				want := fmt.Sprintf("props %d %d %d %d", order, memory, restore, v)
				if i >= len(lines) || lines[i] != want {
					t.Fatalf("property %d: got %q want %q", i, lines[i], want)
				}
				parsed, ok := ppmd8.ParseProps(packed[:])
				if !ok || parsed.Order != order || parsed.MemMB != memory || parsed.Restor != restore {
					t.Fatalf("Go property round trip: %+v, %v", parsed, ok)
				}
				i++
			}
		}
	}
	if i != len(lines) {
		t.Fatalf("got %d lines, consumed %d", len(lines), i)
	}
}

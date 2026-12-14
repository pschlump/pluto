package dafny

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/pschlump/pluto/cuckoo_filter"
	"github.com/pschlump/pluto/hashing"
)

func TestPhase47CuckooFilterDifferential(t *testing.T) {
	cmd := exec.Command("dafny", "run", "--no-verify", "phase47_driver.dfy")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny: %v\n%s", err, output)
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "Dafny program verifier") {
		lines = lines[1:]
	}
	output = []byte(strings.Join(lines, "\n") + "\n")
	filter, err := cuckoo_filter.New[string](100, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 8; index++ {
		if !filter.Insert("duplicate") {
			t.Fatalf("duplicate insertion %d failed", index)
		}
	}
	var actual bytes.Buffer
	fmt.Fprintf(&actual, "duplicate %t %t\n", filter.Count() == 8, filter.Insert("duplicate"))
	if actual.String() != string(output) {
		t.Fatalf("differential mismatch\nwant:\n%s\ngot:\n%s", output, actual.String())
	}
}

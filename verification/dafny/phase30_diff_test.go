package dafny

import (
	"fmt"
	"hash/adler32"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

var phase30Driver struct {
	sync.Once
	path string
	err  error
}

func buildPhase30Driver(t *testing.T) string {
	t.Helper()
	phase30Driver.Do(func() {
		tmp, err := os.MkdirTemp("", "pluto-phase30-")
		if err != nil {
			phase30Driver.err = err
			return
		}
		phase30Driver.path = filepath.Join(tmp, "Phase30.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", phase30Driver.path, "phase30_driver.dfy")
		output, err := cmd.CombinedOutput()
		if err != nil {
			phase30Driver.err = fmt.Errorf("build Dafny driver: %w\n%s", err, output)
		}
	})
	if phase30Driver.err != nil {
		t.Fatal(phase30Driver.err)
	}
	return phase30Driver.path
}

func runPhase30(t *testing.T, args ...string) string {
	t.Helper()
	args = append([]string{buildPhase30Driver(t)}, args...)
	dotnetBin, err := exec.LookPath("dotnet")
	if err != nil {
		dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
	}
	cmd := exec.Command(dotnetBin, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny driver %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func TestPhase30FramingDifferential(t *testing.T) {
	if got := runPhase30(t, "fixed"); got != "32768 32768 156" {
		t.Fatalf("fixed trees and zlib header: %s", got)
	}
	rng := rand.New(rand.NewSource(3005))
	for trial := 0; trial < 100; trial++ {
		v, width := rng.Intn(65536), 1+rng.Intn(16)
		got, err := strconv.Atoi(runPhase30(t, "reverse", strconv.Itoa(v), strconv.Itoa(width)))
		if err != nil {
			t.Fatal(err)
		}
		want := 0
		for i := 0; i < width; i++ {
			want = want<<1 | (v>>i)&1
		}
		if got != want {
			t.Fatalf("reverse %d/%d: got %d want %d", v, width, got, want)
		}
		data := make([]byte, rng.Intn(50))
		parts := make([]string, len(data))
		for i := range data {
			data[i] = byte(rng.Intn(256))
			parts[i] = strconv.Itoa(int(data[i]))
		}
		fields := strings.Fields(runPhase30(t, "adler", strings.Join(parts, ",")))
		if len(fields) != 2 {
			t.Fatalf("adler fields: %v", fields)
		}
		wantAdler := adler32.Checksum(data)
		if fields[0] != strconv.Itoa(int(wantAdler&0xffff)) || fields[1] != strconv.Itoa(int(wantAdler>>16)) {
			t.Fatalf("adler %x: got %v want %08x", data, fields, wantAdler)
		}
	}
	for _, n := range []int{0, 1, 2, 3, 255, 258, 1000} {
		if got := runPhase30(t, "copy", "1", strconv.Itoa(n)); got != fmt.Sprintf("%d 65", n+1) {
			t.Fatalf("overlap copy %d: %s", n, got)
		}
	}
}

package dafny

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/run_length"
)

var phase29Driver struct {
	sync.Once
	path string
	err  error
}

func buildPhase29Driver(t *testing.T) string {
	t.Helper()
	phase29Driver.Do(func() {
		tmp, err := os.MkdirTemp("", "pluto-phase29-")
		if err != nil {
			phase29Driver.err = err
			return
		}
		phase29Driver.path = filepath.Join(tmp, "Phase29.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", phase29Driver.path, "phase29_driver.dfy")
		output, err := cmd.CombinedOutput()
		if err != nil {
			phase29Driver.err = fmt.Errorf("build Dafny driver: %w\n%s", err, output)
		}
	})
	if phase29Driver.err != nil {
		t.Fatal(phase29Driver.err)
	}
	return phase29Driver.path
}

func runPhase29(t *testing.T, args ...string) string {
	t.Helper()
	args = append([]string{buildPhase29Driver(t)}, args...)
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

func TestPhase29RunLengthDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2905))
	for trial := 0; trial < 200; trial++ {
		counts := make([]byte, 1+rng.Intn(40))
		total := 0
		for i := range counts {
			counts[i] = byte(rng.Intn(256))
			total += int(counts[i])
		}
		counts[len(counts)-1] = byte((int(counts[len(counts)-1]) + (8-total%8)%8) % 256)
		parts := make([]string, len(counts))
		total = 0
		for i, count := range counts {
			parts[i] = strconv.Itoa(int(count))
			total += int(count)
		}
		if total%8 != 0 {
			continue
		}
		bitString := runPhase29(t, "rle", strings.Join(parts, ","))
		decoded := make([]byte, total/8)
		for i, bit := range []byte(bitString) {
			if bit == '1' {
				decoded[i/8] |= 1 << (7 - i%8)
			}
		}
		if got := run_length.Expand(counts); !bytes.Equal(got, decoded) {
			t.Fatalf("trial %d counts %v: got %x want %x", trial, counts, got, decoded)
		}
	}
}

func TestPhase29WideningDifferential(t *testing.T) {
	for width := 9; width < 16; width++ {
		for _, encoder := range []int{257, 258, 510, 511, 512, 513, 1022, 1023, 1024, 32766, 32767} {
			parts := strings.Fields(runPhase29(t, "width", strconv.Itoa(encoder), strconv.Itoa(width)))
			if len(parts) != 2 {
				continue
			}
			wantEncoder, wantDecoder := width, width
			if encoder+1 == 1<<width {
				wantEncoder++
			}
			if encoder == 1<<width-1 {
				wantDecoder++
			}
			if parts[0] != strconv.Itoa(wantEncoder) || parts[1] != strconv.Itoa(wantDecoder) {
				t.Fatalf("encoder %d width %d: got %v want %d,%d", encoder, width, parts, wantEncoder, wantDecoder)
			}
		}
	}
}

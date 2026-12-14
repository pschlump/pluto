package dafny_test

import (
	"fmt"
	"math/rand"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/internal/lzmacore"
)

var phase32Build sync.Once
var phase32Command string
var phase32BuildErr error

func phase32Driver(t *testing.T, args ...string) string {
	t.Helper()
	phase32Build.Do(func() {
		out := filepath.Join(t.TempDir(), "phase32-driver.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", out, "phase32_driver.dfy")
		if data, err := cmd.CombinedOutput(); err != nil {
			phase32BuildErr = fmt.Errorf("build Phase 32 driver: %w: %s", err, data)
			return
		}
		phase32Command = out
	})
	if phase32BuildErr != nil {
		t.Fatal(phase32BuildErr)
	}
	dotnetBin, err := exec.LookPath("dotnet")
	if err != nil {
		dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
	}
	args = append([]string{phase32Command}, args...)
	cmd := exec.Command(dotnetBin, args...)
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Phase 32 driver: %v: %s", err, data)
	}
	return strings.TrimSpace(string(data))
}

func phase32Numbers(s string) []uint64 {
	fields := strings.Split(s, ",")
	out := make([]uint64, len(fields))
	for i, field := range fields {
		out[i], _ = strconv.ParseUint(field, 10, 64)
	}
	return out
}

func TestPhase32Differential(t *testing.T) {
	rng := rand.New(rand.NewSource(3201))
	for trial := 0; trial < 200; trial++ {
		distance := uint32(rng.Intn(1000000))
		if trial < 16 {
			distance = uint32(trial)
		}
		got := phase32Numbers(phase32Driver(t, "dist", strconv.FormatUint(uint64(distance), 10)))
		slot, base, footer := lzmacore.DistSlot(distance)
		if got[0] != uint64(slot) || got[1] != uint64(base) || got[2] != uint64(footer) {
			t.Fatalf("distance %d: model %v production %d,%d,%d", distance, got, slot, base, footer)
		}

		props := rng.Intn(225)
		got = phase32Numbers(phase32Driver(t, "props", strconv.Itoa(props)))
		if got[0] != uint64(props/45) || got[1] != uint64(props/9%5) || got[2] != uint64(props%9) {
			t.Fatalf("properties %d: got %v", props, got)
		}
		state := lzmacore.NewLzmaState(byte(props))
		if state.Pb != props/45 || state.Lp != props/9%5 || state.Lc != props%9 {
			t.Fatalf("production properties %d: got %d,%d,%d", props, state.Pb, state.Lp, state.Lc)
		}

		control := 128 + rng.Intn(128)
		middle, low := rng.Intn(256), rng.Intn(256)
		got = phase32Numbers(phase32Driver(t, "lzma2", strconv.Itoa(control), strconv.Itoa(middle), strconv.Itoa(low)))
		wantSize := (control&31)*65536 + middle*256 + low + 1
		if got[0] != uint64(control>>5&3) || got[1] != uint64(wantSize) {
			t.Fatalf("LZMA2 control %d: got %v want %d,%d", control, got, control>>5&3, wantSize)
		}
	}
	for trial := 0; trial < 200; trial++ {
		n := 1 + rng.Intn(8)
		data := make([]byte, n)
		fields := make([]string, n)
		for i := range data {
			data[i] = byte(rng.Intn(256))
			fields[i] = strconv.Itoa(int(data[i]))
		}
		got := phase32Numbers(phase32Driver(t, "vli", strings.Join(fields, ",")))
		value, place, used := 0, 1, 0
		for used < n {
			b := int(data[used])
			if b < 128 {
				value += b * place
				used++
				break
			}
			value += (b - 128) * place
			place *= 128
			used++
		}
		if got[0] != uint64(value) || got[1] != uint64(used) {
			t.Fatalf("VLI %v: got %v want %d,%d", data, got, value, used)
		}
	}
}

package dafny

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

var phase28Driver struct {
	sync.Once
	path string
	err  error
}

func buildPhase28Driver(t *testing.T) string {
	t.Helper()
	phase28Driver.Do(func() {
		tmp, err := os.MkdirTemp("", "pluto-phase28-")
		if err != nil {
			phase28Driver.err = err
			return
		}
		phase28Driver.path = filepath.Join(tmp, "Phase28.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", phase28Driver.path, "phase28_driver.dfy")
		cmd.Dir = "."
		output, err := cmd.CombinedOutput()
		if err != nil {
			phase28Driver.err = fmt.Errorf("build Dafny driver: %w\n%s", err, output)
		}
	})
	if phase28Driver.err != nil {
		t.Fatal(phase28Driver.err)
	}
	return phase28Driver.path
}

func runPhase28(t *testing.T, args ...string) string {
	t.Helper()
	args = append([]string{buildPhase28Driver(t)}, args...)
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

func phase28Positions(t *testing.T, kind string, h1, h2, m uint64, k int) []uint64 {
	t.Helper()
	parts := strings.Split(runPhase28(t, kind, strconv.FormatUint(h1, 10), strconv.FormatUint(h2, 10), strconv.FormatUint(m, 10), strconv.Itoa(k)), ",")
	positions := make([]uint64, len(parts))
	for i := range parts {
		value, err := strconv.ParseUint(parts[i], 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		positions[i] = value
	}
	return positions
}

func TestPhase28ProbeDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2801))
	for trial := 0; trial < 100; trial++ {
		h1, h2 := rng.Uint64(), rng.Uint64()
		m := 1 + rng.Uint64()%100003
		k := 1 + rng.Intn(64)
		step := h2 % m
		if step == 0 {
			step = 1
		}
		km := phase28Positions(t, "km", h1, h2, m, k)
		guava := phase28Positions(t, "guava", h1, h2, m, k)
		combined := h1
		for i := range k {
			wantKM := (h1 + uint64(i)*step) % m
			wantGuava := (combined & math.MaxInt64) % m
			if km[i] != wantKM || guava[i] != wantGuava {
				t.Fatalf("trial %d probe %d: km=%d/%d guava=%d/%d", trial, i, km[i], wantKM, guava[i], wantGuava)
			}
			combined += h2
		}
	}
}

func TestPhase28RankDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2802))
	for trial := 0; trial < 200; trial++ {
		hash := rng.Uint64()
		if trial < 52 {
			hash = uint64(trial) | (uint64(1) << (14 + trial%51))
		}
		parts := strings.Split(runPhase28(t, "rank", strconv.FormatUint(hash, 10)), ",")
		index, err1 := strconv.ParseUint(parts[0], 10, 64)
		rank, err2 := strconv.ParseUint(parts[1], 10, 64)
		if err1 != nil || err2 != nil {
			t.Fatalf("parse rank: %v %v", err1, err2)
		}
		remainder := (hash >> 14) | uint64(1)<<50
		wantRank := uint64(1)
		for remainder&1 == 0 {
			wantRank++
			remainder >>= 1
		}
		if index != hash&16383 || rank != wantRank {
			t.Fatalf("hash %x: got index/rank %d/%d want %d/%d", hash, index, rank, hash&16383, wantRank)
		}
	}
}

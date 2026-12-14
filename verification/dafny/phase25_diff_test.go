package dafny_test

import (
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/stats"
)

var (
	p25Once   sync.Once
	p25Bin    string
	p25Prefix []string
	p25Err    error
)

func buildPhase25Driver(t *testing.T) (string, []string) {
	t.Helper()
	p25Once.Do(func() {
		tmp, err := os.MkdirTemp("", "pluto-dafny-p25-*")
		if err != nil {
			p25Err = err
			return
		}
		out := filepath.Join(tmp, "phase25_driver")
		cmd := exec.Command("dafny", "build", "--no-verify", "--target:cs", "-o", out, "phase25_driver.dfy")
		if output, err := cmd.CombinedOutput(); err != nil {
			p25Err = fmt.Errorf("build Phase 25 driver: %w\n%s", err, output)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p25Bin, p25Prefix = dotnetBin, []string{out + ".dll"}
	})
	if p25Err != nil {
		t.Fatal(p25Err)
	}
	return p25Bin, p25Prefix
}

func runPhase25(t *testing.T, sorted []int, scale int) []*big.Rat {
	t.Helper()
	bin, prefix := buildPhase25Driver(t)
	args := append(append([]string{}, prefix...), "quantile", strconv.Itoa(len(sorted)), strconv.Itoa(scale))
	for _, value := range sorted {
		args = append(args, strconv.Itoa(value))
	}
	raw, err := exec.Command(bin, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("Phase 25 driver: %v\n%s", err, raw)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != scale+1 {
		t.Fatalf("got %d quantiles, want %d: %q", len(lines), scale+1, raw)
	}
	result := make([]*big.Rat, len(lines))
	for i, line := range lines {
		parts := strings.Split(line, "/")
		if len(parts) != 2 {
			t.Fatalf("invalid rational %q", line)
		}
		num, numErr := strconv.ParseInt(parts[0], 10, 64)
		den, denErr := strconv.ParseInt(parts[1], 10, 64)
		if numErr != nil || denErr != nil || den <= 0 {
			t.Fatalf("invalid rational %q", line)
		}
		result[i] = new(big.Rat).SetFrac64(num, den)
	}
	return result
}

func TestPhase25Type7Differential(t *testing.T) {
	rng := rand.New(rand.NewSource(2501))
	tolerance := new(big.Rat).SetFrac64(1, 1_000_000_000)
	for trial := 0; trial < 80; trial++ {
		n := 1 + rng.Intn(9)
		values := make([]float64, n)
		original := make([]float64, n)
		sorted := make([]int, n)
		for i := range values {
			value := rng.Intn(31) - 15
			values[i], original[i], sorted[i] = float64(value), float64(value), value
		}
		slices.Sort(sorted)
		for scale := 1; scale <= 4; scale++ {
			want := runPhase25(t, sorted, scale)
			indexes := make([]int, scale+1)
			for i := range indexes {
				indexes[i] = i
			}
			got, err := stats.Quantiles(values, scale, indexes...)
			if err != nil {
				t.Fatalf("trial %d scale %d: %v", trial, scale, err)
			}
			for index, value := range got {
				actual := new(big.Rat).SetFloat64(value)
				difference := new(big.Rat).Sub(actual, want[index])
				difference.Abs(difference)
				if difference.Cmp(tolerance) > 0 {
					t.Fatalf("trial %d scale %d index %d: got %v (%v), want %v; values=%v", trial, scale, index, value, actual, want[index], values)
				}
			}
			if !slices.Equal(values, original) {
				t.Fatalf("Quantiles modified input: got %v want %v", values, original)
			}
		}
		if n > 1 {
			indexes := make([]int, n)
			for i := range indexes {
				indexes[i] = i
			}
			got, err := stats.Quantiles(values, n-1, indexes...)
			if err != nil {
				t.Fatal(err)
			}
			for rank, value := range got {
				if value != float64(sorted[rank]) {
					t.Fatalf("exact rank %d: got %v want %d", rank, value, sorted[rank])
				}
			}
		}
	}
}

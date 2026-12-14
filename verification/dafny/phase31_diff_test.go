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
)

var phase31Build sync.Once
var phase31Command string
var phase31BuildErr error

func phase31Driver(t *testing.T, args ...string) string {
	t.Helper()
	phase31Build.Do(func() {
		out := filepath.Join(t.TempDir(), "phase31-driver.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", out, "phase31_driver.dfy")
		if data, err := cmd.CombinedOutput(); err != nil {
			phase31BuildErr = fmt.Errorf("build Phase 31 driver: %w: %s", err, data)
			return
		}
		phase31Command = out
	})
	if phase31BuildErr != nil {
		t.Fatal(phase31BuildErr)
	}
	dotnetBin, err := exec.LookPath("dotnet")
	if err != nil {
		dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
	}
	args = append([]string{phase31Command}, args...)
	cmd := exec.Command(dotnetBin, args...)
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Phase 31 driver: %v: %s", err, data)
	}
	return strings.TrimSpace(string(data))
}

func phase31Numbers(s string) []int {
	if s == "" {
		return nil
	}
	fields := strings.Split(s, ",")
	out := make([]int, len(fields))
	for i, field := range fields {
		out[i], _ = strconv.Atoi(field)
	}
	return out
}

func TestPhase31Differential(t *testing.T) {
	rng := rand.New(rand.NewSource(3101))
	for n := 0; n < 2000; n++ {
		got := phase31Driver(t, "zeros", strconv.Itoa(n))
		parts := strings.Split(got, ";")
		value, _ := strconv.Atoi(strings.TrimPrefix(parts[0], "R="))
		if value != n {
			t.Fatalf("zero run %d decoded as %d", n, value)
		}
		digits := phase31Numbers(parts[1])
		decoded, power := 0, 1
		for _, digit := range digits {
			decoded += (digit + 1) * power
			power *= 2
		}
		if decoded != n {
			t.Fatalf("independent zero run %d decoded as %d", n, decoded)
		}
	}
	for trial := 0; trial < 100; trial++ {
		n := 1 + rng.Intn(64)
		data := make([]byte, n)
		fields := make([]string, n)
		for i := range data {
			data[i] = byte(rng.Intn(8))
			fields[i] = strconv.Itoa(int(data[i]))
		}
		i := rng.Intn(n)
		got, _ := strconv.Atoi(phase31Driver(t, "next", strings.Join(fields, ","), strconv.Itoa(i)))
		less, equal := 0, 0
		for j, b := range data {
			if b < data[i] || (b == data[i] && j < i) {
				if b < data[i] {
					less++
				} else {
					equal++
				}
			}
		}
		if got != less+equal {
			t.Fatalf("BWT next trial %d: got %d want %d", trial, got, less+equal)
		}
		offset := 1 + rng.Intn(n)
		length := rng.Intn(100)
		out := phase31Driver(t, "copy", strings.Join(fields, ","), strconv.Itoa(offset), strconv.Itoa(length))
		values := phase31Numbers(out)
		want := append([]int(nil), phase31Numbers(strings.Join(fields, ","))...)
		for len(want) < n+length {
			want = append(want, want[len(want)-offset])
		}
		if fmt.Sprint(values) != fmt.Sprint(want) {
			t.Fatalf("overlap trial %d: got %v want %v", trial, values, want)
		}
	}
}

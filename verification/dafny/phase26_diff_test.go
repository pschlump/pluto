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

	"github.com/pschlump/pluto/fft"
	"github.com/pschlump/pluto/g_lib"
	"github.com/pschlump/pluto/geo"
	"github.com/pschlump/pluto/geometry"
)

var phase26Driver struct {
	sync.Once
	path string
	err  error
}

func buildPhase26Driver(t *testing.T) string {
	t.Helper()
	phase26Driver.Do(func() {
		tmp, err := os.MkdirTemp("", "pluto-phase26-")
		if err != nil {
			phase26Driver.err = err
			return
		}
		phase26Driver.path = filepath.Join(tmp, "Phase26.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", phase26Driver.path, "phase26_driver.dfy")
		cmd.Dir = "."
		output, err := cmd.CombinedOutput()
		if err != nil {
			phase26Driver.err = fmt.Errorf("build Dafny driver: %w\n%s", err, output)
		}
	})
	if phase26Driver.err != nil {
		t.Fatal(phase26Driver.err)
	}
	return phase26Driver.path
}

func runPhase26(t *testing.T, args ...string) string {
	t.Helper()
	args = append([]string{buildPhase26Driver(t)}, args...)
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

func TestPhase26ConvolutionDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2601))
	for trial := 0; trial < 50; trial++ {
		n, m := 1+rng.Intn(8), 1+rng.Intn(8)
		a, b := make([]complex128, n), make([]complex128, m)
		args := []string{"conv", strconv.Itoa(n), strconv.Itoa(m)}
		for i := range a {
			v := rng.Intn(17) - 8
			a[i] = complex(float64(v), 0)
			args = append(args, strconv.Itoa(v))
		}
		for i := range b {
			v := rng.Intn(17) - 8
			b[i] = complex(float64(v), 0)
			args = append(args, strconv.Itoa(v))
		}
		got := fft.Convolve(a, b)
		want := strings.Split(runPhase26(t, args...), ",")
		if len(got) != len(want) {
			t.Fatalf("length %d want %d", len(got), len(want))
		}
		for i := range got {
			value, err := strconv.Atoi(want[i])
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(real(got[i])-float64(value)) > 1e-8 || math.Abs(imag(got[i])) > 1e-8 {
				t.Fatalf("trial %d index %d: got %v want %d", trial, i, got[i], value)
			}
		}
	}
}

func TestPhase26PairDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2602))
	for trial := 0; trial < 50; trial++ {
		n := 2 + rng.Intn(9)
		points := make([]g_lib.Point2D, n)
		args := []string{"pairs", strconv.Itoa(n)}
		for i := range points {
			x, y := rng.Intn(21)-10, rng.Intn(21)-10
			points[i] = g_lib.Point2D{X: float64(x), Y: float64(y)}
			args = append(args, strconv.Itoa(x), strconv.Itoa(y))
		}
		fields := strings.Split(runPhase26(t, args...), ",")
		min2, _ := strconv.Atoi(fields[0])
		max2, _ := strconv.Atoi(fields[1])
		closest := geometry.NewClosestPair(points).Distance()
		farthest := geometry.NewFarthestPair(points).Distance()
		if math.Abs(closest*closest-float64(min2)) > 1e-8 || math.Abs(farthest*farthest-float64(max2)) > 1e-8 {
			t.Fatalf("trial %d: got squared distances %v,%v want %d,%d", trial, closest*closest, farthest*farthest, min2, max2)
		}
	}
}

func TestPhase26InterleaveDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2603))
	for trial := 0; trial < 50; trial++ {
		bits := 1 + rng.Intn(12)
		limit := 1 << bits
		x, y := rng.Intn(limit), rng.Intn(limit)
		fields := strings.Split(runPhase26(t, "interleave", strconv.Itoa(x), strconv.Itoa(y), strconv.Itoa(bits)), ",")
		interleaved, _ := strconv.ParseUint(fields[0], 10, 64)
		gathered, _ := strconv.ParseUint(fields[1], 10, 64)
		if gathered != uint64(x) {
			t.Fatalf("gather got %d want %d", gathered, x)
		}
		var want uint64
		for i := 0; i < bits; i++ {
			want |= uint64((x>>i)&1) << (2 * i)
			want |= uint64((y>>i)&1) << (2*i + 1)
		}
		if interleaved != want {
			t.Fatalf("interleave got %d want %d", interleaved, want)
		}
	}
	for trial := 0; trial < 30; trial++ {
		lat := geo.LatMin + (geo.LatMax-geo.LatMin)*rng.Float64()
		lon := -180 + 360*rng.Float64()
		got, err := geo.Encode(lat, lon)
		if err != nil {
			t.Fatal(err)
		}
		x := uint64((lat - geo.LatMin) / (geo.LatMax - geo.LatMin) * math.Exp2(geo.StepBits))
		y := uint64((lon + 180) / 360 * math.Exp2(geo.StepBits))
		var want uint64
		for i := 0; i < geo.StepBits; i++ {
			want |= ((x >> i) & 1) << (2 * i)
			want |= ((y >> i) & 1) << (2*i + 1)
		}
		if got != want {
			t.Fatalf("encode got %d want %d", got, want)
		}
	}
}

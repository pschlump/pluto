/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/pschlump/pluto/digraph"
)

var (
	p21Once   sync.Once
	p21Bin    string
	p21Prefix []string
	p21Err    error
)

func buildPhase21Driver(t *testing.T) (string, []string) {
	t.Helper()
	p21Once.Do(func() {
		if built := os.Getenv("PLUTO_PHASE21_DRIVER"); built != "" {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p21Bin, p21Prefix = dotnetBin, []string{built}
			return
		}
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p21Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p21-*")
		if err != nil {
			p21Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase21_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase21_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p21Err = fmt.Errorf("dafny build phase21_driver.dfy: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p21Bin, p21Prefix = dotnetBin, []string{outBase + ".dll"}
	})
	if p21Err != nil {
		t.Fatal(p21Err)
	}
	return p21Bin, p21Prefix
}

func TestPhase21GraphSemanticDiff(t *testing.T) {
	bin, prefix := buildPhase21Driver(t)
	rng := rand.New(rand.NewSource(2101))
	for trial := 0; trial < 80; trial++ {
		n := 1 + rng.Intn(6)
		g := digraph.NewDigraph(n)
		args := []string{strconv.Itoa(n)}
		for v := 0; v < n; v++ {
			for w := 0; w < n; w++ {
				if rng.Intn(4) == 0 {
					g.AddEdge(v, w)
					args = append(args, fmt.Sprintf("%d,%d", v, w))
				}
			}
		}
		closure := digraph.NewTransitiveClosure(g)
		var want []string
		for s := 0; s < n; s++ {
			paths := digraph.NewBFSDirectedPaths(g, s)
			var bits strings.Builder
			var distances []string
			for v := 0; v < n; v++ {
				if closure.Reachable(s, v) {
					bits.WriteByte('1')
				} else {
					bits.WriteByte('0')
				}
				d, ok := paths.DistTo(v)
				if !ok {
					d = -1
				}
				distances = append(distances, strconv.Itoa(d))
			}
			want = append(want, bits.String()+" "+strings.Join(distances, ","))
		}
		full := append(append([]string{}, prefix...), args...)
		raw, err := exec.Command(bin, full...).CombinedOutput()
		if err != nil {
			t.Fatalf("trial %d driver: %v\n%s", trial, err, raw)
		}
		got := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(got) != len(want) {
			t.Fatalf("trial %d: got %d lines, want %d\n%s", trial, len(got), len(want), raw)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("trial %d source %d: got %q want %q", trial, i, got[i], want[i])
			}
		}
	}
}

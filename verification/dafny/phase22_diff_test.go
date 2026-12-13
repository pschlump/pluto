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

	"github.com/pschlump/pluto/generic_graph"
)

var (
	p22Once   sync.Once
	p22Bin    string
	p22Prefix []string
	p22Err    error
)

func buildPhase22Driver(t *testing.T) (string, []string) {
	t.Helper()
	p22Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p22Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p22-*")
		if err != nil {
			p22Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase22_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase22_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p22Err = fmt.Errorf("dafny build phase22_driver.dfy: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p22Bin, p22Prefix = dotnetBin, []string{outBase + ".dll"}
	})
	if p22Err != nil {
		t.Fatal(p22Err)
	}
	return p22Bin, p22Prefix
}

func TestPhase22ClosureSemanticDiff(t *testing.T) {
	bin, prefix := buildPhase22Driver(t)
	rng := rand.New(rand.NewSource(2201))
	for trial := 0; trial < 60; trial++ {
		n := 1 + rng.Intn(6)
		g := generic_graph.NewGraph[int](true, true)
		args := []string{strconv.Itoa(n), ""}
		for v := 0; v < n; v++ {
			if err := g.AddNode(v); err != nil {
				t.Fatal(err)
			}
		}
		for v := 0; v < n; v++ {
			for w := 0; w < n; w++ {
				if rng.Intn(4) == 0 {
					if err := g.AddEdge(v, w); err != nil {
						t.Fatal(err)
					}
					args = append(args, fmt.Sprintf("%d,%d", v, w))
				}
			}
		}
		for strategy := generic_graph.AddSelfLoopsAlways; strategy <= generic_graph.AddSelfLoopsForCycles; strategy++ {
			args[1] = strconv.Itoa(int(strategy))
			closure := g.TransitiveClosure(strategy)
			var want []string
			for s := 0; s < n; s++ {
				var bits strings.Builder
				for v := 0; v < n; v++ {
					if closure.HasEdge(s, v) {
						bits.WriteByte('1')
					} else {
						bits.WriteByte('0')
					}
				}
				want = append(want, bits.String())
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
					t.Fatalf("trial %d strategy %d source %d: got %q want %q", trial, strategy, i, got[i], want[i])
				}
			}
		}
	}
}

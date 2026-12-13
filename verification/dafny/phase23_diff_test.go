/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package dafny_test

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

	"github.com/pschlump/pluto/bellman_ford"
	"github.com/pschlump/pluto/dijkstra"
	"github.com/pschlump/pluto/floyd_warshall"
	"github.com/pschlump/pluto/mst"
)

var (
	p23Once   sync.Once
	p23Bin    string
	p23Prefix []string
	p23Err    error
)

func buildPhase23Driver(t *testing.T) (string, []string) {
	t.Helper()
	p23Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p23Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p23-*")
		if err != nil {
			p23Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase23_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase23_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p23Err = fmt.Errorf("dafny build phase23_driver.dfy: %w\n%s", err, out)
			return
		}
		dotnetBin, err := exec.LookPath("dotnet")
		if err != nil {
			dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
		}
		p23Bin, p23Prefix = dotnetBin, []string{outBase + ".dll"}
	})
	if p23Err != nil {
		t.Fatal(p23Err)
	}
	return p23Bin, p23Prefix
}

func runPhase23(t *testing.T, args ...string) []string {
	t.Helper()
	bin, prefix := buildPhase23Driver(t)
	full := append(append([]string{}, prefix...), args...)
	raw, err := exec.Command(bin, full...).CombinedOutput()
	if err != nil {
		t.Fatalf("Phase 23 driver: %v\n%s", err, raw)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func phase23Distance(v float64) string {
	if math.IsInf(v, 1) {
		return "X"
	}
	return strconv.FormatInt(int64(v), 10)
}

func phase23CheckShortest(t *testing.T, trial int, g *dijkstra.EdgeWeightedDigraph, args []string) {
	t.Helper()
	n := g.V()
	got := runPhase23(t, args...)
	if len(got) != n {
		t.Fatalf("trial %d: got %d rows, want %d", trial, len(got), n)
	}
	all := dijkstra.NewDijkstraAllPairsSP(g)
	fw := floyd_warshall.NewFloydWarshall(g)
	for s := 0; s < n; s++ {
		bf := bellman_ford.NewBellmanFordSP(g, s)
		if bf.HasNegativeCycle() {
			t.Fatalf("trial %d: unexpected negative cycle", trial)
		}
		fields := strings.Split(got[s], ",")
		for w := 0; w < n; w++ {
			want := phase23Distance(all.Dist(s, w))
			if fields[w] != want || phase23Distance(bf.DistTo(w)) != want || phase23Distance(fw.Dist(s, w)) != want {
				t.Fatalf("trial %d %d->%d: Dafny %s, Dijkstra %s, Bellman-Ford %s, Floyd-Warshall %s", trial, s, w, fields[w], want, phase23Distance(bf.DistTo(w)), phase23Distance(fw.Dist(s, w)))
			}
		}
	}
}

func TestPhase23NonnegativeShortestPathDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(2301))
	for trial := 0; trial < 35; trial++ {
		n := 1 + rng.Intn(6)
		g := dijkstra.NewEdgeWeightedDigraph(n)
		args := []string{"shortest", strconv.Itoa(n)}
		for v := 0; v < n; v++ {
			for w := 0; w < n; w++ {
				if rng.Intn(4) == 0 {
					weight := rng.Intn(10)
					g.AddEdge(dijkstra.DirectedEdge{From: v, To: w, Weight: float64(weight)})
					args = append(args, fmt.Sprintf("%d,%d,%d", v, w, weight))
				}
			}
		}
		phase23CheckShortest(t, trial, g, args)
	}
}

func TestPhase23SignedDAGAndLongestPathDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(2302))
	for trial := 0; trial < 35; trial++ {
		n := 1 + rng.Intn(6)
		g := dijkstra.NewEdgeWeightedDigraph(n)
		args := []string{"shortest", strconv.Itoa(n)}
		negated := []string{"shortest", strconv.Itoa(n)}
		for v := 0; v < n; v++ {
			for w := v + 1; w < n; w++ {
				if rng.Intn(2) == 0 {
					weight := rng.Intn(11) - 4
					g.AddEdge(dijkstra.DirectedEdge{From: v, To: w, Weight: float64(weight)})
					args = append(args, fmt.Sprintf("%d,%d,%d", v, w, weight))
					negated = append(negated, fmt.Sprintf("%d,%d,%d", v, w, -weight))
				}
			}
		}
		shortest := runPhase23(t, args...)
		longestNegated := runPhase23(t, negated...)
		fw := floyd_warshall.NewFloydWarshall(g)
		for s := 0; s < n; s++ {
			bf := bellman_ford.NewBellmanFordSP(g, s)
			sp := bellman_ford.NewAcyclicSP(g, s)
			lp := bellman_ford.NewAcyclicLP(g, s)
			shortFields := strings.Split(shortest[s], ",")
			longFields := strings.Split(longestNegated[s], ",")
			for w := 0; w < n; w++ {
				want := phase23Distance(sp.DistTo(w))
				if shortFields[w] != want || phase23Distance(bf.DistTo(w)) != want || phase23Distance(fw.Dist(s, w)) != want {
					t.Fatalf("DAG trial %d %d->%d: shortest mismatch", trial, s, w)
				}
				wantLong := "X"
				if lp.HasPathTo(w) {
					wantLong = strconv.FormatInt(int64(-lp.DistTo(w)), 10)
				}
				if longFields[w] != wantLong {
					t.Fatalf("DAG trial %d %d->%d: negated longest %s, want %s", trial, s, w, longFields[w], wantLong)
				}
			}
		}
	}
}

func TestPhase23MinimumSpanningTreeDiff(t *testing.T) {
	rng := rand.New(rand.NewSource(2303))
	for trial := 0; trial < 35; trial++ {
		n := 1 + rng.Intn(5)
		g := dijkstra.NewEdgeWeightedGraph(n)
		args := []string{"mst", strconv.Itoa(n)}
		add := func(v, w, weight int) {
			g.AddEdge(dijkstra.Edge{V: v, W: w, Weight: float64(weight)})
			args = append(args, fmt.Sprintf("%d,%d,%d", v, w, weight))
		}
		for v := 1; v < n; v++ {
			add(v-1, v, rng.Intn(15)-5)
		}
		for extra := n - 1; extra < 9 && rng.Intn(2) == 0; extra++ {
			add(rng.Intn(n), rng.Intn(n), rng.Intn(15)-5)
		}
		got := runPhase23(t, args...)[0]
		results := []struct {
			name   string
			weight float64
			len    int
		}{
			{"lazy Prim", mst.NewLazyPrimMST(g).Weight(), mst.NewLazyPrimMST(g).Len()},
			{"eager Prim", mst.NewPrimMST(g).Weight(), mst.NewPrimMST(g).Len()},
			{"Kruskal", mst.NewKruskalMST(g).Weight(), mst.NewKruskalMST(g).Len()},
			{"Boruvka", mst.NewBoruvkaMST(g).Weight(), mst.NewBoruvkaMST(g).Len()},
		}
		want := n - 1
		for _, result := range results {
			if result.len != want || phase23Distance(result.weight) != got {
				t.Fatalf("MST trial %d %s: weight %v len %d, Dafny %s want len %d", trial, result.name, result.weight, result.len, got, want)
			}
		}
	}
}

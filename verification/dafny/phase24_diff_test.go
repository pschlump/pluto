package dafny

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

	"github.com/pschlump/pluto/assignment_problem"
	"github.com/pschlump/pluto/bipartite"
	"github.com/pschlump/pluto/dijkstra"
	"github.com/pschlump/pluto/global_mincut"
	"github.com/pschlump/pluto/graph"
	"github.com/pschlump/pluto/maxflow"
)

var phase24Driver struct {
	sync.Once
	path string
	err  error
}

func buildPhase24Driver(t *testing.T) string {
	t.Helper()
	phase24Driver.Do(func() {
		tmp, err := os.MkdirTemp("", "pluto-phase24-")
		if err != nil {
			phase24Driver.err = err
			return
		}
		phase24Driver.path = filepath.Join(tmp, "Phase24.dll")
		cmd := exec.Command("dafny", "build", "--target:cs", "--no-verify", "--output", phase24Driver.path, "phase24_driver.dfy")
		cmd.Dir = "."
		output, err := cmd.CombinedOutput()
		if err != nil {
			phase24Driver.err = fmt.Errorf("build Dafny driver: %w\n%s", err, output)
		}
	})
	if phase24Driver.err != nil {
		t.Fatal(phase24Driver.err)
	}
	return phase24Driver.path
}

func phase24EdgeArgs(edges []dijkstra.Edge) string {
	fields := make([]string, 0, 3*len(edges))
	for _, e := range edges {
		fields = append(fields, strconv.Itoa(e.V), strconv.Itoa(e.W), strconv.Itoa(int(e.Weight)))
	}
	return strings.Join(fields, ",")
}

func runPhase24(t *testing.T, args ...string) int {
	t.Helper()
	args = append([]string{buildPhase24Driver(t)}, args...)
	dotnetBin, err := exec.LookPath("dotnet")
	if err != nil {
		dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
	}
	cmd := exec.Command(dotnetBin, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Dafny driver %v: %v\n%s", args, err, output)
	}
	value, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		t.Fatalf("driver output %q: %v", output, err)
	}
	return value
}

func TestPhase24GlobalMincutDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2401))
	for trial := 0; trial < 50; trial++ {
		n := 2 + rng.Intn(5)
		g := dijkstra.NewEdgeWeightedGraph(n)
		var edges []dijkstra.Edge
		for v := 0; v < n; v++ {
			for w := v; w < n; w++ {
				if rng.Intn(3) == 0 {
					e := dijkstra.Edge{V: v, W: w, Weight: float64(rng.Intn(10))}
					g.AddEdge(e)
					edges = append(edges, e)
				}
			}
		}
		got := global_mincut.NewGlobalMincut(g).Weight()
		want := runPhase24(t, "global", strconv.Itoa(n), phase24EdgeArgs(edges))
		if got != float64(want) {
			t.Fatalf("global trial %d: got %v want %d (n=%d edges=%v)", trial, got, want, n, edges)
		}
	}
}

func TestPhase24MaxflowDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2402))
	for trial := 0; trial < 50; trial++ {
		n := 2 + rng.Intn(5)
		g := maxflow.NewFlowNetwork(n)
		var edges []dijkstra.Edge
		for v := 0; v < n; v++ {
			for w := 0; w < n; w++ {
				if rng.Intn(4) == 0 {
					capacity := rng.Intn(10)
					g.AddEdge(v, w, float64(capacity))
					edges = append(edges, dijkstra.Edge{V: v, W: w, Weight: float64(capacity)})
				}
			}
		}
		got := maxflow.NewFordFulkerson(g, 0, n-1).Value()
		want := runPhase24(t, "maxflow", strconv.Itoa(n), "0", strconv.Itoa(n-1), phase24EdgeArgs(edges))
		if got != float64(want) {
			t.Fatalf("maxflow trial %d: got %v want %d", trial, got, want)
		}
	}
}

func TestPhase24MatchingDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2403))
	for trial := 0; trial < 50; trial++ {
		n := 2 + rng.Intn(5)
		g := graph.NewGraph(n)
		var edges []dijkstra.Edge
		left := n / 2
		for v := 0; v < left; v++ {
			for w := left; w < n; w++ {
				if rng.Intn(3) == 0 {
					g.AddEdge(v, w)
					edges = append(edges, dijkstra.Edge{V: v, W: w})
				}
			}
		}
		matching := bipartite.NewHopcroftKarp(g)
		want := runPhase24(t, "matching", strconv.Itoa(n), phase24EdgeArgs(edges))
		if matching.Cardinality() != want {
			t.Fatalf("matching trial %d: got %d want %d", trial, matching.Cardinality(), want)
		}
	}
}

func TestPhase24AssignmentDifferential(t *testing.T) {
	rng := rand.New(rand.NewSource(2404))
	for trial := 0; trial < 50; trial++ {
		n := 1 + rng.Intn(5)
		matrix := make([][]float64, n)
		args := []string{"assignment", strconv.Itoa(n)}
		for i := 0; i < n; i++ {
			matrix[i] = make([]float64, n)
			for j := 0; j < n; j++ {
				weight := rng.Intn(21) - 10
				matrix[i][j] = float64(weight)
				args = append(args, strconv.Itoa(weight))
			}
		}
		got := assignment_problem.NewAssignmentProblem(matrix).Weight()
		want := runPhase24(t, args...)
		if got != float64(want) {
			t.Fatalf("assignment trial %d: got %v want %d", trial, got, want)
		}
	}
}

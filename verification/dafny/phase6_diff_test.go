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

	"github.com/pschlump/pluto/binomial_queue"
	"github.com/pschlump/pluto/fib_heap"
)

var (
	p6Once   sync.Once
	p6Bin    string
	p6Prefix []string
	p6Err    error
)

func buildPhase6Driver(t *testing.T) (string, []string) {
	t.Helper()
	p6Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p6Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p6-*")
		if err != nil {
			p6Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase6_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase6_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p6Err = fmt.Errorf("dafny build --target:cs phase6_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p6Bin = dotnetBin
			p6Prefix = []string{outBase + ".dll"}
			return
		}
		p6Bin = outBase
	})
	if p6Err != nil {
		if _, ok := p6Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p6Err)
		}
		t.Fatal(p6Err)
	}
	return p6Bin, p6Prefix
}

// reportOK renders a bool result the way the Dafny driver prints it.
func reportOK(ok bool) string {
	if ok {
		return "1"
	}
	return "0"
}

// TestBinomialQueueDifferentialAgainstDafny replays randomized Insert / Merge
// / DeleteMin / FindMin / Truncate traces against the verified model and
// compares every observable — including Slice()'s internal forest order, so
// the link order and carry propagation of the merge must agree exactly.
func TestBinomialQueueDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase6Driver(t)
	rng := rand.New(rand.NewSource(42))

	fixed := [][]string{
		{},
		{"i", "5"},
		{"i", "3", "i", "1", "i", "4", "i", "1", "i", "5", "i", "9", "i", "2", "i", "6"},
		{"w", "7", "w", "0", "w", "7", "i", "2", "m", "s", "d", "s"},
		{"i", "1", "w", "1", "w", "1", "w", "1", "m", "s", "d", "d", "d", "d", "s"},
	}
	for ci, ops := range fixed {
		q := binomial_queue.NewBinomialQueue[int]()
		w := binomial_queue.NewBinomialQueue[int]()
		args := append([]string{"bq"}, ops...)
		var out []string
		for i := 0; i < len(ops); i++ {
			switch ops[i] {
			case "i", "w":
				v, _ := strconv.Atoi(ops[i+1])
				if ops[i] == "i" {
					q.Insert(v)
				} else {
					w.Insert(v)
				}
				i++
			case "m":
				q.Merge(w)
				out = append(out, fmt.Sprintf("%d/%d", q.Len(), w.Len()))
			case "d":
				v, ok := q.DeleteMin()
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case "f":
				v, ok := q.FindMin()
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case "s":
				out = append(out, "["+formatInts(q.Slice())+"]")
			case "t":
				q.Truncate()
			}
		}
		for q.Len() > 0 {
			v, _ := q.DeleteMin()
			args = append(args, "d")
			out = append(out, strconv.Itoa(v))
		}
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("binomial_queue fixed case %d mismatch:\n  Go:    %s\n  Dafny: %s", ci, got, want)
		}
	}

	for trial := 0; trial < 14; trial++ {
		q := binomial_queue.NewBinomialQueue[int]()
		w := binomial_queue.NewBinomialQueue[int]()
		args := []string{"bq"}
		var out []string
		for step := 0; step < 90; step++ {
			switch rng.Intn(12) {
			case 0, 1, 2, 3, 4:
				v := rng.Intn(16) - 8
				q.Insert(v)
				args = append(args, "i", strconv.Itoa(v))
			case 5, 6:
				v := rng.Intn(16) - 8
				w.Insert(v)
				args = append(args, "w", strconv.Itoa(v))
			case 7:
				q.Merge(w)
				args = append(args, "m")
				out = append(out, fmt.Sprintf("%d/%d", q.Len(), w.Len()))
			case 8:
				v, ok := q.DeleteMin()
				args = append(args, "d")
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case 9:
				v, ok := q.FindMin()
				args = append(args, "f")
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case 10:
				out = append(out, "["+formatInts(q.Slice())+"]")
				args = append(args, "s")
			case 11:
				if step == 60 {
					q.Truncate()
					args = append(args, "t")
				}
			}
		}
		q.Merge(w)
		args = append(args, "m")
		out = append(out, fmt.Sprintf("%d/%d", q.Len(), w.Len()))
		for q.Len() > 0 {
			v, _ := q.DeleteMin()
			args = append(args, "d")
			out = append(out, strconv.Itoa(v))
		}
		if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
			t.Fatalf("binomial_queue trial %d mismatch:\n  Go:    %s\n  Dafny: %s", trial, got, want)
		}
	}
}

// TestFibHeapDifferentialAgainstDafny replays randomized indexed traces —
// Insert / Change / DecreaseKey / Delete / Pop / Peek / Value / Truncate /
// All, with heavy value ties — against the verified model.  Because the model
// mirrors the Go ring order exactly, even WHICH index pops first on a tie
// must agree.
func TestFibHeapDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase6Driver(t)
	rng := rand.New(rand.NewSource(42))

	for _, capN := range []int{1, 3, 8, 20} {
		for trial := 0; trial < 5; trial++ {
			q := fib_heap.NewIndexFibonacciPQ[int](capN)
			args := []string{"fh", strconv.Itoa(capN)}
			var out []string

			for step := 0; step < 90; step++ {
				k := rng.Intn(capN+2) - 1
				v := rng.Intn(9) - 4
				switch rng.Intn(12) {
				case 0, 1, 2, 3:
					ok := q.Insert(k, v)
					args = append(args, "i", strconv.Itoa(k), strconv.Itoa(v))
					out = append(out, reportOK(ok))
				case 4:
					ok := q.Change(k, v)
					args = append(args, "c", strconv.Itoa(k), strconv.Itoa(v))
					out = append(out, reportOK(ok))
				case 5, 6:
					ok := q.DecreaseKey(k, v)
					args = append(args, "r", strconv.Itoa(k), strconv.Itoa(v))
					out = append(out, reportOK(ok))
				case 7:
					ok := q.Delete(k)
					args = append(args, "x", strconv.Itoa(k))
					out = append(out, reportOK(ok))
				case 8:
					pk, pv, ok := q.Pop()
					args = append(args, "p")
					if ok {
						out = append(out, fmt.Sprintf("%d:%d", pk, pv))
					} else {
						out = append(out, "_")
					}
				case 9:
					pk, pv, ok := q.Peek()
					args = append(args, "k")
					if ok {
						out = append(out, fmt.Sprintf("%d:%d", pk, pv))
					} else {
						out = append(out, "_")
					}
				case 10:
					val, ok := q.Value(k)
					args = append(args, "v", strconv.Itoa(k))
					if ok {
						out = append(out, strconv.Itoa(val))
					} else {
						out = append(out, "_")
					}
				case 11:
					if step == 55 {
						q.Truncate()
						args = append(args, "t")
					} else {
						args = append(args, "a")
						out = append(out, "["+sortedPairs(q.All())+"]")
					}
				}
			}

			args = append(args, "a")
			out = append(out, "["+sortedPairs(q.All())+"]")
			for {
				pk, pv, ok := q.Pop()
				if !ok {
					break
				}
				args = append(args, "p")
				out = append(out, fmt.Sprintf("%d:%d", pk, pv))
			}

			if got, want := strings.Join(out, ";"), runDriver(t, bin, prefix, args); got != want {
				t.Fatalf("fib_heap(n=%d) trial %d mismatch:\n  Go:    %s\n  Dafny: %s", capN, trial, got, want)
			}
		}
	}
}

// sortedPairs renders All()'s (index, value) pairs as "value:index", ordered
// by value then index — ties in All are unspecified on both sides.
func sortedPairs(seq func(func(int, int) bool)) string {
	type pair struct {
		v, k int
	}
	var ps []pair
	for k, v := range seq {
		ps = append(ps, pair{v, k})
	}
	for i := 1; i < len(ps); i++ {
		for j := i; j > 0 && (ps[j].v < ps[j-1].v || (ps[j].v == ps[j-1].v && ps[j].k < ps[j-1].k)); j-- {
			ps[j], ps[j-1] = ps[j-1], ps[j]
		}
	}
	parts := make([]string, len(ps))
	for i, p := range ps {
		parts[i] = fmt.Sprintf("%d:%d", p.v, p.k)
	}
	return strings.Join(parts, ",")
}

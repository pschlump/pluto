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

	"github.com/pschlump/pluto/index_pq"
	"github.com/pschlump/pluto/min_max_pq"
	"github.com/pschlump/pluto/multiway_pq"
	"github.com/pschlump/pluto/priority_queue"
	"github.com/pschlump/pluto/stable_pq"
)

var (
	p5Once   sync.Once
	p5Bin    string
	p5Prefix []string
	p5Err    error
)

func buildPhase5Driver(t *testing.T) (string, []string) {
	t.Helper()
	p5Once.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			p5Err = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-p5-*")
		if err != nil {
			p5Err = err
			return
		}
		outBase := filepath.Join(tmp, "phase5_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "phase5_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			p5Err = fmt.Errorf("dafny build --target:cs phase5_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			p5Bin = dotnetBin
			p5Prefix = []string{outBase + ".dll"}
			return
		}
		p5Bin = outBase
	})
	if p5Err != nil {
		if _, ok := p5Err.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", p5Err)
		}
		t.Fatal(p5Err)
	}
	return p5Bin, p5Prefix
}

func TestPriorityQueueDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase5Driver(t)
	rng := rand.New(rand.NewSource(42))

	for trial := 0; trial < 8; trial++ {
		q := priority_queue.NewPriorityQueue[int]()
		args := []string{"pq"}
		var out []string

		for step := 0; step < 60; step++ {
			switch rng.Intn(7) {
			case 0, 1:
				v := rng.Intn(30) - 15
				q.Insert(v)
				args = append(args, "i", strconv.Itoa(v))
			case 2:
				v, ok := q.Pop()
				args = append(args, "p")
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case 3:
				v, ok := q.Peek()
				args = append(args, "k")
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case 4:
				pos := rng.Intn(q.Len()+3) - 1
				nv := rng.Intn(30) - 15
				ok := q.UpdatePriority(pos, nv)
				args = append(args, "u", strconv.Itoa(pos), strconv.Itoa(nv))
				if ok {
					out = append(out, "1")
				} else {
					out = append(out, "0")
				}
			case 5:
				pos := rng.Intn(q.Len()+3) - 1
				v, ok := q.Delete(pos)
				args = append(args, "d", strconv.Itoa(pos))
				if ok {
					out = append(out, strconv.Itoa(v))
				} else {
					out = append(out, "_")
				}
			case 6:
				if step == 40 {
					q.Truncate()
					args = append(args, "t")
				} else {
					var xs []int
					for v := range q.All() {
						xs = append(xs, v)
					}
					args = append(args, "a")
					out = append(out, "["+formatInts(xs)+"]")
				}
			}
		}

		// Final sorted drain.
		var xs []int
		for v := range q.All() {
			xs = append(xs, v)
		}
		args = append(args, "a")
		out = append(out, "["+formatInts(xs)+"]")

		got := strings.Join(out, ";")
		want := runDriver(t, bin, prefix, args)
		if got != want {
			t.Fatalf("priority_queue trial %d mismatch:\n  Go:    %s\n  Dafny: %s", trial, got, want)
		}
	}
}

func TestMultiwayPQDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase5Driver(t)
	rng := rand.New(rand.NewSource(42))

	for _, d := range []int{2, 3, 4, 8} {
		for trial := 0; trial < 4; trial++ {
			h := multiway_pq.NewDHeap[int](d)
			args := []string{"mpq", strconv.Itoa(d)}
			var out []string

			for step := 0; step < 60; step++ {
				switch rng.Intn(7) {
				case 0, 1:
					v := rng.Intn(40) - 20
					h.Push(v)
					args = append(args, "i", strconv.Itoa(v))
				case 2:
					v, ok := h.Pop()
					args = append(args, "p")
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
				case 3:
					v, ok := h.Peek()
					args = append(args, "k")
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
				case 4:
					pos := rng.Intn(h.Len()+3) - 1
					nv := rng.Intn(40) - 20
					ok := h.Fix(pos, nv)
					args = append(args, "f", strconv.Itoa(pos), strconv.Itoa(nv))
					if ok {
						out = append(out, "1")
					} else {
						out = append(out, "0")
					}
				case 5:
					pos := rng.Intn(h.Len()+3) - 1
					v, ok := h.Delete(pos)
					args = append(args, "d", strconv.Itoa(pos))
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
				case 6:
					if step == 35 {
						h.Truncate()
						args = append(args, "t")
					} else {
						cnt := rng.Intn(6) + 1
						batch := make([]int, cnt)
						args = append(args, "h", strconv.Itoa(cnt))
						for j := 0; j < cnt; j++ {
							batch[j] = rng.Intn(40) - 20
							args = append(args, strconv.Itoa(batch[j]))
						}
						h.AppendHeap(batch)
						for i := (h.Len() - 2) / h.D(); i >= 0; i-- {
							h.Heapify(h.Len(), i)
						}
					}
				}
			}

			for h.Len() > 0 {
				v, _ := h.Pop()
				args = append(args, "p")
				out = append(out, strconv.Itoa(v))
			}

			got := strings.Join(out, ";")
			want := runDriver(t, bin, prefix, args)
			if got != want {
				t.Fatalf("multiway_pq(d=%d) trial %d mismatch:\n  Go:    %s\n  Dafny: %s", d, trial, got, want)
			}
		}
	}
}

func TestStablePQDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase5Driver(t)
	type tagItem struct {
		key int
		tag int
	}
	cmpKey := func(a, b tagItem) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	}

	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 8; trial++ {
		q := stable_pq.NewStablePQFunc(cmpKey)
		args := []string{"spq"}
		var out []string
		tag := 0

		for step := 0; step < 60; step++ {
			switch rng.Intn(5) {
			case 0, 1, 2:
				key := rng.Intn(5) - 2 // heavy ties to test FIFO stability
				tag++
				q.Insert(tagItem{key: key, tag: tag})
				args = append(args, "i", strconv.Itoa(key))
			case 3:
				it, ok := q.Pop()
				args = append(args, "p")
				if ok {
					out = append(out, fmt.Sprintf("%d:%d", it.key, it.tag))
				} else {
					out = append(out, "_")
				}
			case 4:
				if step == 30 {
					q.Truncate()
					args = append(args, "t")
				} else {
					var parts []string
					for it := range q.All() {
						parts = append(parts, fmt.Sprintf("%d:%d", it.key, it.tag))
					}
					args = append(args, "a")
					out = append(out, "["+strings.Join(parts, ",")+"]")
				}
			}
		}
		for q.Len() > 0 {
			it, _ := q.Pop()
			args = append(args, "p")
			out = append(out, fmt.Sprintf("%d:%d", it.key, it.tag))
		}

		got := strings.Join(out, ";")
		want := runDriver(t, bin, prefix, args)
		if got != want {
			t.Fatalf("stable_pq trial %d mismatch:\n  Go:    %s\n  Dafny: %s", trial, got, want)
		}
	}
}

func TestMinMaxPQDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase5Driver(t)
	rng := rand.New(rand.NewSource(42))

	for _, limit := range []int{-1, 1, 3, 7, 15} {
		for trial := 0; trial < 4; trial++ {
			var q *min_max_pq.MinMaxPriorityQueue[int]
			if limit > 0 {
				q = min_max_pq.NewBoundedMinMaxPriorityQueue[int](limit)
			} else {
				q = min_max_pq.NewMinMaxPriorityQueue[int]()
			}
			args := []string{"mmpq", strconv.Itoa(limit)}
			var out []string

			for step := 0; step < 80; step++ {
				switch rng.Intn(7) {
				case 0, 1, 2:
					v := rng.Intn(25) - 12
					q.Push(v)
					args = append(args, "i", strconv.Itoa(v))
				case 3:
					v, ok := q.PopMin()
					args = append(args, "pmin")
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
				case 4:
					v, ok := q.PopMax()
					args = append(args, "pmax")
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
				case 5:
					v, ok := q.PeekMin()
					args = append(args, "kmin")
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
					v2, ok2 := q.PeekMax()
					args = append(args, "kmax")
					if ok2 {
						out = append(out, strconv.Itoa(v2))
					} else {
						out = append(out, "_")
					}
				case 6:
					if step == 50 {
						q.Clear()
						args = append(args, "c")
					}
				}
			}

			// Alternate draining min and max to exercise both ends down to empty.
			for i := 0; q.Len() > 0; i++ {
				if i%2 == 0 {
					v, _ := q.PopMin()
					args = append(args, "pmin")
					out = append(out, strconv.Itoa(v))
				} else {
					v, _ := q.PopMax()
					args = append(args, "pmax")
					out = append(out, strconv.Itoa(v))
				}
			}

			got := strings.Join(out, ";")
			want := runDriver(t, bin, prefix, args)
			if got != want {
				t.Fatalf("min_max_pq(limit=%d) trial %d mismatch:\n  Go:    %s\n  Dafny: %s", limit, trial, got, want)
			}
		}
	}
}

func TestIndexPQDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildPhase5Driver(t)
	rng := rand.New(rand.NewSource(42))

	for _, capN := range []int{1, 4, 12, 25} {
		for trial := 0; trial < 4; trial++ {
			q := index_pq.NewIndexPQ[int](capN)
			args := []string{"ipq", strconv.Itoa(capN)}
			var out []string

			for step := 0; step < 70; step++ {
				switch rng.Intn(8) {
				case 0, 1:
					k := rng.Intn(capN+2) - 1
					v := rng.Intn(20) - 10
					ok := q.Insert(k, v)
					args = append(args, "i", strconv.Itoa(k), strconv.Itoa(v))
					if ok {
						out = append(out, "1")
					} else {
						out = append(out, "0")
					}
				case 2:
					k := rng.Intn(capN+2) - 1
					v := rng.Intn(20) - 10
					ok := q.Change(k, v)
					args = append(args, "c", strconv.Itoa(k), strconv.Itoa(v))
					if ok {
						out = append(out, "1")
					} else {
						out = append(out, "0")
					}
				case 3:
					k := rng.Intn(capN+2) - 1
					ok := q.Delete(k)
					args = append(args, "d", strconv.Itoa(k))
					if ok {
						out = append(out, "1")
					} else {
						out = append(out, "0")
					}
				case 4:
					k, v, ok := q.Pop()
					args = append(args, "p")
					if ok {
						out = append(out, fmt.Sprintf("%d:%d", k, v))
					} else {
						out = append(out, "_")
					}
				case 5:
					k, v, ok := q.Peek()
					args = append(args, "k")
					if ok {
						out = append(out, fmt.Sprintf("%d:%d", k, v))
					} else {
						out = append(out, "_")
					}
				case 6:
					k := rng.Intn(capN+2) - 1
					v, ok := q.Value(k)
					args = append(args, "v", strconv.Itoa(k))
					if ok {
						out = append(out, strconv.Itoa(v))
					} else {
						out = append(out, "_")
					}
				case 7:
					if step == 45 {
						q.Truncate()
						args = append(args, "t")
					} else {
						var parts []string
						for k, v := range q.All() {
							parts = append(parts, fmt.Sprintf("%d:%d", k, v))
						}
						args = append(args, "a")
						out = append(out, "["+strings.Join(parts, ",")+"]")
					}
				}
			}

			var parts []string
			for k, v := range q.All() {
				parts = append(parts, fmt.Sprintf("%d:%d", k, v))
			}
			args = append(args, "a")
			out = append(out, "["+strings.Join(parts, ",")+"]")

			got := strings.Join(out, ";")
			want := runDriver(t, bin, prefix, args)
			if got != want {
				t.Fatalf("index_pq(n=%d) trial %d mismatch:\n  Go:    %s\n  Dafny: %s", capN, trial, got, want)
			}
		}
	}
}

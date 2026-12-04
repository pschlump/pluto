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

	"github.com/pschlump/pluto/evicting_queue"
	"github.com/pschlump/pluto/queue"
	"github.com/pschlump/pluto/stack"
)

var (
	linearOnce   sync.Once
	linearBin    string
	linearPrefix []string
	linearErr    error
)

func buildLinearDriver(t *testing.T) (string, []string) {
	t.Helper()
	linearOnce.Do(func() {
		dafnyBin, err := exec.LookPath("dafny")
		if err != nil {
			linearErr = err
			return
		}
		tmp, err := os.MkdirTemp("", "pluto-dafny-linear-*")
		if err != nil {
			linearErr = err
			return
		}
		outBase := filepath.Join(tmp, "linear_driver")
		cmd := exec.Command(dafnyBin, "build", "--no-verify", "--target:cs", "-o", outBase, "linear_driver.dfy")
		if out, err := cmd.CombinedOutput(); err != nil {
			linearErr = fmt.Errorf("dafny build --target:cs linear_driver.dfy failed: %w\n%s", err, out)
			return
		}
		if _, err := os.Stat(outBase + ".dll"); err == nil {
			dotnetBin, err := exec.LookPath("dotnet")
			if err != nil {
				dotnetBin = "/opt/homebrew/opt/dotnet@8/bin/dotnet"
			}
			linearBin = dotnetBin
			linearPrefix = []string{outBase + ".dll"}
			return
		}
		linearBin = outBase
	})
	if linearErr != nil {
		if _, ok := linearErr.(*exec.Error); ok {
			t.Skipf("dafny not installed: %v", linearErr)
		}
		t.Fatal(linearErr)
	}
	return linearBin, linearPrefix
}

func TestStackDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildLinearDriver(t)

	var st stack.Stack[int]
	args := []string{"stack"}
	var goTrace strings.Builder
	emit := func(line string) {
		goTrace.WriteString(line)
		goTrace.WriteByte('\n')
	}

	rng := rand.New(rand.NewSource(42))
	// Empty ops first.
	args = append(args, "K", "O", "S", "C")
	v, err := st.Peek()
	emit(fmt.Sprintf("K:%d:%d", v, boolInt(err == nil)))
	v, err = st.Pop()
	emit(fmt.Sprintf("O:%d:%d", v, boolInt(err == nil)))
	emit("S:" + formatInts(st.Slice()))
	emit(fmt.Sprintf("C:%d", boolInt(st.Equal(st.Clone()))))

	for step := 0; step < 300; step++ {
		switch r := rng.Intn(10); {
		case r < 5:
			x := rng.Intn(40) - 20
			st.Push(x)
			args = append(args, "P", strconv.Itoa(x))
		case r < 8:
			v, err := st.Pop()
			args = append(args, "O")
			emit(fmt.Sprintf("O:%d:%d", v, boolInt(err == nil)))
		case r == 8:
			v, err := st.Peek()
			args = append(args, "K")
			emit(fmt.Sprintf("K:%d:%d", v, boolInt(err == nil)))
		default:
			if step%30 == 0 {
				st.Truncate()
				args = append(args, "T")
			} else {
				args = append(args, "C")
				emit(fmt.Sprintf("C:%d", boolInt(st.Equal(st.Clone()))))
			}
		}
		if step%15 == 0 || step == 299 {
			args = append(args, "S")
			emit("S:" + formatInts(st.Slice()))
		}
	}

	compareTraces(t, "stack", strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
}

func TestQueueDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildLinearDriver(t)

	var q queue.Queue[int]
	args := []string{"queue"}
	var goTrace strings.Builder
	emit := func(line string) {
		goTrace.WriteString(line)
		goTrace.WriteByte('\n')
	}

	rng := rand.New(rand.NewSource(42))
	args = append(args, "K", "O", "D", "S", "C")
	v, err := q.Peek()
	emit(fmt.Sprintf("K:%d:%d", v, boolInt(err == nil)))
	emit(fmt.Sprintf("O:%d", boolInt(q.Pop() == nil)))
	v, err = q.Dequeue()
	emit(fmt.Sprintf("D:%d:%d", v, boolInt(err == nil)))
	emit("S:" + formatInts(q.Slice()))
	emit(fmt.Sprintf("C:%d", boolInt(q.Equal(q.Clone()))))

	for step := 0; step < 300; step++ {
		switch r := rng.Intn(10); {
		case r < 3:
			x := rng.Intn(40) - 20
			q.Push(x)
			args = append(args, "P", strconv.Itoa(x))
		case r < 5:
			x := rng.Intn(40) - 20
			q.Enqueue(x)
			args = append(args, "E", strconv.Itoa(x))
		case r < 7:
			v, err := q.Dequeue()
			args = append(args, "D")
			emit(fmt.Sprintf("D:%d:%d", v, boolInt(err == nil)))
		case r == 7:
			args = append(args, "O")
			emit(fmt.Sprintf("O:%d", boolInt(q.Pop() == nil)))
		case r == 8:
			v, err := q.Peek()
			args = append(args, "K")
			emit(fmt.Sprintf("K:%d:%d", v, boolInt(err == nil)))
		default:
			if step%30 == 0 {
				q.Truncate()
				args = append(args, "T")
			} else {
				args = append(args, "C")
				emit(fmt.Sprintf("C:%d", boolInt(q.Equal(q.Clone()))))
			}
		}
		if step%15 == 0 || step == 299 {
			args = append(args, "S")
			emit("S:" + formatInts(q.Slice()))
		}
	}

	compareTraces(t, "queue", strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
}

func TestEvictingQueueDifferentialAgainstDafny(t *testing.T) {
	bin, prefix := buildLinearDriver(t)

	for _, capacity := range []int{0, 1, 2, 3, 5, 7} {
		rng := rand.New(rand.NewSource(int64(42 + capacity)))
		q := evicting_queue.NewQueue[int](capacity)
		args := []string{"evict", strconv.Itoa(capacity)}
		var goTrace strings.Builder
		emit := func(line string) {
			goTrace.WriteString(line)
			goTrace.WriteByte('\n')
		}

		for step := 0; step < 180; step++ {
			switch r := rng.Intn(10); {
			case r < 4:
				x := rng.Intn(30) - 15
				q.Push(x)
				args = append(args, "P", strconv.Itoa(x))
			case r < 6: // PushAll spanning < capacity, == capacity, and > capacity
				k := rng.Intn(capacity + 4)
				batch := make([]int, k)
				args = append(args, "A", strconv.Itoa(k))
				for j := 0; j < k; j++ {
					batch[j] = rng.Intn(30) - 15
					args = append(args, strconv.Itoa(batch[j]))
				}
				q.PushAll(batch)
			case r < 8:
				v, ok := q.Pop()
				args = append(args, "O")
				emit(fmt.Sprintf("O:%d:%d", v, boolInt(ok)))
			case r == 8:
				v, ok := q.Peek()
				args = append(args, "K")
				emit(fmt.Sprintf("K:%d:%d", v, boolInt(ok)))
			default:
				if step%40 == 0 {
					q.Clear()
					args = append(args, "X")
				} else {
					args = append(args, "C")
					emit(fmt.Sprintf("C:%d", boolInt(q.Equal(q.Clone()))))
				}
			}
			if step%10 == 0 || step == 179 {
				args = append(args, "R", "S")
				emit(fmt.Sprintf("R:%d:%d", q.Len(), q.RemainingCapacity()))
				emit("S:" + formatInts(q.Slice()))
			}
		}

		compareTraces(t, fmt.Sprintf("evicting_queue(cap=%d)", capacity),
			strings.TrimSpace(goTrace.String()), runDriver(t, bin, prefix, args))
	}
}

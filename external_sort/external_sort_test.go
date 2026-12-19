package external_sort

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type int64Codec struct {
	encodeCalls int
	decodeCalls int
	encodeAt    int
	decodeAt    int
	encodeErr   error
	decodeErr   error
}

func (c *int64Codec) Encode(w io.Writer, value int64) error {
	c.encodeCalls++
	if c.encodeAt > 0 && c.encodeCalls == c.encodeAt {
		return c.encodeErr
	}
	var data [8]byte
	binary.LittleEndian.PutUint64(data[:], uint64(value))
	_, err := w.Write(data[:])
	return err
}

func (c *int64Codec) Decode(r io.Reader) (int64, error) {
	c.decodeCalls++
	if c.decodeAt > 0 && c.decodeCalls == c.decodeAt {
		return 0, c.decodeErr
	}
	var data [8]byte
	if _, err := io.ReadFull(r, data[:]); err != nil {
		return 0, err
	}
	return int64(binary.LittleEndian.Uint64(data[:])), nil
}

func valuesIterator[T any](values []T, failAt int, failure error) IteratorFunc[T] {
	i := 0
	return func() (T, bool, error) {
		if failAt > 0 && i == failAt {
			var zero T
			return zero, false, failure
		}
		if i == len(values) {
			var zero T
			return zero, true, nil
		}
		value := values[i]
		i++
		return value, false, nil
	}
}

func generatedValues(n int) []int64 {
	values := make([]int64, n)
	state := uint64(42)
	for i := range values {
		state = state*6364136223846793005 + 1442695040888963407
		values[i] = int64((state >> 16) ^ (1 << 63))
	}
	return values
}

func sortValues(t *testing.T, values []int64, runRecords, fanIn int) []int64 {
	t.Helper()
	parent := t.TempDir()
	output := make([]int64, 0, len(values))
	err := Sort(context.Background(), valuesIterator(values, 0, nil), func(value int64) error {
		output = append(output, value)
		return nil
	}, Config[int64]{
		TempDir: parent, RunRecords: runRecords, MergeFanIn: fanIn,
		BufferSize: 128, Codec: &int64Codec{},
	})
	if err != nil {
		t.Fatalf("Sort() error = %v", err)
	}
	assertWorkspaceRemoved(t, parent)
	return output
}

func assertWorkspaceRemoved(t *testing.T, parent string) {
	t.Helper()
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary workspace remains: %v", entries)
	}
}

func TestSortMatchesSliceOracle(t *testing.T) {
	for _, test := range []struct {
		name       string
		n          int
		runRecords int
		fanIn      int
	}{
		{name: "empty", n: 0, runRecords: 7, fanIn: 3},
		{name: "one", n: 1, runRecords: 7, fanIn: 3},
		{name: "belowRunLimit", n: 19, runRecords: 20, fanIn: 3},
		{name: "exactRunLimit", n: 20, runRecords: 20, fanIn: 3},
		{name: "severalRuns", n: 101, runRecords: 7, fanIn: 16},
		{name: "multipleLevels", n: 1000, runRecords: 7, fanIn: 3},
		{name: "minimumFanIn", n: 1025, runRecords: 4, fanIn: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := generatedValues(test.n)
			want := slices.Clone(values)
			slices.Sort(want)
			got := sortValues(t, values, test.runRecords, test.fanIn)
			if !slices.Equal(got, want) {
				t.Fatalf("Sort() mismatch for %d values", test.n)
			}
		})
	}
}

func TestMultiLevelMerges(t *testing.T) {
	const n = 100
	values := generatedValues(n)
	codec := &int64Codec{}
	output := 0
	err := Sort(context.Background(), valuesIterator(values, 0, nil), func(int64) error {
		output++
		return nil
	}, Config[int64]{
		TempDir: t.TempDir(), RunRecords: 7, MergeFanIn: 3, BufferSize: 64, Codec: codec,
	})
	if err != nil {
		t.Fatal(err)
	}
	if output != n {
		t.Fatalf("output count = %d, want %d", output, n)
	}
	// Fifteen initial runs merge to five, then two. Each intermediate pass
	// encodes every record; the final merge writes directly to the caller.
	if codec.encodeCalls != 3*n {
		t.Fatalf("Encode calls = %d, want %d across initial runs and two merge levels", codec.encodeCalls, 3*n)
	}
	if codec.decodeCalls != 3*n {
		t.Fatalf("Decode calls = %d, want %d across two merge levels and final output", codec.decodeCalls, 3*n)
	}
}

func TestSortFuncIsStable(t *testing.T) {
	const n = 2000
	values := make([]int64, n)
	for i := range values {
		key := int64((i*17 + i/9) % 13)
		values[i] = key<<32 | int64(i)
	}
	want := slices.Clone(values)
	compare := func(a, b int64) int {
		switch aKey, bKey := a>>32, b>>32; {
		case aKey < bKey:
			return -1
		case aKey > bKey:
			return 1
		default:
			return 0
		}
	}
	slices.SortStableFunc(want, compare)
	got := sortFuncForTest(t, values, 11, 3, func(a, b int64) (int, error) {
		return compare(a, b), nil
	}, nil)
	if !slices.Equal(got, want) {
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("equal-key order changed at output %d: got %#x, want %#x", i, got[i], want[i])
			}
		}
	}
}

func sortFuncForTest(t *testing.T, values []int64, runRecords, fanIn int, compare CompareFunc[int64], codec *int64Codec) []int64 {
	t.Helper()
	if codec == nil {
		codec = &int64Codec{}
	}
	output := make([]int64, 0, len(values))
	err := SortFunc(context.Background(), valuesIterator(values, 0, nil), func(value int64) error {
		output = append(output, value)
		return nil
	}, Config[int64]{
		TempDir: t.TempDir(), RunRecords: runRecords, MergeFanIn: fanIn,
		BufferSize: 64, Codec: codec, Compare: compare,
	})
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func TestInputEncodeDecodeCompareAndOutputErrors(t *testing.T) {
	inputErr := errors.New("input failed")
	encodeErr := errors.New("encode failed")
	decodeErr := errors.New("malformed record")
	compareErr := errors.New("compare failed")
	outputErr := errors.New("output failed")
	values := generatedValues(100)

	tests := []struct {
		name string
		cfg  Config[int64]
		in   Iterator[int64]
		out  func(int64) error
		want error
	}{
		{
			name: "input", in: valuesIterator(values, 23, inputErr),
			cfg: Config[int64]{Codec: &int64Codec{}, RunRecords: 7}, want: inputErr,
		},
		{
			name: "encode", in: valuesIterator(values, 0, nil),
			cfg: Config[int64]{Codec: &int64Codec{encodeAt: 19, encodeErr: encodeErr}, RunRecords: 7}, want: encodeErr,
		},
		{
			name: "decode", in: valuesIterator(values, 0, nil),
			cfg: Config[int64]{Codec: &int64Codec{decodeAt: 19, decodeErr: decodeErr}, RunRecords: 7, MergeFanIn: 3}, want: decodeErr,
		},
		{
			name: "compare", in: valuesIterator(values, 0, nil),
			cfg: Config[int64]{Codec: &int64Codec{}, RunRecords: 20, Compare: func(a, b int64) (int, error) {
				return 0, compareErr
			}}, want: compareErr,
		},
		{
			name: "output", in: valuesIterator(values, 0, nil),
			cfg: Config[int64]{Codec: &int64Codec{}, RunRecords: 7, MergeFanIn: 3},
			out: func(int64) error { return outputErr }, want: outputErr,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parent := t.TempDir()
			test.cfg.TempDir = parent
			test.cfg.BufferSize = 64
			if test.out == nil {
				test.out = func(int64) error { return nil }
			}
			var err error
			if test.cfg.Compare != nil {
				err = SortFunc(context.Background(), test.in, test.out, test.cfg)
			} else {
				err = Sort(context.Background(), test.in, test.out, test.cfg)
			}
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want errors.Is(%v)", err, test.want)
			}
			assertWorkspaceRemoved(t, parent)
		})
	}
}

func TestTruncatedRunIsReported(t *testing.T) {
	values := []int64{3, 2, 1}
	parent := t.TempDir()
	err := Sort(context.Background(), valuesIterator(values, 0, nil), func(int64) error { return nil }, Config[int64]{
		TempDir: parent, RunRecords: 3, BufferSize: 64,
		Codec: &truncatingCodec{},
	})
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error = %v, want io.ErrUnexpectedEOF", err)
	}
	assertWorkspaceRemoved(t, parent)
}

type truncatingCodec struct{ calls int }

func (c *truncatingCodec) Encode(w io.Writer, value int64) error {
	var data [8]byte
	binary.LittleEndian.PutUint64(data[:], uint64(value))
	_, err := w.Write(data[:4])
	return err
}
func (c *truncatingCodec) Decode(r io.Reader) (int64, error) {
	var data [8]byte
	_, err := io.ReadFull(r, data[:])
	return 0, err
}

func TestCancellationCleansWorkspace(t *testing.T) {
	for _, test := range []struct {
		name string
		n    int
	}{
		{name: "beforeStart", n: 0},
		{name: "duringOutput", n: 11},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			parent := t.TempDir()
			if test.n == 0 {
				cancel()
			}
			calls := 0
			err := Sort(ctx, valuesIterator(generatedValues(100), 0, nil), func(int64) error {
				calls++
				if calls == test.n {
					cancel()
				}
				return nil
			}, Config[int64]{TempDir: parent, RunRecords: 7, MergeFanIn: 3, BufferSize: 64, Codec: &int64Codec{}})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("error = %v, want context.Canceled", err)
			}
			assertWorkspaceRemoved(t, parent)
		})
	}
}

func TestCleanupErrorIsPropagatedAndJoined(t *testing.T) {
	cleanupErr := errors.New("cleanup failed")
	originalRemoveAll := removeAll
	t.Cleanup(func() { removeAll = originalRemoveAll })
	removeAll = func(string) error { return cleanupErr }

	err := Sort(context.Background(), valuesIterator([]int64{2, 1}, 0, nil), func(int64) error { return nil }, Config[int64]{
		TempDir: t.TempDir(), BufferSize: 64, Codec: &int64Codec{},
	})
	if !errors.Is(err, cleanupErr) {
		t.Fatalf("cleanup error = %v", err)
	}

	inputErr := errors.New("input failed")
	err = Sort(context.Background(), valuesIterator([]int64{2, 1}, 1, inputErr), func(int64) error { return nil }, Config[int64]{
		TempDir: t.TempDir(), BufferSize: 64, Codec: &int64Codec{},
	})
	if !errors.Is(err, cleanupErr) || !errors.Is(err, inputErr) {
		t.Fatalf("joined error = %v, want input and cleanup errors", err)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	validIterator := valuesIterator([]int64(nil), 0, nil)
	validOutput := func(int64) error { return nil }
	for _, test := range []struct {
		name string
		cfg  Config[int64]
		in   Iterator[int64]
		out  func(int64) error
		want error
	}{
		{name: "nilIterator", cfg: Config[int64]{Codec: &int64Codec{}}, out: validOutput, want: ErrNilIterator},
		{name: "nilOutput", cfg: Config[int64]{Codec: &int64Codec{}}, in: validIterator, want: ErrNilOutput},
		{name: "nilCodec", cfg: Config[int64]{}, in: validIterator, out: validOutput, want: ErrNilCodec},
		{name: "negativeRunRecords", cfg: Config[int64]{Codec: &int64Codec{}, RunRecords: -1}, in: validIterator, out: validOutput, want: ErrInvalidRunRecords},
		{name: "fanIn", cfg: Config[int64]{Codec: &int64Codec{}, MergeFanIn: 1}, in: validIterator, out: validOutput, want: ErrInvalidMergeFanIn},
		{name: "negativeBuffer", cfg: Config[int64]{Codec: &int64Codec{}, BufferSize: -1}, in: validIterator, out: validOutput, want: ErrInvalidBufferSize},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := Sort(context.Background(), test.in, test.out, test.cfg); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
	if err := SortFunc(context.Background(), validIterator, validOutput, Config[int64]{Codec: &int64Codec{}}); !errors.Is(err, ErrNilCompare) {
		t.Fatalf("nil comparison error = %v", err)
	}
}

func TestMeasuredMemoryIsIndependentOfInputSize(t *testing.T) {
	measure := func(n int) uint64 {
		runtime.GC()
		var peak atomic.Uint64
		stop := make(chan struct{})
		var sampler sync.WaitGroup
		sampler.Add(1)
		go func() {
			defer sampler.Done()
			ticker := time.NewTicker(100 * time.Microsecond)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					var stats runtime.MemStats
					runtime.ReadMemStats(&stats)
					for {
						old := peak.Load()
						if stats.HeapAlloc <= old || peak.CompareAndSwap(old, stats.HeapAlloc) {
							break
						}
					}
				}
			}
		}()
		i := 0
		input := IteratorFunc[int64](func() (int64, bool, error) {
			if i == n {
				return 0, true, nil
			}
			value := int64((i*7919 + i/13) % 104729)
			i++
			return value, false, nil
		})
		err := Sort(context.Background(), input, func(int64) error { return nil }, Config[int64]{
			TempDir: t.TempDir(), RunRecords: 64, MergeFanIn: 4, BufferSize: 4096, Codec: &int64Codec{},
		})
		close(stop)
		sampler.Wait()
		if err != nil {
			t.Fatal(err)
		}
		return peak.Load()
	}

	small := measure(2048)
	large := measure(32768)
	const allowance = 16 << 20
	t.Logf("sampled peak HeapAlloc: 2,048 records = %d bytes; 32,768 records = %d bytes", small, large)
	if large > small+allowance {
		t.Fatalf("peak heap grew by %d bytes when input grew 16x; allowance is %d", large-small, allowance)
	}
}

func BenchmarkSort(b *testing.B) {
	for _, n := range []int{1000, 100000} {
		for _, shape := range []string{"random", "sorted", "reverse"} {
			b.Run(fmt.Sprintf("n=%d/%s", n, shape), func(b *testing.B) {
				values := generatedValues(n)
				switch shape {
				case "sorted":
					slices.Sort(values)
				case "reverse":
					slices.Sort(values)
					slices.Reverse(values)
				}
				b.SetBytes(int64(n * 8))
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					output := 0
					err := Sort(context.Background(), valuesIterator(values, 0, nil), func(int64) error {
						output++
						return nil
					}, Config[int64]{
						TempDir: b.TempDir(), RunRecords: 1024, MergeFanIn: 8, BufferSize: 32 * 1024, Codec: &int64Codec{},
					})
					if err != nil {
						b.Fatal(err)
					}
					if output != n {
						b.Fatalf("output count = %d", output)
					}
				}
			})
		}
	}
}

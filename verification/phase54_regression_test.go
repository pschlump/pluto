package verification

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math/rand"
	"os"
	"slices"
	"testing"

	"github.com/pschlump/pluto/external_sort"
)

type phase54Record struct {
	key    int64
	serial int
}

type phase54Codec struct{}

func (phase54Codec) Encode(w io.Writer, value phase54Record) error {
	var data [16]byte
	binary.LittleEndian.PutUint64(data[:8], uint64(value.key))
	binary.LittleEndian.PutUint64(data[8:], uint64(value.serial))
	_, err := w.Write(data[:])
	return err
}

func (phase54Codec) Decode(r io.Reader) (phase54Record, error) {
	var data [16]byte
	if _, err := io.ReadFull(r, data[:]); err != nil {
		return phase54Record{}, err
	}
	return phase54Record{
		key:    int64(binary.LittleEndian.Uint64(data[:8])),
		serial: int(binary.LittleEndian.Uint64(data[8:])),
	}, nil
}

func phase54Compare(a, b phase54Record) int {
	switch {
	case a.key < b.key:
		return -1
	case a.key > b.key:
		return 1
	default:
		return 0
	}
}

func phase54Iterator(values []phase54Record) external_sort.IteratorFunc[phase54Record] {
	position := 0
	return func() (phase54Record, bool, error) {
		if position == len(values) {
			return phase54Record{}, true, nil
		}
		value := values[position]
		position++
		return value, false, nil
	}
}

func phase54AssertClean(t *testing.T, parent string) {
	t.Helper()
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("temporary workspace remains: %v", entries)
	}
}

func TestPhase54ExternalSortRegression(t *testing.T) {
	rng := rand.New(rand.NewSource(54))
	for trial := 0; trial < 100; trial++ {
		n := rng.Intn(350)
		values := make([]phase54Record, n)
		for i := range values {
			values[i] = phase54Record{key: int64(rng.Intn(19) - 9), serial: i}
		}
		want := slices.Clone(values)
		slices.SortStableFunc(want, phase54Compare)
		parent := t.TempDir()
		got := make([]phase54Record, 0, n)
		err := external_sort.SortFunc(context.Background(), phase54Iterator(values), func(value phase54Record) error {
			got = append(got, value)
			return nil
		}, external_sort.Config[phase54Record]{
			TempDir: parent, RunRecords: 1 + rng.Intn(19), MergeFanIn: 2 + rng.Intn(7),
			BufferSize: 32 + rng.Intn(97), Codec: phase54Codec{},
			Compare: func(a, b phase54Record) (int, error) { return phase54Compare(a, b), nil },
		})
		if err != nil {
			t.Fatalf("trial %d: %v", trial, err)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("trial %d with %d records: unstable or incorrect output", trial, n)
		}
		phase54AssertClean(t, parent)
	}
}

func TestPhase54FailureAndCancellationCleanup(t *testing.T) {
	values := make([]phase54Record, 80)
	for i := range values {
		values[i] = phase54Record{key: int64(i % 7), serial: i}
	}
	config := func(parent string) external_sort.Config[phase54Record] {
		return external_sort.Config[phase54Record]{
			TempDir: parent, RunRecords: 5, MergeFanIn: 3, BufferSize: 32,
			Codec: phase54Codec{}, Compare: func(a, b phase54Record) (int, error) {
				return phase54Compare(a, b), nil
			},
		}
	}

	t.Run("output error", func(t *testing.T) {
		parent := t.TempDir()
		outputErr := errors.New("phase54 output failure")
		err := external_sort.SortFunc(context.Background(), phase54Iterator(values), func(phase54Record) error {
			return outputErr
		}, config(parent))
		if !errors.Is(err, outputErr) {
			t.Fatalf("got %v, want output error", err)
		}
		phase54AssertClean(t, parent)
	})

	t.Run("cancellation", func(t *testing.T) {
		parent := t.TempDir()
		ctx, cancel := context.WithCancel(context.Background())
		position := 0
		input := external_sort.IteratorFunc[phase54Record](func() (phase54Record, bool, error) {
			if position == 23 {
				cancel()
			}
			if position == len(values) {
				return phase54Record{}, true, nil
			}
			value := values[position]
			position++
			return value, false, nil
		})
		err := external_sort.SortFunc(ctx, input, func(phase54Record) error { return nil }, config(parent))
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context cancellation", err)
		}
		phase54AssertClean(t, parent)
	})
}

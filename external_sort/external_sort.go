/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package external_sort stably sorts streaming records using bounded in-memory
// runs and temporary-file merges. Callers control record serialization and can
// bound the records per run, merge fan-in, and I/O buffer size independently of
// the total input size.
package external_sort

import (
	"bufio"
	"cmp"
	"container/heap"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

const (
	DefaultRunRecords = 64 * 1024
	DefaultMergeFanIn = 64
	DefaultBufferSize = 256 * 1024
)

var (
	ErrInvalidRunRecords = errors.New("external_sort: RunRecords must be positive")
	ErrInvalidMergeFanIn = errors.New("external_sort: MergeFanIn must be at least 2")
	ErrInvalidBufferSize = errors.New("external_sort: BufferSize must be positive")
	ErrNilIterator       = errors.New("external_sort: nil record iterator")
	ErrNilOutput         = errors.New("external_sort: nil output function")
	ErrNilCodec          = errors.New("external_sort: nil codec")
	ErrNilCompare        = errors.New("external_sort: nil comparison function")
)

// Iterator returns records one at a time. Next returns done=true at the end of
// input. A non-nil error aborts the sort; the value is ignored when done or err
// is set.
type Iterator[T any] interface {
	Next() (value T, done bool, err error)
}

// IteratorFunc adapts a function to Iterator.
type IteratorFunc[T any] func() (value T, done bool, err error)

func (f IteratorFunc[T]) Next() (T, bool, error) { return f() }

// Codec supplies a self-delimiting representation for records in run files.
// Decode must return an error for malformed or truncated records. Each decoder
// is used sequentially, and codecs do not need to be safe for concurrent use.
type Codec[T any] interface {
	Encode(w io.Writer, value T) error
	Decode(r io.Reader) (T, error)
}

// CompareFunc returns a negative value when a < b, zero when a and b are equal,
// and a positive value when a > b. An error aborts the sort.
type CompareFunc[T any] func(a, b T) (int, error)

// Config controls storage, memory, serialization, and ordering. Zero numeric
// fields select defaults. TempDir is the parent for a private temporary
// workspace; the workspace is removed on every return. The parent itself is
// never removed.
type Config[T any] struct {
	TempDir    string
	RunRecords int
	MergeFanIn int
	BufferSize int
	Codec      Codec[T]
	Compare    CompareFunc[T]
}

// Sort stably sorts naturally ordered records from input and sends them to
// output in order. The output callback may be called before a later error is
// discovered. Cancellation, input, codec, comparison, output, file, and cleanup
// errors are returned and remain available through errors.Is.
//
// At most RunRecords values are sorted in memory at once. Merging retains one
// value per open run and opens at most MergeFanIn input files (plus one output
// file for an intermediate merge). Records referenced by a caller's iterator or
// output callback are outside these bounds.
func Sort[T cmp.Ordered](ctx context.Context, input Iterator[T], output func(T) error, cfg Config[T]) error {
	cfg.Compare = func(a, b T) (int, error) { return cmp.Compare(a, b), nil }
	return sort(ctx, input, output, cfg)
}

// SortFunc is Sort with a caller-supplied, error-returning comparison function.
// Equal records retain their original input order.
func SortFunc[T any](ctx context.Context, input Iterator[T], output func(T) error, cfg Config[T]) error {
	return sort(ctx, input, output, cfg)
}

type run struct {
	path  string
	count int
}

var removeAll = os.RemoveAll

func sort[T any](ctx context.Context, input Iterator[T], output func(T) error, cfg Config[T]) (err error) {
	if input == nil {
		return ErrNilIterator
	}
	if output == nil {
		return ErrNilOutput
	}
	if cfg.Codec == nil {
		return ErrNilCodec
	}
	if cfg.Compare == nil {
		return ErrNilCompare
	}
	if cfg.RunRecords == 0 {
		cfg.RunRecords = DefaultRunRecords
	}
	if cfg.RunRecords < 0 {
		return ErrInvalidRunRecords
	}
	if cfg.MergeFanIn == 0 {
		cfg.MergeFanIn = DefaultMergeFanIn
	}
	if cfg.MergeFanIn < 2 {
		return ErrInvalidMergeFanIn
	}
	if cfg.BufferSize == 0 {
		cfg.BufferSize = DefaultBufferSize
	}
	if cfg.BufferSize < 0 {
		return ErrInvalidBufferSize
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	workspace, err := os.MkdirTemp(cfg.TempDir, "pluto-external-sort-")
	if err != nil {
		return fmt.Errorf("external_sort: create temporary workspace: %w", err)
	}
	defer func() {
		if cleanupErr := removeAll(workspace); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("external_sort: clean temporary workspace: %w", cleanupErr))
		}
	}()

	runs := make([]run, 0)
	buffer := make([]T, 0, cfg.RunRecords)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		value, done, nextErr := input.Next()
		if nextErr != nil {
			return fmt.Errorf("external_sort: read input: %w", nextErr)
		}
		if done {
			break
		}
		buffer = append(buffer, value)
		if len(buffer) == cfg.RunRecords {
			path := filepath.Join(workspace, fmt.Sprintf("run-%08d.tmp", len(runs)))
			if err := makeRun(ctx, path, buffer, cfg); err != nil {
				return err
			}
			runs = append(runs, run{path: path, count: len(buffer)})
			clear(buffer)
			buffer = buffer[:0]
		}
	}
	if len(buffer) > 0 || len(runs) == 0 {
		path := filepath.Join(workspace, fmt.Sprintf("run-%08d.tmp", len(runs)))
		if err := makeRun(ctx, path, buffer, cfg); err != nil {
			return err
		}
		runs = append(runs, run{path: path, count: len(buffer)})
	}

	nextRunID := len(runs)
	for len(runs) > cfg.MergeFanIn {
		next := make([]run, 0, (len(runs)+cfg.MergeFanIn-1)/cfg.MergeFanIn)
		for first := 0; first < len(runs); first += cfg.MergeFanIn {
			if err := ctx.Err(); err != nil {
				return err
			}
			last := min(first+cfg.MergeFanIn, len(runs))
			group := runs[first:last]
			path := filepath.Join(workspace, fmt.Sprintf("run-%08d.tmp", nextRunID))
			nextRunID++
			count := 0
			for _, r := range group {
				count += r.count
			}
			if err := mergeToFile(ctx, path, group, cfg); err != nil {
				return err
			}
			next = append(next, run{path: path, count: count})
		}
		runs = next
	}
	if err := mergeToOutput(ctx, runs, output, cfg); err != nil {
		return err
	}
	return nil
}

func makeRun[T any](ctx context.Context, path string, values []T, cfg Config[T]) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var compareErr error
	slices.SortStableFunc(values, func(a, b T) int {
		if compareErr != nil {
			return 0
		}
		var order int
		order, compareErr = cfg.Compare(a, b)
		return order
	})
	if compareErr != nil {
		return fmt.Errorf("external_sort: compare records: %w", compareErr)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("external_sort: create run %s: %w", path, err)
	}
	writer := bufio.NewWriterSize(file, cfg.BufferSize)
	for i := range values {
		if err := cfg.Codec.Encode(writer, values[i]); err != nil {
			return errors.Join(fmt.Errorf("external_sort: encode run %s: %w", path, err), file.Close())
		}
	}
	if err := writer.Flush(); err != nil {
		return errors.Join(fmt.Errorf("external_sort: flush run %s: %w", path, err), file.Close())
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("external_sort: close run %s: %w", path, err)
	}
	return nil
}

type runReader[T any] struct {
	file      *os.File
	reader    *bufio.Reader
	remaining int
	order     int
	value     T
}

type mergeHeap[T any] struct {
	items      []*runReader[T]
	compare    CompareFunc[T]
	compareErr error
}

func (h *mergeHeap[T]) Len() int { return len(h.items) }
func (h *mergeHeap[T]) Less(i, j int) bool {
	if h.compareErr == nil {
		var order int
		order, h.compareErr = h.compare(h.items[i].value, h.items[j].value)
		if order != 0 {
			return order < 0
		}
	}
	return h.items[i].order < h.items[j].order
}
func (h *mergeHeap[T]) Swap(i, j int)  { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *mergeHeap[T]) Push(value any) { h.items = append(h.items, value.(*runReader[T])) }
func (h *mergeHeap[T]) Pop() any {
	last := len(h.items) - 1
	value := h.items[last]
	h.items[last] = nil
	h.items = h.items[:last]
	return value
}

func openRuns[T any](runs []run, cfg Config[T]) (_ []*runReader[T], err error) {
	readers := make([]*runReader[T], 0, len(runs))
	defer func() {
		if err != nil {
			for _, r := range readers {
				err = errors.Join(err, r.file.Close())
			}
		}
	}()
	for i, r := range runs {
		file, openErr := os.Open(r.path)
		if openErr != nil {
			return nil, fmt.Errorf("external_sort: open run %s: %w", r.path, openErr)
		}
		reader := &runReader[T]{
			file:      file,
			reader:    bufio.NewReaderSize(file, cfg.BufferSize),
			remaining: r.count,
			order:     i,
		}
		readers = append(readers, reader)
		if reader.remaining > 0 {
			if decodeErr := reader.decode(cfg.Codec); decodeErr != nil {
				return nil, decodeErr
			}
		}
	}
	return readers, nil
}

func (r *runReader[T]) decode(codec Codec[T]) error {
	value, err := codec.Decode(r.reader)
	if err != nil {
		return fmt.Errorf("external_sort: decode run %s: %w", r.file.Name(), err)
	}
	r.value = value
	r.remaining--
	return nil
}

func mergeToFile[T any](ctx context.Context, path string, runs []run, cfg Config[T]) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("external_sort: create merge %s: %w", path, err)
	}
	writer := bufio.NewWriterSize(file, cfg.BufferSize)
	emit := func(value T) error { return cfg.Codec.Encode(writer, value) }
	mergeErr := merge(ctx, runs, cfg, emit)
	if mergeErr != nil {
		return errors.Join(mergeErr, file.Close())
	}
	if err := writer.Flush(); err != nil {
		return errors.Join(fmt.Errorf("external_sort: flush merge %s: %w", path, err), file.Close())
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("external_sort: close merge %s: %w", path, err)
	}
	return nil
}

func mergeToOutput[T any](ctx context.Context, runs []run, output func(T) error, cfg Config[T]) error {
	return merge(ctx, runs, cfg, func(value T) error {
		if err := output(value); err != nil {
			return fmt.Errorf("external_sort: write output: %w", err)
		}
		return nil
	})
}

func merge[T any](ctx context.Context, runs []run, cfg Config[T], emit func(T) error) (err error) {
	readers, err := openRuns(runs, cfg)
	if err != nil {
		return err
	}
	defer func() {
		for _, reader := range readers {
			if closeErr := reader.file.Close(); closeErr != nil {
				err = errors.Join(err, fmt.Errorf("external_sort: close run %s: %w", reader.file.Name(), closeErr))
			}
		}
	}()

	queue := &mergeHeap[T]{compare: cfg.Compare}
	for i, reader := range readers {
		if runs[i].count > 0 {
			queue.items = append(queue.items, reader)
		}
	}
	heap.Init(queue)
	if queue.compareErr != nil {
		return fmt.Errorf("external_sort: compare records: %w", queue.compareErr)
	}
	for queue.Len() > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		current := queue.items[0]
		if err := emit(current.value); err != nil {
			return err
		}
		if current.remaining > 0 {
			if err := current.decode(cfg.Codec); err != nil {
				return err
			}
			heap.Fix(queue, 0)
		} else {
			heap.Pop(queue)
		}
		if queue.compareErr != nil {
			return fmt.Errorf("external_sort: compare records: %w", queue.compareErr)
		}
	}
	return nil
}

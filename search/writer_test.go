/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func liveDocument(id, body string) Document[string] {
	return Document[string]{ID: id, Fields: []Field{
		Text("body", body, true), Keyword("category", "test", true), Vector("v", []float64{1, 0}, true),
	}}
}

func TestWriterRefreshAndSnapshotIsolation(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	if hits, err := searcher.Search(MatchAll(), 10); err != nil || len(hits) != 0 {
		t.Fatalf("initial hits = %v, %v", hits, err)
	}
	input := liveDocument("one", "first version")
	if _, err := writer.Add(input); err != nil {
		t.Fatal(err)
	}
	input.Fields[2].Vector[0] = 99
	if hits, err := searcher.Search(Match("body", "first"), 10); err != nil || len(hits) != 0 {
		t.Fatalf("unrefreshed hits = %v, %v", hits, err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	old := searcher.Index()
	if hits, err := searcher.Search(Match("body", "first"), 10); err != nil || len(hits) != 1 {
		t.Fatalf("refreshed hits = %v, %v", hits, err)
	}
	vectors, err := searcher.VectorSearch("v", []float64{1, 0}, 1, 0)
	if err != nil || len(vectors) != 1 || vectors[0].Distance != 0 {
		t.Fatalf("defensive vector copy = %v, %v", vectors, err)
	}
	if _, err := writer.Add(liveDocument("one", "duplicate")); !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := writer.Update(liveDocument("one", "second version")); err != nil {
		t.Fatal(err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	if hits, _ := old.Search(Match("body", "first"), 10); len(hits) != 1 {
		t.Fatalf("captured old snapshot changed: %v", hits)
	}
	if hits, _ := searcher.Search(Match("body", "second"), 10); len(hits) != 1 {
		t.Fatalf("updated document not found: %v", hits)
	}
	deleted, sequence, err := writer.Delete("one")
	if err != nil || !deleted || sequence != 3 {
		t.Fatalf("Delete = %v, %d, %v", deleted, sequence, err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	if hits, _ := searcher.Search(MatchAll(), 10); len(hits) != 0 {
		t.Fatalf("deleted document remains: %v", hits)
	}
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := searcher.Refresh(); !errors.Is(err, ErrWriterClosed) {
		t.Fatalf("refresh after close = %v", err)
	}
	if hits, err := searcher.Search(MatchAll(), 10); err != nil || len(hits) != 0 {
		t.Fatalf("search after close = %v, %v", hits, err)
	}
}

func TestAppendRefreshMatchesRebuildAndPreservesSnapshot(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	documents := []Document[string]{
		liveDocument("one", "embedded search first"), liveDocument("two", "embedded retrieval second"),
		liveDocument("three", "search storage third"),
	}
	for _, document := range documents {
		if _, err := writer.Add(document); err != nil {
			t.Fatal(err)
		}
	}
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	old := searcher.Index()
	oldHits, err := old.Search(Term("body", "search"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("four", "embedded search fourth")); err != nil {
		t.Fatal(err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	current := searcher.Index()
	if current.fields["body"].scoreCache == nil {
		t.Fatal("append refresh did not retain lazy score state")
	}
	rebuilt, err := New(writer.documentsInOrder(), writer.config)
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []Query{
		Term("body", "search"), Match("body", "embedded search"), Phrase("body", "embedded search"),
		Boolean(MustClause(Term("body", "search")), FilterClause(Term("category", "test"))),
	} {
		got, err := current.Search(query, 10)
		if err != nil {
			t.Fatal(err)
		}
		want, err := rebuilt.Search(query, 10)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("query %#v: append hits = %#v, rebuilt = %#v, %v", query, got, want, err)
		}
	}
	gotOld, err := old.Search(Term("body", "search"), 10)
	if err != nil || !slices.Equal(gotOld, oldHits) {
		t.Fatalf("old snapshot changed: got %#v, want %#v, %v", gotOld, oldHits, err)
	}
	if _, err := writer.Update(liveDocument("two", "updated search second")); err != nil {
		t.Fatal(err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	rebuilt, err = New(writer.documentsInOrder(), writer.config)
	if err != nil {
		t.Fatal(err)
	}
	got, err := searcher.Search(Match("body", "updated search"), 10)
	want, wantErr := rebuilt.Search(Match("body", "updated search"), 10)
	if err != nil || wantErr != nil || !slices.Equal(got, want) {
		t.Fatalf("general merge after append = %#v, want %#v; %v, %v", got, want, err, wantErr)
	}
}

func TestDurableCommitReopenAndUncommittedDiscard(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("one", "durable search")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if writer.base.fields["body"].scoreCache == nil {
		t.Fatal("reopen did not use the indexed snapshot")
	}
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	if hits, err := searcher.Search(Match("body", "durable"), 10); err != nil || len(hits) != 1 {
		t.Fatalf("recovered hits = %v, %v", hits, err)
	}
	if _, err := writer.Add(liveDocument("uncommitted", "discard me")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err = NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	if hits, _ := searcher.Search(MatchAll(), 10); len(hits) != 1 {
		t.Fatalf("uncommitted document recovered: %v", hits)
	}
	if writer.SequenceNumber() != 2 {
		t.Fatalf("sequence = %d, want 2 to avoid WAL reuse", writer.SequenceNumber())
	}
	if _, err := writer.Add(liveDocument("two", "committed later")); err != nil {
		t.Fatal(err)
	}
	// Simulate a commit marker reaching stable storage before its snapshot.
	writer.mu.Lock()
	var commit binaryEncoder
	commit.WriteByte(walCommit)
	commit.uvarint(writer.sequence)
	commit.uvarint(writer.walBase)
	err = writeWALFrame(writer.wal, commit.Bytes())
	if err == nil {
		err = writer.wal.Sync()
	}
	writer.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err = NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := searcher.Search(MatchAll(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sortedStringHits(hits), []string{"one", "two"}; !slices.Equal(got, want) {
		t.Fatalf("WAL recovery = %v, want %v", got, want)
	}
}

func TestCommitDoesNotRecoverAbandonedPriorSession(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("abandoned", "never commit")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("current", "committed")); err != nil {
		t.Fatal(err)
	}
	writer.mu.Lock()
	var commit binaryEncoder
	commit.WriteByte(walCommit)
	commit.uvarint(writer.sequence)
	commit.uvarint(writer.walBase)
	err = writeWALFrame(writer.wal, commit.Bytes())
	if err == nil {
		err = writer.wal.Sync()
	}
	writer.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()

	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	hits, _ := searcher.Search(MatchAll(), 10)
	if got, want := sortedStringHits(hits), []string{"current"}; !slices.Equal(got, want) {
		t.Fatalf("recovery = %v, want %v", got, want)
	}
}

func TestIndexedSnapshotMatchesCommittedIndex(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	for number := range 12 {
		document := Document[string]{ID: fmt.Sprintf("doc-%d", number), Fields: []Field{
			Text("body", fmt.Sprintf("embedded search document %d", number), true),
			Keyword("category", fmt.Sprintf("cat-%d", number%2), true),
			Float64("number", float64(number), true),
			Vector("embedding", []float64{float64(number), float64(number % 3)}, true),
		}}
		if _, err := writer.Add(document); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	encoded, err := encodeSearchIndex(writer.base, len(writer.documents))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeSearchIndex(writer.documentsInOrder(), writer.config, encoded); err != nil {
		t.Fatalf("direct indexed snapshot round trip: %v", err)
	}
	queries := []Query{
		Term("body", "search"), Phrase("body", "embedded search"), NumberRange("number", 3, 8, true, true),
		Boolean(MustClause(Term("body", "search")), FilterClause(Term("category", "cat-0"))),
	}
	type queryResult struct {
		hits []Hit[string]
	}
	expected := make([]queryResult, len(queries))
	for position, query := range queries {
		expected[position].hits, err = writer.base.Search(query, 20)
		if err != nil {
			t.Fatal(err)
		}
	}
	expectedVectors, err := writer.base.VectorSearch("embedding", []float64{5, 2}, 5, 12)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if writer.base.fields["body"].scoreCache == nil {
		t.Fatal("reopen rebuilt rather than restored the indexed snapshot")
	}
	for position, query := range queries {
		got, err := writer.base.Search(query, 20)
		if err != nil || !slices.Equal(got, expected[position].hits) {
			t.Fatalf("restored query %#v = %#v, %v; want %#v", query, got, err, expected[position].hits)
		}
	}
	vectors, err := writer.base.VectorSearch("embedding", []float64{5, 2}, 5, 12)
	if err != nil || !slices.Equal(vectors, expectedVectors) {
		t.Fatalf("restored vectors = %#v, %v; want %#v", vectors, err, expectedVectors)
	}
	if _, err := writer.Add(liveDocument("new", "new searchable document")); err != nil {
		t.Fatal(err)
	}
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	if hits, err := searcher.Search(Term("body", "searchable"), 10); err != nil || len(hits) != 1 || hits[0].ID != "new" {
		t.Fatalf("add after indexed restore = %#v, %v", hits, err)
	}
}

func TestWriterLockCreateAndValidation(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewWriter(config); !errors.Is(err, ErrWriterLocked) {
		t.Fatalf("second writer error = %v", err)
	}
	if _, err := writer.Add(liveDocument("one", "old")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	config.Mode = Create
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	if count, err := searcher.Count(MatchAll()); err != nil || count != 0 {
		t.Fatalf("Create count = %d, %v", count, err)
	}
	if _, err := NewWriter(WriterConfig[string]{Directory: t.TempDir()}); !errors.Is(err, ErrInvalidCodec) {
		t.Fatalf("codec error = %v", err)
	}
}

func TestCorruptionAndPartialWAL(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	writer.Add(liveDocument("one", "durable"))
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	wal, err := os.OpenFile(filepath.Join(directory, "wal.log"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wal.Write([]byte{20, 0, 0}); err != nil {
		t.Fatal(err)
	}
	wal.Close()
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	writer.Close()

	contents, err := os.ReadFile(filepath.Join(directory, "snapshot.bin"))
	if err != nil {
		t.Fatal(err)
	}
	contents[len(contents)-1] ^= 0xff
	if err := os.WriteFile(filepath.Join(directory, "snapshot.bin"), contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewWriter(config); !errors.Is(err, ErrCorruptIndex) {
		t.Fatalf("snapshot corruption error = %v", err)
	}
}

func TestWALChecksumMismatch(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	writer.Add(liveDocument("one", "durable"))
	writer.Close()
	path := filepath.Join(directory, "wal.log")
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	contents[len(contents)-1] ^= 0xff
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewWriter(config); !errors.Is(err, ErrCorruptIndex) {
		t.Fatalf("WAL corruption error = %v", err)
	}
}

func TestConcurrentWriterAndRefresh(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	errorsSeen := make(chan error, 8)
	for worker := 0; worker < 4; worker++ {
		wait.Add(1)
		go func(worker int) {
			defer wait.Done()
			for iteration := 0; iteration < 25; iteration++ {
				id := fmt.Sprintf("%d-%d", worker, iteration)
				if _, err := writer.Add(liveDocument(id, "concurrent search")); err != nil {
					errorsSeen <- err
					return
				}
			}
		}(worker)
	}
	wait.Add(1)
	go func() {
		defer wait.Done()
		for range 50 {
			if _, err := searcher.Search(MatchAll(), 10); err != nil {
				errorsSeen <- err
				return
			}
			if err := searcher.Refresh(); err != nil {
				errorsSeen <- err
				return
			}
		}
	}()
	wait.Wait()
	close(errorsSeen)
	for err := range errorsSeen {
		t.Error(err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	if count, err := searcher.Count(MatchAll()); err != nil || count != 100 {
		t.Fatalf("final count = %d, %v", count, err)
	}
}

func sortedStringHits(hits []Hit[string]) []string {
	ids := hitIDs(hits)
	slices.Sort(ids)
	return ids
}

func TestSnapshotFailureRecoversFromCommittedWAL(t *testing.T) {
	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("one", "recover after failure")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(directory, "snapshot.bin.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writer.Commit(); err == nil {
		t.Fatal("snapshot failure unexpectedly succeeded")
	}
	writer.Close()
	if err := os.Remove(filepath.Join(directory, "snapshot.bin.tmp")); err != nil {
		t.Fatal(err)
	}
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, err := NewSearcher(writer)
	if err != nil {
		t.Fatal(err)
	}
	if hits, err := searcher.Search(Match("body", "recover"), 10); err != nil || len(hits) != 1 {
		t.Fatalf("recovery after snapshot failure = %v, %v", hits, err)
	}
}

func TestWALFailurePoisonWriter(t *testing.T) {
	codec := StringIDCodec()
	codec.Encode = func(id string) ([]byte, error) {
		if id == "bad" {
			return nil, fmt.Errorf("injected encoding failure")
		}
		return []byte(id), nil
	}
	writer, err := NewWriter(WriterConfig[string]{Directory: t.TempDir(), IDs: codec})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.Add(liveDocument("bad", "failure")); err == nil {
		t.Fatal("injected WAL failure unexpectedly succeeded")
	}
	if _, err := writer.Add(liveDocument("later", "not allowed")); !errors.Is(err, ErrWALFailed) {
		t.Fatalf("later Add error = %v", err)
	}
	if err := writer.Commit(); !errors.Is(err, ErrWALFailed) {
		t.Fatalf("Commit error = %v", err)
	}
}

func TestIncrementalRefreshAndVectorDeletion(t *testing.T) {
	var analyses atomic.Int64
	config := Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{
		"body": {Analyze: func(text string) []string {
			analyses.Add(1)
			return strings.Fields(text)
		}},
	}}
	writer, err := NewWriter(WriterConfig[string]{Config: config})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	writer.Add(liveDocument("one", "one"))
	writer.Add(liveDocument("two", "two"))
	searcher, _ := NewSearcher(writer)
	if analyses.Load() != 2 {
		t.Fatalf("initial analyses = %d", analyses.Load())
	}
	third := liveDocument("three", "three")
	third.Fields[2].Vector = []float64{0.9, 0.1}
	writer.Add(third)
	searcher.Refresh()
	if analyses.Load() != 3 {
		t.Fatalf("incremental analyses = %d, want 3 total", analyses.Load())
	}
	deleted, _, err := writer.Delete("one")
	if err != nil || !deleted {
		t.Fatalf("Delete = %v, %v", deleted, err)
	}
	searcher.Refresh()
	vectors, err := searcher.VectorSearch("v", []float64{1, 0}, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, hit := range vectors {
		if hit.ID == "one" {
			t.Fatalf("deleted vector returned: %v", vectors)
		}
	}
	fourth := liveDocument("three", "updated three")
	fourth.Fields[2].Vector = []float64{-1, 0}
	writer.Update(fourth)
	searcher.Refresh()
	vectors, err = searcher.VectorSearch("v", []float64{-1, 0}, 1, 0)
	if err != nil || len(vectors) != 1 || vectors[0].ID != "three" {
		t.Fatalf("updated vector = %v, %v", vectors, err)
	}
	writer.Add(liveDocument("four", "four"))
	searcher.Refresh()
	if analyses.Load() != 5 {
		t.Fatalf("repeated merge analyses = %d, want 5", analyses.Load())
	}
}

func TestAtomicBatchAndDeleteQuery(t *testing.T) {
	writer, _ := NewWriter(WriterConfig[string]{})
	defer writer.Close()
	writer.Add(liveDocument("one", "keep updated"))
	writer.Add(liveDocument("two", "delete"))
	searcher, _ := NewSearcher(writer)
	sequence, err := writer.ApplyBatch(Batch[string]{
		Add:    []Document[string]{liveDocument("three", "added")},
		Update: []Document[string]{liveDocument("one", "new text")},
		Delete: []string{"two"},
	})
	if err != nil || sequence != 5 {
		t.Fatalf("ApplyBatch = %d, %v", sequence, err)
	}
	searcher.Refresh()
	if hits, _ := searcher.Search(Match("body", "new"), 10); len(hits) != 1 || hits[0].ID != "one" {
		t.Fatalf("batch update = %v", hits)
	}
	before := writer.SequenceNumber()
	if _, err := writer.ApplyBatch(Batch[string]{Add: []Document[string]{liveDocument("four", "rollback"), liveDocument("one", "duplicate")}}); err == nil {
		t.Fatal("duplicate batch succeeded")
	}
	searcher.Refresh()
	if hits, _ := searcher.Search(Match("body", "rollback"), 10); len(hits) != 0 {
		t.Fatalf("failed batch partially applied: %v", hits)
	}
	if writer.SequenceNumber() != before {
		t.Fatalf("failed batch changed sequence from %d to %d", before, writer.SequenceNumber())
	}
	deleted, _, err := writer.DeleteQuery(Match("body", "new added"))
	if err != nil || deleted != 2 {
		t.Fatalf("DeleteQuery = %d, %v", deleted, err)
	}
	searcher.Refresh()
	if count, _ := searcher.Count(MatchAll()); count != 0 {
		t.Fatalf("count after DeleteQuery = %d", count)
	}
}

func TestWriterLimitsAndCompaction(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{MaxPendingDocuments: 1})
	if err != nil {
		t.Fatal(err)
	}
	writer.Add(liveDocument("one", "one"))
	if _, err := writer.Add(liveDocument("two", "two")); !errors.Is(err, ErrResourceLimit) {
		t.Fatalf("pending limit error = %v", err)
	}
	if err := writer.Compact(); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("two", "two")); err != nil {
		t.Fatal(err)
	}
	stats := writer.Stats()
	if stats.Documents != 2 || stats.PendingDocuments != 1 || stats.Segments != 2 {
		t.Fatalf("stats = %#v", stats)
	}
	writer.Close()

	directory := t.TempDir()
	config := WriterConfig[string]{Directory: directory, IDs: StringIDCodec(), MaxWALBytes: int64(len(walMagic)) + 16}
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Add(liveDocument("large", "too large")); !errors.Is(err, ErrResourceLimit) {
		t.Fatalf("WAL limit error = %v", err)
	}
	if _, err := writer.Add(liveDocument("also large", "still too large")); !errors.Is(err, ErrResourceLimit) {
		t.Fatalf("WAL limit poisoned writer: %v", err)
	}
	writer.Close()

	config.MaxWALBytes = 0
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	writer.Add(liveDocument("one", "durable"))
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := writer.Stats().WALBytes; got != int64(len(walMagic)) {
		t.Fatalf("compacted WAL bytes = %d, want %d", got, len(walMagic))
	}
	writer.Close()
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	searcher, _ := NewSearcher(writer)
	if count, _ := searcher.Count(MatchAll()); count != 1 {
		t.Fatalf("compacted reopen count = %d", count)
	}
	writer.Close()
}

func TestSyncModesAndBackgroundCompactor(t *testing.T) {
	for _, mode := range []SyncMode{SyncWrites, SyncNone} {
		config := WriterConfig[string]{Directory: t.TempDir(), IDs: StringIDCodec(), SyncMode: mode}
		writer, err := NewWriter(config)
		if err != nil {
			t.Fatal(err)
		}
		writer.Add(liveDocument("one", "sync mode"))
		if err := writer.Commit(); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		writer, err = NewWriter(config)
		if err != nil {
			t.Fatal(err)
		}
		searcher, _ := NewSearcher(writer)
		if count, _ := searcher.Count(MatchAll()); count != 1 {
			t.Fatalf("mode %d reopen count = %d", mode, count)
		}
		writer.Close()
	}

	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.StartCompactor(time.Millisecond); err != nil {
		t.Fatal(err)
	}
	writer.Add(liveDocument("one", "background"))
	deadline := time.Now().Add(time.Second)
	for writer.Stats().PendingDocuments != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if stats := writer.Stats(); stats.PendingDocuments != 0 {
		t.Fatalf("background pending = %#v", stats)
	}
	if err := writer.MergeError(); err != nil {
		t.Fatal(err)
	}
	writer.Close()
}

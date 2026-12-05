/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestInspectRepairAndObservability(t *testing.T) {
	directory := t.TempDir()
	var events []Event
	var writerForTest *Writer[string]
	var err error
	config := WriterConfig[string]{
		Directory: directory, IDs: StringIDCodec(),
		OnEvent: func(event Event) {
			stats := writerForTest.Stats()
			event.Documents = stats.Documents
			events = append(events, event)
		},
	}
	writerForTest, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writerForTest.Add(liveDocument("one", "inspect repair")); err != nil {
		t.Fatal(err)
	}
	if err := writerForTest.Commit(); err != nil {
		t.Fatal(err)
	}
	searcher, err := NewSearcher(writerForTest)
	if err != nil {
		t.Fatal(err)
	}
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 || events[0].Kind != EventCommit || events[1].Kind != EventRefresh || events[2].Kind != EventRefresh || events[2].Documents != 1 {
		t.Fatalf("events = %#v", events)
	}
	if _, err := InspectIndex(directory, StringIDCodec(), Config{}); !errors.Is(err, ErrWriterLocked) {
		t.Fatalf("active-writer inspect error = %v", err)
	}
	writerForTest.Close()

	wal, err := os.OpenFile(filepath.Join(directory, "wal.log"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wal.Write([]byte{10, 0, 0}); err != nil {
		t.Fatal(err)
	}
	wal.Close()
	report, err := RepairIndex(directory, StringIDCodec(), Config{})
	if err != nil || !report.Valid || report.Stats.Documents != 1 || report.Stats.WALBytes != int64(len(walMagic)) {
		t.Fatalf("repair report = %#v, %v", report, err)
	}
	if _, err := InspectIndex(directory, StringIDCodec(), Config{}); err != nil {
		t.Fatal(err)
	}
}

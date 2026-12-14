/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"os"
	"path/filepath"
)

// IndexReport describes a validated durable index.
type IndexReport struct {
	Stats WriterStats
	Valid bool
}

// InspectIndex opens an index read-only in effect, validates and rebuilds its
// current snapshot, and returns resource statistics. It uses the writer lock and
// therefore reports ErrWriterLocked while an active writer owns the directory.
func InspectIndex[ID comparable](directory string, codec IDCodec[ID], config Config) (IndexReport, error) {
	writer, err := NewWriter(WriterConfig[ID]{Directory: directory, IDs: codec, Config: config, RetainWAL: true})
	if err != nil {
		return IndexReport{}, err
	}
	report := IndexReport{Stats: writer.Stats(), Valid: true}
	if err := writer.Close(); err != nil {
		return IndexReport{}, err
	}
	return report, nil
}

// RepairIndex validates committed state, discards uncommitted trailing WAL data,
// commits a fresh snapshot, rotates the WAL, and removes abandoned temporary files.
// Complete checksum/corruption errors are returned rather than repaired silently.
// The writer lock prevents concurrent writers during repair.
func RepairIndex[ID comparable](directory string, codec IDCodec[ID], config Config) (IndexReport, error) {
	writer, err := NewWriter(WriterConfig[ID]{Directory: directory, IDs: codec, Config: config})
	if err != nil {
		return IndexReport{}, err
	}
	if err := writer.Commit(); err != nil {
		writer.Close()
		return IndexReport{}, err
	}
	for _, name := range []string{"snapshot.bin.tmp", "wal.log.tmp"} {
		if err := os.Remove(filepath.Join(directory, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			writer.Close()
			return IndexReport{}, err
		}
	}
	report := IndexReport{Stats: writer.Stats(), Valid: true}
	if err := writer.Close(); err != nil {
		return IndexReport{}, err
	}
	return report, nil
}

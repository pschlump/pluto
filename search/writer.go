/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrWriterClosed  = errors.New("search: writer is closed")
	ErrWriterLocked  = errors.New("search: index is locked by another writer")
	ErrWALFailed     = errors.New("search: WAL write failed; close and reopen the writer")
	ErrResourceLimit = errors.New("search: writer resource limit exceeded")
	ErrInvalidCodec  = errors.New("search: invalid ID codec")
	ErrCorruptIndex  = errors.New("search: corrupt index")
)

// IDCodec encodes generic document IDs for durable storage. Encode and Decode
// must be deterministic, mutually inverse, and safe for the writer's use.
type IDCodec[ID comparable] struct {
	Encode func(id ID) ([]byte, error)
	Decode func(encoded []byte) (ID, error)
}

// StringIDCodec serializes strings as their bytes.
func StringIDCodec() IDCodec[string] {
	return IDCodec[string]{
		Encode: func(id string) ([]byte, error) { return []byte(id), nil },
		Decode: func(encoded []byte) (string, error) { return string(encoded), nil },
	}
}

// OpenMode controls durable writer creation.
type OpenMode uint8

const (
	CreateOrAppend OpenMode = iota
	Create
)

// SyncMode controls durable fsync behavior.
type SyncMode uint8

const (
	// SyncCommit fsyncs at Commit and is the default.
	SyncCommit SyncMode = iota
	// SyncWrites additionally fsyncs each WAL mutation.
	SyncWrites
	// SyncNone relies on atomic publication without forcing hardware durability.
	SyncNone
)

// WriterConfig configures a live writer. Directory empty selects in-memory-only
// operation. Durable writers require IDCodec. Analysis/scoring Config is supplied
// at every open and is not serialized; callers must use compatible configuration.
// Zero resource limits are unlimited. RetainWAL disables post-snapshot compaction.
// OnEvent is called synchronously after commit/refresh/compact locks are released.
type WriterConfig[ID comparable] struct {
	Directory           string
	IDs                 IDCodec[ID]
	Config              Config
	Mode                OpenMode
	SyncMode            SyncMode
	MaxPendingDocuments int
	MaxWALBytes         int64
	RetainWAL           bool
	OnEvent             func(Event)
}

// EventKind identifies a writer lifecycle operation.
type EventKind string

const (
	EventCommit  EventKind = "commit"
	EventRefresh EventKind = "refresh"
	EventCompact EventKind = "compact"
)

// Event reports one completed writer operation. Duration includes internal work;
// callbacks run synchronously after locks are released.
type Event struct {
	Kind      EventKind
	Time      time.Time
	Duration  time.Duration
	Sequence  uint64
	Documents int
	Err       error
}

type writerDocument[ID comparable] struct {
	document Document[ID]
	order    uint64
}

// Writer is a single-writer, concurrent-mutation index. Add, Update, Delete,
// Commit, and Searcher.Refresh synchronize internally. Mutations are immediately
// WAL-written in durable mode but only Commit makes them durable and recoverable.
type Writer[ID comparable] struct {
	mu             sync.RWMutex
	config         Config
	ids            IDCodec[ID]
	directory      string
	documents      map[ID]writerDocument[ID]
	base           *Index[ID]
	pending        []Document[ID]
	deleted        map[ID]struct{}
	kinds          map[string]FieldKind
	sequence       uint64
	walBase        uint64
	order          uint64
	wal            *os.File
	lock           *os.File
	closed         bool
	walFailed      bool
	syncMode       SyncMode
	maxPending     int
	maxWALBytes    int64
	walBytes       int64
	retainWAL      bool
	mergeStop      chan struct{}
	mergeErr       error
	onEvent        func(Event)
	snapshotIndex  []byte
	snapshotBytes  int
	snapshotGraphs snapshotGraphCache
}

// NewWriter opens an in-memory or durable writer. Create discards existing index
// contents. CreateOrAppend recovers the last snapshot and committed WAL records.
// Durable directories permit only one active writer.
func NewWriter[ID comparable](config WriterConfig[ID]) (*Writer[ID], error) {
	if config.Config.K1 == 0 && config.Config.B == 0 && config.Config.Fields == nil && config.Config.MaxExpansions == 0 {
		config.Config = DefaultConfig()
	}
	if config.Config.MaxExpansions == 0 {
		config.Config.MaxExpansions = 1024
	}
	writer := &Writer[ID]{
		config: config.Config, ids: config.IDs, directory: config.Directory,
		documents: make(map[ID]writerDocument[ID]), deleted: make(map[ID]struct{}), kinds: make(map[string]FieldKind),
		syncMode: config.SyncMode, maxPending: config.MaxPendingDocuments,
		maxWALBytes: config.MaxWALBytes, retainWAL: config.RetainWAL, onEvent: config.OnEvent,
		snapshotGraphs: make(snapshotGraphCache),
	}
	if config.SyncMode > SyncNone || config.MaxPendingDocuments < 0 || config.MaxWALBytes < 0 {
		return nil, fmt.Errorf("%w: invalid writer limits or sync mode", ErrInvalidConfig)
	}
	if config.Directory == "" {
		return writer, nil
	}
	if config.IDs.Encode == nil || config.IDs.Decode == nil {
		return nil, ErrInvalidCodec
	}
	if config.Mode != CreateOrAppend && config.Mode != Create {
		return nil, fmt.Errorf("%w: unknown open mode %d", ErrInvalidConfig, config.Mode)
	}
	if err := os.MkdirAll(config.Directory, 0o755); err != nil {
		return nil, err
	}
	lock, err := lockWriterFile(filepath.Join(config.Directory, "writer.lock"))
	if err != nil {
		return nil, err
	}
	writer.lock = lock
	ok := false
	defer func() {
		if !ok {
			unlockWriterFile(lock)
		}
	}()
	snapshotPath := filepath.Join(config.Directory, "snapshot.bin")
	walPath := filepath.Join(config.Directory, "wal.log")
	if config.Mode == Create {
		if err := os.Remove(snapshotPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err := os.Remove(walPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	} else if err := writer.loadSnapshot(snapshotPath); err != nil {
		return nil, err
	}
	writer.wal, err = os.OpenFile(walPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	defer func() {
		if !ok {
			writer.wal.Close()
		}
	}()
	if config.Mode == Create {
		if err := writer.wal.Truncate(0); err != nil {
			return nil, err
		}
		if _, err := writer.wal.Seek(0, 0); err != nil {
			return nil, err
		}
	}
	if info, err := writer.wal.Stat(); err != nil {
		return nil, err
	} else if info.Size() == 0 {
		if _, err := writer.wal.Write([]byte(walMagic)); err != nil {
			return nil, err
		}
		writer.walBytes = int64(len(walMagic))
	} else {
		writer.walBytes = info.Size()
	}
	if config.Mode != Create {
		if err := writer.replayWAL(); err != nil {
			return nil, err
		}
	}
	documents := writer.documentsInOrder()
	if _, err := New[ID](nil, writer.config); err != nil {
		return nil, err
	}
	if len(writer.snapshotIndex) != 0 {
		writer.base, _ = decodeSearchIndex(documents, writer.config, writer.snapshotIndex)
	}
	if writer.base == nil {
		writer.base, err = New(documents, writer.config)
		if err != nil {
			return nil, err
		}
	}
	ok = true
	return writer, nil
}

// SequenceNumber returns the last assigned mutation sequence. Zero means no
// mutations. Uncommitted sequence numbers may be present but are not recovered.
func (w *Writer[ID]) SequenceNumber() uint64 {
	if w == nil {
		return 0
	}
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.sequence
}

// Add inserts a new document and returns its sequence number. Duplicate IDs and
// invalid or mixed-kind fields return errors. Input fields are copied.
func (w *Writer[ID]) Add(document Document[ID]) (uint64, error) {
	return w.mutate(document, false)
}

// Update inserts or replaces a document and returns its sequence number. An
// updated document receives a new indexing-order position.
func (w *Writer[ID]) Update(document Document[ID]) (uint64, error) {
	return w.mutate(document, true)
}

func (w *Writer[ID]) mutate(document Document[ID], replace bool) (uint64, error) {
	if w == nil {
		return 0, ErrWriterClosed
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.mutateLocked(document, replace)
}

func (w *Writer[ID]) mutateLocked(document Document[ID], replace bool) (uint64, error) {
	if w.closed {
		return 0, ErrWriterClosed
	}
	if w.walFailed {
		return 0, ErrWALFailed
	}
	if _, exists := w.documents[document.ID]; exists && !replace {
		return 0, fmt.Errorf("%w: %v", ErrDuplicateID, document.ID)
	}
	if w.maxPending > 0 && len(w.pending) >= w.maxPending && !w.pendingContains(document.ID) {
		return 0, fmt.Errorf("%w: %d pending documents", ErrResourceLimit, w.maxPending)
	}
	if err := w.validateDocument(document); err != nil {
		return 0, err
	}
	w.sequence++
	w.order++
	if w.wal != nil {
		if err := w.writeDocumentRecord(walAdd, w.sequence, w.order, document); err != nil {
			w.sequence--
			w.order--
			w.walFailed = !errors.Is(err, ErrResourceLimit)
			return 0, err
		}
		if err := w.syncMutation(); err != nil {
			w.sequence--
			w.order--
			w.walFailed = true
			return 0, err
		}
	}
	w.applyDocument(document, w.order)
	w.removePending(document.ID)
	w.pending = append(w.pending, cloneDocument(document))
	w.deleted[document.ID] = struct{}{}
	return w.sequence, nil
}

// Delete removes id. A present deletion returns true and its sequence number.
// Unknown IDs return false and do not write WAL records.
func (w *Writer[ID]) Delete(id ID) (bool, uint64, error) {
	if w == nil {
		return false, 0, ErrWriterClosed
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.deleteLocked(id)
}

func (w *Writer[ID]) deleteLocked(id ID) (bool, uint64, error) {
	if w.closed {
		return false, 0, ErrWriterClosed
	}
	if w.walFailed {
		return false, 0, ErrWALFailed
	}
	if _, exists := w.documents[id]; !exists {
		return false, w.sequence, nil
	}
	w.sequence++
	if w.wal != nil {
		if err := w.writeDeleteRecord(w.sequence, id); err != nil {
			w.sequence--
			w.walFailed = !errors.Is(err, ErrResourceLimit)
			return false, w.sequence, err
		}
		if err := w.syncMutation(); err != nil {
			w.sequence--
			w.walFailed = true
			return false, w.sequence, err
		}
	}
	delete(w.documents, id)
	w.removePending(id)
	w.deleted[id] = struct{}{}
	return true, w.sequence, nil
}

// Batch is an atomic mutation group. Add then Update then Delete are applied under
// one writer lock and become visible/durable together at Refresh/Commit.
type Batch[ID comparable] struct {
	Add    []Document[ID]
	Update []Document[ID]
	Delete []ID
}

// ApplyBatch applies an atomic mutation group. On error, in-memory state is
// restored. A partial WAL write poisons the writer and cannot be committed.
func (w *Writer[ID]) ApplyBatch(batch Batch[ID]) (uint64, error) {
	if w == nil {
		return 0, ErrWriterClosed
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.applyBatchLocked(batch)
}

func (w *Writer[ID]) applyBatchLocked(batch Batch[ID]) (uint64, error) {
	documents := maps.Clone(w.documents)
	pending := slices.Clone(w.pending)
	deleted := maps.Clone(w.deleted)
	kinds := maps.Clone(w.kinds)
	sequence, order := w.sequence, w.order
	rollback := func() {
		w.documents, w.pending, w.deleted = documents, pending, deleted
		w.kinds = kinds
		w.sequence, w.order = sequence, order
	}
	for _, document := range batch.Add {
		if _, err := w.mutateLocked(document, false); err != nil {
			rollback()
			return w.sequence, err
		}
	}
	for _, document := range batch.Update {
		if _, err := w.mutateLocked(document, true); err != nil {
			rollback()
			return w.sequence, err
		}
	}
	for _, id := range batch.Delete {
		if _, _, err := w.deleteLocked(id); err != nil {
			rollback()
			return w.sequence, err
		}
	}
	return w.sequence, nil
}

// DeleteQuery evaluates query against the current index and deletes every hit as
// one atomic group. Evaluation and deletion hold the writer lock.
func (w *Writer[ID]) DeleteQuery(query Query) (int, uint64, error) {
	if w == nil {
		return 0, 0, ErrWriterClosed
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, w.sequence, ErrWriterClosed
	}
	index, err := w.compactLocked()
	if err != nil {
		return 0, w.sequence, err
	}
	hits, err := index.Search(query, index.Len())
	if err != nil {
		return 0, w.sequence, err
	}
	batch := Batch[ID]{Delete: make([]ID, len(hits))}
	for position, hit := range hits {
		batch.Delete[position] = hit.ID
	}
	sequence, err := w.applyBatchLocked(batch)
	return len(hits), sequence, err
}

// WriterStats reports current logical and storage resource usage.
type WriterStats struct {
	Documents        int
	PendingDocuments int
	Tombstones       int
	Segments         int
	Sequence         uint64
	WALBytes         int64
	SnapshotBytes    int64
}

// Stats returns a consistent writer resource snapshot.
func (w *Writer[ID]) Stats() WriterStats {
	if w == nil {
		return WriterStats{}
	}
	w.mu.RLock()
	defer w.mu.RUnlock()
	stats := WriterStats{
		Documents: len(w.documents), PendingDocuments: len(w.pending),
		Tombstones: len(w.deleted), Sequence: w.sequence, WALBytes: w.walBytes,
	}
	if w.base != nil && w.base.Len() != 0 {
		stats.Segments++
	}
	if len(w.pending) != 0 {
		stats.Segments++
	}
	if w.directory != "" {
		if info, err := os.Stat(filepath.Join(w.directory, "snapshot.bin")); err == nil {
			stats.SnapshotBytes = info.Size()
		}
	}
	return stats
}

func (w *Writer[ID]) syncMutation() error {
	if w.syncMode == SyncWrites {
		return w.wal.Sync()
	}
	return nil
}

func (w *Writer[ID]) emit(kind EventKind, started time.Time, sequence uint64, documents int, err error) {
	if w.onEvent != nil {
		w.onEvent(Event{Kind: kind, Time: time.Now(), Duration: time.Since(started), Sequence: sequence, Documents: documents, Err: err})
	}
}

// Commit fsyncs a WAL commit marker, then writes and atomically renames a
// checksummed snapshot. A snapshot failure leaves the committed WAL available for
// recovery or a later retry. In-memory Commit is a no-op.
func (w *Writer[ID]) Commit() error {
	if w == nil {
		return ErrWriterClosed
	}
	started := time.Now()
	w.mu.Lock()
	var err error
	switch {
	case w.closed:
		err = ErrWriterClosed
	case w.walFailed:
		err = ErrWALFailed
	case w.wal == nil:
		err = nil
	default:
		err = w.commitLocked()
	}
	sequence, documents := w.sequence, len(w.documents)
	w.mu.Unlock()
	w.emit(EventCommit, started, sequence, documents, err)
	return err
}

// Close releases writer resources without committing. Existing Searcher snapshots
// remain usable. Uncommitted WAL operations are ignored on reopen.
func (w *Writer[ID]) Close() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	if w.mergeStop != nil {
		close(w.mergeStop)
	}
	var err error
	if w.wal != nil {
		err = w.wal.Close()
	}
	if w.lock != nil {
		unlockErr := unlockWriterFile(w.lock)
		if err == nil {
			err = unlockErr
		}
	}
	return err
}

func (w *Writer[ID]) validateDocument(document Document[ID]) error {
	for _, field := range document.Fields {
		if err := validateField(field); err != nil {
			return err
		}
		if previous, exists := w.kinds[field.Name]; exists && !compatibleFieldKinds(previous, field.Kind) {
			return fmt.Errorf("%w: field %q changes kind", ErrInvalidField, field.Name)
		}
	}
	return nil
}

func (w *Writer[ID]) applyDocument(document Document[ID], order uint64) {
	document = cloneDocument(document)
	for _, field := range document.Fields {
		w.kinds[field.Name] = field.Kind
	}
	w.documents[document.ID] = writerDocument[ID]{document: document, order: order}
}

func (w *Writer[ID]) pendingContains(id ID) bool {
	for _, document := range w.pending {
		if document.ID == id {
			return true
		}
	}
	return false
}

func (w *Writer[ID]) removePending(id ID) {
	for position, document := range w.pending {
		if document.ID == id {
			w.pending = append(w.pending[:position], w.pending[position+1:]...)
			return
		}
	}
}

func (w *Writer[ID]) compactLocked() (*Index[ID], error) {
	if len(w.pending) == 0 && len(w.deleted) == 0 && w.base != nil {
		return w.base, nil
	}
	var pending *Index[ID]
	var err error
	if len(w.pending) != 0 {
		pending, err = New(w.pending, w.config)
		if err != nil {
			return nil, err
		}
	}
	merged, err := mergeIndexes(w.config,
		indexSegment[ID]{index: w.base, deleted: w.deleted},
		indexSegment[ID]{index: pending},
	)
	if err != nil {
		return nil, err
	}
	w.base = merged
	w.pending = nil
	w.deleted = make(map[ID]struct{})
	return merged, nil
}

func (w *Writer[ID]) documentsInOrder() []Document[ID] {
	entries := make([]writerDocument[ID], 0, len(w.documents))
	for _, entry := range w.documents {
		entries = append(entries, entry)
	}
	slices.SortStableFunc(entries, func(a, b writerDocument[ID]) int {
		if a.order < b.order {
			return -1
		}
		if a.order > b.order {
			return 1
		}
		return 0
	})
	documents := make([]Document[ID], len(entries))
	for position, entry := range entries {
		documents[position] = entry.document
	}
	return documents
}

// Compact synchronously merges pending documents and tombstones into the base
// segment without publishing a searcher's snapshot.
func (w *Writer[ID]) Compact() error {
	if w == nil {
		return ErrWriterClosed
	}
	started := time.Now()
	w.mu.Lock()
	var err error
	if w.closed {
		err = ErrWriterClosed
	} else {
		_, err = w.compactLocked()
	}
	sequence, documents := w.sequence, len(w.documents)
	w.mu.Unlock()
	w.emit(EventCompact, started, sequence, documents, err)
	return err
}

// StartCompactor starts one interval-based background merge scheduler. It never
// refreshes searchers automatically. Close stops the scheduler.
func (w *Writer[ID]) StartCompactor(interval time.Duration) error {
	if w == nil {
		return ErrWriterClosed
	}
	if interval <= 0 {
		return fmt.Errorf("%w: compactor interval must be positive", ErrInvalidConfig)
	}
	w.mu.Lock()
	if w.closed {
		w.mu.Unlock()
		return ErrWriterClosed
	}
	if w.mergeStop != nil {
		w.mu.Unlock()
		return fmt.Errorf("%w: compactor already running", ErrInvalidConfig)
	}
	w.mergeStop = make(chan struct{})
	stop := w.mergeStop
	w.mu.Unlock()
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				started := time.Now()
				w.mu.Lock()
				if w.closed {
					w.mu.Unlock()
					return
				}
				_, err := w.compactLocked()
				w.mergeErr = err
				sequence, documents := w.sequence, len(w.documents)
				w.mu.Unlock()
				w.emit(EventCompact, started, sequence, documents, err)
			case <-stop:
				return
			}
		}
	}()
	return nil
}

// MergeError returns the latest background merge error, if any.
func (w *Writer[ID]) MergeError() error {
	if w == nil {
		return nil
	}
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.mergeErr
}

// Searcher holds an atomically replaceable immutable index snapshot.
type Searcher[ID comparable] struct {
	writer *Writer[ID]
	index  atomic.Pointer[Index[ID]]
}

// NewSearcher creates a searcher and refreshes its initial snapshot.
func NewSearcher[ID comparable](writer *Writer[ID]) (*Searcher[ID], error) {
	if writer == nil {
		return nil, fmt.Errorf("%w: nil writer", ErrInvalidConfig)
	}
	searcher := &Searcher[ID]{writer: writer}
	if err := searcher.Refresh(); err != nil {
		return nil, err
	}
	return searcher, nil
}

// Refresh atomically publishes the writer's current documents to this searcher.
// Existing queries and captured Index snapshots are unaffected.
func (s *Searcher[ID]) Refresh() error {
	if s == nil || s.writer == nil {
		return fmt.Errorf("%w: nil searcher", ErrInvalidConfig)
	}
	started := time.Now()
	s.writer.mu.Lock()
	var err error
	if s.writer.closed {
		err = ErrWriterClosed
	}
	var index *Index[ID]
	if err == nil {
		index, err = s.writer.compactLocked()
	}
	sequence, documents := s.writer.sequence, len(s.writer.documents)
	s.writer.mu.Unlock()
	if err == nil {
		s.index.Store(index)
	}
	s.writer.emit(EventRefresh, started, sequence, documents, err)
	return err
}

// Index returns the current immutable snapshot. It is safe for concurrent use.
func (s *Searcher[ID]) Index() *Index[ID] {
	if s == nil {
		return nil
	}
	return s.index.Load()
}

// Search executes against one stable snapshot.
func (s *Searcher[ID]) Search(query Query, k int) ([]Hit[ID], error) {
	return s.Index().Search(query, k)
}

// Count executes against one stable snapshot.
func (s *Searcher[ID]) Count(query Query) (int, error) { return s.Index().Count(query) }

// Document retrieves stored fields from one stable snapshot.
func (s *Searcher[ID]) Document(id ID) (Document[ID], bool) {
	return s.Index().Document(id)
}

// Explain executes against one stable snapshot.
func (s *Searcher[ID]) Explain(id ID, query Query) (Explanation[ID], bool, error) {
	return s.Index().Explain(id, query)
}

// VectorSearch executes against one stable snapshot.
func (s *Searcher[ID]) VectorSearch(field string, vector []float64, k, ef int) ([]VectorHit[ID], error) {
	return s.Index().VectorSearch(field, vector, k, ef)
}

// Hybrid executes against one stable snapshot.
func (s *Searcher[ID]) Hybrid(config HybridConfig, k int) ([]Hit[ID], error) {
	return s.Index().Hybrid(config, k)
}

func cloneDocument[ID comparable](document Document[ID]) Document[ID] {
	fields := make([]Field, len(document.Fields))
	for position, field := range document.Fields {
		fields[position] = cloneField(field)
	}
	return Document[ID]{ID: document.ID, Fields: fields}
}

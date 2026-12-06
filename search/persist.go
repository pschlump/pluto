/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
)

const (
	snapshotMagic   = "PLUTOSNAP2\n"
	snapshotMagicV1 = "PLUTOSNAP1\n"
	walMagic        = "PLUTOWAL1\n"
	maxWALRecord    = 1 << 30
)

const (
	walAdd byte = iota + 1
	walDelete
	walCommit
)

type binaryEncoder struct {
	bytes.Buffer
	err error
}

func (e *binaryEncoder) uvarint(value uint64) {
	if e.err != nil {
		return
	}
	var encoded [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(encoded[:], value)
	e.Write(encoded[:n])
}

func (e *binaryEncoder) bytes(value []byte) {
	e.uvarint(uint64(len(value)))
	if e.err == nil {
		e.Write(value)
	}
}

func (e *binaryEncoder) string(value string) { e.bytes([]byte(value)) }

func (e *binaryEncoder) float64(value float64) {
	if e.err == nil {
		var encoded [8]byte
		binary.BigEndian.PutUint64(encoded[:], math.Float64bits(value))
		e.Write(encoded[:])
	}
}

// binaryDecoder provides checked, allocation-bounded decoding.
type binaryDecoder struct {
	data   []byte
	offset int
	err    error
}

func (d *binaryDecoder) byte() byte {
	if len(d.data)-d.offset < 1 {
		d.err = fmt.Errorf("%w: missing byte", ErrCorruptIndex)
		return 0
	}
	value := d.data[d.offset]
	d.offset++
	return value
}

func (d *binaryDecoder) uvarint() uint64 {
	value, size := binary.Uvarint(d.data[d.offset:])
	if size <= 0 {
		d.err = fmt.Errorf("%w: invalid varint", ErrCorruptIndex)
		return 0
	}
	d.offset += size
	return value
}

func (d *binaryDecoder) bytes() []byte {
	length := d.uvarint()
	if d.err != nil {
		return nil
	}
	if length > uint64(len(d.data)-d.offset) {
		d.err = fmt.Errorf("%w: value exceeds remaining data", ErrCorruptIndex)
		return nil
	}
	value := d.data[d.offset : d.offset+int(length)]
	d.offset += int(length)
	return value
}

func (d *binaryDecoder) string() string { return string(d.bytes()) }

func (d *binaryDecoder) float64() float64 {
	if len(d.data)-d.offset < 8 {
		d.err = fmt.Errorf("%w: missing float64", ErrCorruptIndex)
		return 0
	}
	value := math.Float64frombits(binary.BigEndian.Uint64(d.data[d.offset:]))
	d.offset += 8
	return value
}

func (d *binaryDecoder) done() error {
	if d.err != nil {
		return d.err
	}
	if d.offset != len(d.data) {
		return fmt.Errorf("%w: trailing data", ErrCorruptIndex)
	}
	return nil
}

func (w *Writer[ID]) encodeID(id ID) ([]byte, error) {
	encoded, err := w.ids.Encode(id)
	if err != nil {
		return nil, fmt.Errorf("search: encode document ID: %w", err)
	}
	return encoded, nil
}

func (w *Writer[ID]) decodeID(encoded []byte) (ID, error) {
	id, err := w.ids.Decode(encoded)
	if err != nil {
		var zero ID
		return zero, fmt.Errorf("search: decode document ID: %w", err)
	}
	return id, nil
}

func (w *Writer[ID]) encodeDocumentBody(encoder *binaryEncoder, document Document[ID]) {
	encoded, err := w.encodeID(document.ID)
	if err != nil {
		encoder.err = err
		return
	}
	encoder.bytes(encoded)
	encoder.uvarint(uint64(len(document.Fields)))
	for _, field := range document.Fields {
		encoder.WriteByte(byte(field.Kind))
		stored := byte(0)
		if field.Stored {
			stored = 1
		}
		encoder.WriteByte(stored)
		encoder.string(field.Name)
		encoder.string(field.Text)
		encoder.float64(field.Number)
		encoder.uvarint(uint64(len(field.Vector)))
		for _, value := range field.Vector {
			encoder.float64(value)
		}
	}
}

func (w *Writer[ID]) decodeDocumentBody(decoder *binaryDecoder) (Document[ID], error) {
	var document Document[ID]
	id, err := w.decodeID(decoder.bytes())
	if err != nil {
		return document, err
	}
	document.ID = id
	fieldCount := decoder.uvarint()
	if decoder.err == nil && fieldCount > uint64(len(decoder.data)-decoder.offset) {
		return document, fmt.Errorf("%w: impossible field count", ErrCorruptIndex)
	}
	for range fieldCount {
		kind := FieldKind(decoder.byte())
		stored := decoder.byte()
		if stored > 1 {
			return document, fmt.Errorf("%w: invalid stored flag", ErrCorruptIndex)
		}
		field := Field{Kind: kind, Stored: stored == 1}
		field.Name = decoder.string()
		field.Text = decoder.string()
		field.Number = decoder.float64()
		vectorLength := decoder.uvarint()
		if decoder.err != nil {
			return document, decoder.err
		}
		if vectorLength > uint64(len(decoder.data)-decoder.offset)/8 {
			return document, fmt.Errorf("%w: impossible vector length", ErrCorruptIndex)
		}
		field.Vector = make([]float64, vectorLength)
		for index := range field.Vector {
			field.Vector[index] = decoder.float64()
		}
		if decoder.err != nil {
			return document, decoder.err
		}
		if err := validateField(field); err != nil {
			return document, err
		}
		document.Fields = append(document.Fields, field)
	}
	return document, decoder.err
}

func (w *Writer[ID]) writeDocumentRecord(kind byte, sequence, order uint64, document Document[ID]) error {
	var encoder binaryEncoder
	encoder.WriteByte(kind)
	encoder.uvarint(sequence)
	encoder.uvarint(order)
	w.encodeDocumentBody(&encoder, document)
	if encoder.err != nil {
		return encoder.err
	}
	return w.writeFrame(encoder.Bytes())
}

func (w *Writer[ID]) writeDeleteRecord(sequence uint64, id ID) error {
	var encoder binaryEncoder
	encoder.WriteByte(walDelete)
	encoder.uvarint(sequence)
	encoded, err := w.encodeID(id)
	if err != nil {
		return err
	}
	encoder.bytes(encoded)
	return w.writeFrame(encoder.Bytes())
}

func (w *Writer[ID]) writeFrame(payload []byte) error {
	size := int64(8 + len(payload))
	if w.maxWALBytes > 0 && w.walBytes+size > w.maxWALBytes {
		return fmt.Errorf("%w: WAL exceeds %d bytes", ErrResourceLimit, w.maxWALBytes)
	}
	if err := writeWALFrame(w.wal, payload); err != nil {
		return err
	}
	w.walBytes += size
	return nil
}

func writeWALFrame(file *os.File, payload []byte) error {
	if len(payload) > maxWALRecord {
		return fmt.Errorf("search: WAL record is too large: %d", len(payload))
	}
	frame := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(frame, uint32(len(payload)))
	binary.BigEndian.PutUint32(frame[4:], crc32.ChecksumIEEE(payload))
	copy(frame[8:], payload)
	for len(frame) != 0 {
		written, err := file.Write(frame)
		if err != nil {
			return err
		}
		if written <= 0 {
			return fmt.Errorf("search: short WAL write")
		}
		frame = frame[written:]
	}
	return nil
}

func (w *Writer[ID]) commitLocked() error {
	if _, err := w.compactLocked(); err != nil {
		return err
	}
	var encoder binaryEncoder
	encoder.WriteByte(walCommit)
	encoder.uvarint(w.sequence)
	encoder.uvarint(w.walBase)
	if err := writeWALFrame(w.wal, encoder.Bytes()); err != nil {
		return err
	}
	if w.syncMode != SyncNone {
		if err := w.wal.Sync(); err != nil {
			return err
		}
		if err := syncDirectory(w.directory); err != nil {
			return err
		}
	}
	if err := w.writeSnapshot(); err != nil {
		return err
	}
	if !w.retainWAL {
		return w.compactWAL()
	}
	return nil
}

func (w *Writer[ID]) writeSnapshot() error {
	documents := w.documentsInOrder()
	var payload binaryEncoder
	payload.Grow(w.snapshotBytes)
	payload.uvarint(w.sequence)
	payload.uvarint(uint64(len(documents)))
	for _, document := range documents {
		payload.uvarint(w.documents[document.ID].order)
		w.encodeDocumentBody(&payload, document)
	}
	if payload.err != nil {
		return payload.err
	}
	magic := snapshotMagicV1
	if indexErr := encodeSearchIndexInto(&payload, w.base, len(documents), w.snapshotGraphs); indexErr == nil {
		magic = snapshotMagic
	}
	var checksum [4]byte
	binary.BigEndian.PutUint32(checksum[:], crc32.ChecksumIEEE(payload.Bytes()))
	snapshotBytes := len(magic) + len(payload.Bytes()) + len(checksum)
	path := filepath.Join(w.directory, "snapshot.bin")
	temporary := filepath.Join(w.directory, "snapshot.bin.tmp")
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			file.Close()
		}
	}()
	for _, contents := range [][]byte{[]byte(magic), payload.Bytes(), checksum[:]} {
		if err := writeSnapshotContents(file, contents); err != nil {
			return err
		}
	}
	if w.syncMode != SyncNone {
		if err := file.Sync(); err != nil {
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		return err
	}
	if w.syncMode != SyncNone {
		if err := syncDirectory(w.directory); err != nil {
			return err
		}
	}
	ok = true
	w.snapshotBytes = snapshotBytes
	return nil
}

func writeSnapshotContents(file *os.File, contents []byte) error {
	for len(contents) != 0 {
		written, err := file.Write(contents)
		if err != nil {
			return err
		}
		if written <= 0 {
			return fmt.Errorf("search: short snapshot write")
		}
		contents = contents[written:]
	}
	return nil
}

func (w *Writer[ID]) compactWAL() error {
	temporary := filepath.Join(w.directory, "wal.log.tmp")
	path := filepath.Join(w.directory, "wal.log")
	file, err := os.OpenFile(temporary, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := file.Write([]byte(walMagic)); err != nil {
		file.Close()
		return err
	}
	if w.syncMode != SyncNone {
		if err := file.Sync(); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := w.wal.Close(); err != nil {
		w.walFailed = true
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		w.walFailed = true
		return err
	}
	w.wal, err = os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		w.walFailed = true
		return err
	}
	w.walBytes = int64(len(walMagic))
	w.walBase = w.sequence
	if w.syncMode != SyncNone {
		return syncDirectory(w.directory)
	}
	return nil
}

func (w *Writer[ID]) loadSnapshot(path string) error {
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(contents) < len(snapshotMagic)+4 {
		return fmt.Errorf("%w: invalid snapshot header", ErrCorruptIndex)
	}
	magic := string(contents[:len(snapshotMagic)])
	version := 2
	switch magic {
	case snapshotMagic:
	case snapshotMagicV1:
		version = 1
	default:
		return fmt.Errorf("%w: invalid snapshot header", ErrCorruptIndex)
	}
	payload := contents[len(snapshotMagic) : len(contents)-4]
	expected := binary.BigEndian.Uint32(contents[len(contents)-4:])
	if crc32.ChecksumIEEE(payload) != expected {
		return fmt.Errorf("%w: snapshot checksum mismatch", ErrCorruptIndex)
	}
	decoder := binaryDecoder{data: payload}
	w.sequence = decoder.uvarint()
	documentCount := decoder.uvarint()
	if decoder.err == nil && documentCount > uint64(len(decoder.data)) {
		return fmt.Errorf("%w: impossible document count", ErrCorruptIndex)
	}
	for range documentCount {
		order := decoder.uvarint()
		document, err := w.decodeDocumentBody(&decoder)
		if err != nil {
			return err
		}
		if _, exists := w.documents[document.ID]; exists {
			return fmt.Errorf("%w: duplicate snapshot ID", ErrCorruptIndex)
		}
		if err := w.validateDocument(document); err != nil {
			return err
		}
		w.applyDocument(document, order)
		w.order = max(w.order, order)
	}
	if version == 2 {
		w.snapshotIndex = decoder.data[decoder.offset:]
		decoder.offset = len(decoder.data)
	}
	if err := decoder.done(); err != nil {
		return err
	}
	return nil
}

type walOperation[ID comparable] struct {
	kind     byte
	sequence uint64
	order    uint64
	document Document[ID]
	id       ID
}

func (w *Writer[ID]) replayWAL() error {
	contents, err := os.ReadFile(w.wal.Name())
	if err != nil {
		return err
	}
	if len(contents) < len(walMagic) || string(contents[:len(walMagic)]) != walMagic {
		return fmt.Errorf("%w: invalid WAL header", ErrCorruptIndex)
	}
	var operations []walOperation[ID]
	var lastCommit, lastCommitBase, maximumSequence, maximumOrder uint64
	for offset := len(walMagic); offset < len(contents); {
		if len(contents)-offset < 8 {
			break
		}
		length := binary.BigEndian.Uint32(contents[offset:])
		if length > maxWALRecord {
			return fmt.Errorf("%w: excessive WAL record", ErrCorruptIndex)
		}
		if uint64(len(contents)-offset-8) < uint64(length) {
			break
		}
		expected := binary.BigEndian.Uint32(contents[offset+4:])
		payload := contents[offset+8 : offset+8+int(length)]
		if crc32.ChecksumIEEE(payload) != expected {
			return fmt.Errorf("%w: WAL checksum mismatch", ErrCorruptIndex)
		}
		decoder := binaryDecoder{data: payload}
		operation := walOperation[ID]{kind: decoder.byte(), sequence: decoder.uvarint()}
		switch operation.kind {
		case walAdd:
			operation.order = decoder.uvarint()
			document, err := w.decodeDocumentBody(&decoder)
			if err != nil {
				return err
			}
			operation.document = document
			maximumOrder = max(maximumOrder, operation.order)
		case walDelete:
			id, err := w.decodeID(decoder.bytes())
			if err != nil {
				return err
			}
			operation.id = id
		case walCommit:
			operation.order = decoder.uvarint()
			if operation.sequence >= lastCommit {
				lastCommit = operation.sequence
				lastCommitBase = operation.order
			}
		default:
			return fmt.Errorf("%w: unknown WAL operation %d", ErrCorruptIndex, operation.kind)
		}
		if err := decoder.done(); err != nil {
			return err
		}
		maximumSequence = max(maximumSequence, operation.sequence)
		operations = append(operations, operation)
		offset += 8 + int(length)
	}
	snapshotSequence := w.sequence
	if lastCommit > snapshotSequence {
		w.snapshotIndex = nil
	}
	recoveryBase := max(snapshotSequence, lastCommitBase)
	for _, operation := range operations {
		if operation.sequence <= recoveryBase || operation.sequence > lastCommit {
			continue
		}
		switch operation.kind {
		case walAdd:
			if err := w.validateDocument(operation.document); err != nil {
				return err
			}
			w.applyDocument(operation.document, operation.order)
		case walDelete:
			delete(w.documents, operation.id)
		}
	}
	w.sequence = max(snapshotSequence, maximumSequence)
	w.walBase = w.sequence
	w.order = max(w.order, maximumOrder)
	return nil
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

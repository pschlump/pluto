/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"

	"github.com/pschlump/pluto/bm25"
	"github.com/pschlump/pluto/hnsw"
)

type snapshotGraphCache map[*hnsw.Index[int]][]byte

func encodeSearchIndex[ID comparable](index *Index[ID], documents int) ([]byte, error) {
	var encoder binaryEncoder
	err := encodeSearchIndexInto(&encoder, index, documents, nil)
	return encoder.Bytes(), err
}

func encodeSearchIndexInto[ID comparable](encoder *binaryEncoder, index *Index[ID], documents int, cache snapshotGraphCache) error {
	if index == nil || len(index.documents) != documents {
		return fmt.Errorf("search: indexed snapshot does not match source documents")
	}
	for _, field := range index.fields {
		if field.spatial != nil || len(field.spatialSegments) != 0 || len(field.spatialShapes) != 0 {
			return fmt.Errorf("search: spatial indexed snapshots are not supported")
		}
	}
	encoder.uvarint(uint64(len(index.fields)))
	names := make([]string, 0, len(index.fields))
	for name := range index.fields {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		field := index.fields[name]
		encoder.string(name)
		encoder.WriteByte(byte(field.kind))
		encoder.float64(field.boost)
		encodeSnapshotInts(encoder, field.lengths)
		encodeSnapshotBools(encoder, field.present)
		encodeSnapshotInts(encoder, field.nextPosition)
		encoder.uvarint(uint64(field.totalLength))
		encoder.uvarint(uint64(field.docCount))
		encoder.uvarint(uint64(field.vectorDim))
		encoder.uvarint(uint64(len(field.postings)))
		for _, term := range field.dictionary {
			postings := field.postings[term]
			encoder.string(term)
			encoder.uvarint(uint64(len(postings)))
			for _, entry := range postings {
				encodeSnapshotInt(encoder, entry.document)
				encoder.uvarint(uint64(entry.frequency))
				encodeSnapshotInts(encoder, entry.positions)
			}
		}
		encoder.uvarint(uint64(len(field.numbers)))
		for _, entry := range field.numbers {
			encoder.float64(entry.value)
			encodeSnapshotInt(encoder, entry.document)
		}
		encodeSnapshotVectorMap(encoder, field.multiVectors)
		encodeOptionalGraph(encoder, field.vectors, cache)
		encodeSnapshotVectorSegments(encoder, field.vectorSegments, cache)
		encodeOptionalGraph(encoder, field.multiANN, cache)
		encodeSnapshotInts(encoder, field.multiANNDocs)
		encoder.uvarint(uint64(len(field.multiANNSegments)))
		for _, part := range field.multiANNSegments {
			encodeCachedGraph(encoder, part.index, cache)
			encodeSnapshotInts(encoder, part.ordDocs)
			encodeSnapshotInts(encoder, part.documents)
		}
	}
	return encoder.err
}

func decodeSearchIndex[ID comparable](documents []Document[ID], config Config, payload []byte) (*Index[ID], error) {
	decoder := binaryDecoder{data: payload}
	index := &Index[ID]{
		generation: indexGeneration.Add(1), documents: make([]storedDocument[ID], len(documents)),
		ids: make(map[ID]int, len(documents)), fields: make(map[string]*fieldData),
		k1: config.K1, b: config.B, maxExpansions: config.MaxExpansions,
	}
	for position, document := range documents {
		index.ids[document.ID] = position
		index.documents[position].id = document.ID
		for _, input := range document.Fields {
			if input.Stored {
				index.documents[position].fields = append(index.documents[position].fields, cloneField(input))
			}
		}
	}
	fieldCount := decoder.uvarint()
	if decoder.err == nil && fieldCount > uint64(len(decoder.data)-decoder.offset) {
		return nil, fmt.Errorf("%w: impossible indexed field count", ErrCorruptIndex)
	}
	for range fieldCount {
		name := decoder.string()
		kind := FieldKind(decoder.byte())
		boost := decoder.float64()
		field, err := restoredFieldConfig(name, kind, boost, config)
		if err != nil {
			return nil, err
		}
		field.lengths = decodeSnapshotInts(&decoder, len(documents))
		field.present = decodeSnapshotBools(&decoder, len(documents))
		field.nextPosition = decodeSnapshotInts(&decoder, len(documents))
		field.totalLength = int(decoder.uvarint())
		field.docCount = int(decoder.uvarint())
		field.vectorDim = int(decoder.uvarint())
		termCount := decoder.uvarint()
		if decoder.err != nil {
			return nil, decoder.err
		}
		if termCount > uint64(len(decoder.data)-decoder.offset) {
			return nil, fmt.Errorf("%w: impossible term count", ErrCorruptIndex)
		}
		if termCount != 0 {
			field.postings = make(map[string][]posting, termCount)
		}
		for range termCount {
			term := decoder.string()
			postingCount := decoder.uvarint()
			if decoder.err == nil && postingCount > uint64(len(decoder.data)-decoder.offset) {
				return nil, fmt.Errorf("%w: impossible posting count", ErrCorruptIndex)
			}
			postings := make([]posting, postingCount)
			for position := range postings {
				postings[position].document = decodeSnapshotInt(&decoder)
				postings[position].frequency = int(decoder.uvarint())
				postings[position].positions = decodeSnapshotInts(&decoder, -1)
				if postings[position].document < 0 || postings[position].document >= len(documents) || postings[position].frequency <= 0 {
					return nil, fmt.Errorf("%w: invalid posting", ErrCorruptIndex)
				}
			}
			field.postings[term] = postings
		}
		numberCount := decoder.uvarint()
		if decoder.err == nil && numberCount > uint64(len(decoder.data)-decoder.offset)/16 {
			return nil, fmt.Errorf("%w: impossible numeric count", ErrCorruptIndex)
		}
		field.numbers = make([]numberEntry, numberCount)
		for position := range field.numbers {
			field.numbers[position].value = decoder.float64()
			field.numbers[position].document = decodeSnapshotInt(&decoder)
			if field.numbers[position].document < 0 || field.numbers[position].document >= len(documents) {
				return nil, fmt.Errorf("%w: invalid numeric document", ErrCorruptIndex)
			}
		}
		field.multiVectors = decodeSnapshotVectorMap(&decoder, len(documents))
		field.vectors, err = decodeOptionalGraph(&decoder, *field)
		if err != nil {
			return nil, err
		}
		field.vectorSegments, err = decodeSnapshotVectorSegments(&decoder, *field, len(documents))
		if err != nil {
			return nil, err
		}
		field.multiANN, err = decodeOptionalGraph(&decoder, *field)
		if err != nil {
			return nil, err
		}
		field.multiANNDocs = decodeSnapshotInts(&decoder, -1)
		partCount := decoder.uvarint()
		if decoder.err == nil && partCount > uint64(len(decoder.data)-decoder.offset) {
			return nil, fmt.Errorf("%w: impossible multi-vector segment count", ErrCorruptIndex)
		}
		for range partCount {
			graph, err := decodeSnapshotGraph(&decoder)
			if err != nil {
				return nil, err
			}
			restored, err := hnsw.Restore(snapshotHNSWConfig(*field), graph)
			if err != nil {
				return nil, err
			}
			part := multiANNSegment{index: restored, ordDocs: decodeSnapshotInts(&decoder, -1), documents: decodeSnapshotInts(&decoder, -1)}
			if err := validateSnapshotMapping(part.documents, len(documents)); err != nil {
				return nil, err
			}
			field.multiANNSegments = append(field.multiANNSegments, part)
		}
		if decoder.err != nil {
			return nil, decoder.err
		}
		if len(field.lengths) != len(documents) || len(field.present) != len(documents) || len(field.nextPosition) != len(documents) {
			return nil, fmt.Errorf("%w: indexed field document mismatch", ErrCorruptIndex)
		}
		if field.docCount != 0 {
			field.averageLen = float64(field.totalLength) / float64(field.docCount)
		}
		field.buildDictionary()
		if field.postings != nil {
			field.scoreCache = newPostingScoreCache(config)
		}
		index.fields[name] = field
	}
	if err := decoder.done(); err != nil {
		return nil, err
	}
	return index, nil
}

func restoredFieldConfig(name string, kind FieldKind, boost float64, config Config) (*fieldData, error) {
	if name == "" || kind < TextKind || kind > XYPolygonKind {
		return nil, fmt.Errorf("%w: invalid indexed field", ErrCorruptIndex)
	}
	fieldConfig := config.Fields[name]
	if fieldConfig.Analyze != nil && fieldConfig.AnalyzeTokens != nil {
		return nil, fmt.Errorf("%w: field %q sets both analyzers", ErrInvalidConfig, name)
	}
	defaultAnalysis := fieldConfig.Analyze == nil && fieldConfig.AnalyzeTokens == nil
	if defaultAnalysis {
		fieldConfig.Analyze = bm25.UnicodeWords
	}
	if fieldConfig.Boost == 0 {
		fieldConfig.Boost = 1
	}
	if fieldConfig.Boost != boost {
		return nil, fmt.Errorf("%w: indexed boost mismatch", ErrCorruptIndex)
	}
	return &fieldData{
		name: name, kind: kind, analyze: fieldConfig.Analyze, analyzeTokens: fieldConfig.AnalyzeTokens,
		boost: boost, config: fieldConfig, defaultAnalysis: defaultAnalysis,
	}, nil
}

func snapshotHNSWConfig(field fieldData) hnsw.Config {
	return hnsw.Config{
		Dim: field.vectorDim, M: field.config.M, EfConstruction: field.config.EfConstruction,
		Distance: field.config.Distance, Seed: field.config.Seed, Storage: field.config.Storage,
		Quantizer: field.config.Quantizer, MaxMemoryBytes: field.config.MaxMemoryBytes,
	}
}

func encodeSnapshotVectorMap(encoder *binaryEncoder, values map[int][][]float64) {
	keys := make([]int, 0, len(values))
	for document := range values {
		keys = append(keys, document)
	}
	slices.Sort(keys)
	encoder.uvarint(uint64(len(keys)))
	for _, document := range keys {
		encodeSnapshotInt(encoder, document)
		vectors := values[document]
		encoder.uvarint(uint64(len(vectors)))
		for _, vector := range vectors {
			encodeSnapshotFloats(encoder, vector)
		}
	}
}

func decodeSnapshotVectorMap(decoder *binaryDecoder, documents int) map[int][][]float64 {
	count := decoder.uvarint()
	if decoder.err != nil {
		return nil
	}
	if count > uint64(len(decoder.data)-decoder.offset) {
		decoder.err = fmt.Errorf("%w: impossible multi-vector map", ErrCorruptIndex)
		return nil
	}
	if count == 0 {
		return nil
	}
	values := make(map[int][][]float64, count)
	for range count {
		document := decodeSnapshotInt(decoder)
		vectorCount := decoder.uvarint()
		if document < 0 || document >= documents || vectorCount > uint64(len(decoder.data)-decoder.offset) {
			decoder.err = fmt.Errorf("%w: invalid multi-vector data", ErrCorruptIndex)
			return nil
		}
		vectors := make([][]float64, vectorCount)
		for position := range vectors {
			vectors[position] = decodeSnapshotFloats(decoder, -1)
		}
		values[document] = vectors
	}
	return values
}

func encodeSnapshotVectorSegments(encoder *binaryEncoder, segments []vectorSegment, cache snapshotGraphCache) {
	encoder.uvarint(uint64(len(segments)))
	for _, part := range segments {
		encodeCachedGraph(encoder, part.index, cache)
		encodeSnapshotInts(encoder, part.documents)
	}
}

func decodeSnapshotVectorSegments(decoder *binaryDecoder, field fieldData, documents int) ([]vectorSegment, error) {
	count := decoder.uvarint()
	if decoder.err == nil && count > uint64(len(decoder.data)-decoder.offset) {
		return nil, fmt.Errorf("%w: impossible vector segment count", ErrCorruptIndex)
	}
	segments := make([]vectorSegment, 0, count)
	for range count {
		graph, err := decodeSnapshotGraph(decoder)
		if err != nil {
			return nil, err
		}
		restored, err := hnsw.Restore(snapshotHNSWConfig(field), graph)
		if err != nil {
			return nil, err
		}
		part := vectorSegment{index: restored, documents: decodeSnapshotInts(decoder, -1)}
		if err := validateSnapshotMapping(part.documents, documents); err != nil {
			return nil, err
		}
		segments = append(segments, part)
	}
	return segments, nil
}

func encodeOptionalGraph(encoder *binaryEncoder, index *hnsw.Index[int], cache snapshotGraphCache) {
	if index == nil {
		encoder.WriteByte(0)
		return
	}
	encoder.WriteByte(1)
	encodeCachedGraph(encoder, index, cache)
}

func encodeCachedGraph(encoder *binaryEncoder, index *hnsw.Index[int], cache snapshotGraphCache) {
	if cache != nil {
		if encoded, exists := cache[index]; exists {
			encoder.Write(encoded)
			return
		}
	}
	var encoded binaryEncoder
	encoded.Grow(int(index.MemoryBytes()))
	encodeSnapshotGraph(&encoded, index.Snapshot())
	encoder.Write(encoded.Bytes())
	if cache != nil {
		cache[index] = encoded.Bytes()
	}
}

func decodeOptionalGraph(decoder *binaryDecoder, field fieldData) (*hnsw.Index[int], error) {
	present := decoder.byte()
	if present == 0 {
		return nil, decoder.err
	}
	if present != 1 {
		return nil, fmt.Errorf("%w: invalid graph flag", ErrCorruptIndex)
	}
	graph, err := decodeSnapshotGraph(decoder)
	if err != nil {
		return nil, err
	}
	return hnsw.Restore(snapshotHNSWConfig(field), graph)
}

func encodeSnapshotGraph(encoder *binaryEncoder, graph hnsw.Snapshot[int]) {
	encodeSnapshotInt(encoder, graph.Entry)
	encodeSnapshotInt(encoder, graph.MaxLevel)
	encodeSnapshotInt(encoder, graph.Live)
	encoder.uvarint(uint64(len(graph.Nodes)))
	for _, node := range graph.Nodes {
		encodeSnapshotInt(encoder, node.ID)
		encodeSnapshotFloats(encoder, node.Vector)
		encoder.uvarint(uint64(len(node.Float32s)))
		for _, value := range node.Float32s {
			encoder.float64(float64(value))
		}
		signed := make([]byte, len(node.Signed))
		for position, value := range node.Signed {
			signed[position] = byte(value)
		}
		encoder.bytes(signed)
		encoder.bytes(node.Unsigned)
		encoder.bytes(node.PQCode)
		encoder.float64(node.Scale)
		encodeSnapshotInt(encoder, node.Level)
		encoder.uvarint(uint64(len(node.Links)))
		for _, links := range node.Links {
			encodeSnapshotInts(encoder, links)
		}
		encodeSnapshotBool(encoder, node.Deleted)
	}
}

func decodeSnapshotGraph(decoder *binaryDecoder) (hnsw.Snapshot[int], error) {
	graph := hnsw.Snapshot[int]{Entry: decodeSnapshotInt(decoder), MaxLevel: decodeSnapshotInt(decoder), Live: decodeSnapshotInt(decoder)}
	count := decoder.uvarint()
	if decoder.err != nil {
		return graph, decoder.err
	}
	if count > uint64(len(decoder.data)-decoder.offset) {
		return graph, fmt.Errorf("%w: impossible graph node count", ErrCorruptIndex)
	}
	graph.Nodes = make([]hnsw.SnapshotNode[int], count)
	for position := range graph.Nodes {
		node := &graph.Nodes[position]
		node.ID = decodeSnapshotInt(decoder)
		node.Vector = decodeSnapshotFloats(decoder, -1)
		float32Count := decoder.uvarint()
		if decoder.err == nil && float32Count > uint64(len(decoder.data)-decoder.offset)/8 {
			return graph, fmt.Errorf("%w: impossible float32 vector", ErrCorruptIndex)
		}
		node.Float32s = make([]float32, float32Count)
		for dimension := range node.Float32s {
			node.Float32s[dimension] = float32(decoder.float64())
		}
		signed := decoder.bytes()
		node.Signed = make([]int8, len(signed))
		for dimension, value := range signed {
			node.Signed[dimension] = int8(value)
		}
		node.Unsigned = slices.Clone(decoder.bytes())
		node.PQCode = slices.Clone(decoder.bytes())
		node.Scale = decoder.float64()
		node.Level = decodeSnapshotInt(decoder)
		linkCount := decoder.uvarint()
		if decoder.err == nil && linkCount > uint64(len(decoder.data)-decoder.offset) {
			return graph, fmt.Errorf("%w: impossible graph links", ErrCorruptIndex)
		}
		node.Links = make([][]int, linkCount)
		for level := range node.Links {
			node.Links[level] = decodeSnapshotInts(decoder, -1)
		}
		node.Deleted = decodeSnapshotBool(decoder)
	}
	return graph, decoder.err
}

func validateSnapshotMapping(mapping []int, documents int) error {
	for _, document := range mapping {
		if document < -1 || document >= documents {
			return fmt.Errorf("%w: invalid segment document mapping", ErrCorruptIndex)
		}
	}
	return nil
}

func encodeSnapshotInt(encoder *binaryEncoder, value int) {
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], uint64(int64(value)))
	encoder.Write(encoded[:])
}

func decodeSnapshotInt(decoder *binaryDecoder) int {
	if len(decoder.data)-decoder.offset < 8 {
		decoder.err = fmt.Errorf("%w: missing integer", ErrCorruptIndex)
		return 0
	}
	value := int64(binary.BigEndian.Uint64(decoder.data[decoder.offset:]))
	decoder.offset += 8
	return int(value)
}

func encodeSnapshotInts(encoder *binaryEncoder, values []int) {
	encoder.uvarint(uint64(len(values)))
	for _, value := range values {
		encodeSnapshotInt(encoder, value)
	}
}

func decodeSnapshotInts(decoder *binaryDecoder, expected int) []int {
	count := decoder.uvarint()
	if decoder.err != nil {
		return nil
	}
	if count > uint64(len(decoder.data)-decoder.offset)/8 || expected >= 0 && count != uint64(expected) {
		decoder.err = fmt.Errorf("%w: invalid integer array", ErrCorruptIndex)
		return nil
	}
	values := make([]int, count)
	for position := range values {
		values[position] = decodeSnapshotInt(decoder)
	}
	return values
}

func encodeSnapshotFloats(encoder *binaryEncoder, values []float64) {
	encoder.uvarint(uint64(len(values)))
	for _, value := range values {
		encoder.float64(value)
	}
}

func decodeSnapshotFloats(decoder *binaryDecoder, expected int) []float64 {
	count := decoder.uvarint()
	if decoder.err != nil {
		return nil
	}
	if count > uint64(len(decoder.data)-decoder.offset)/8 || expected >= 0 && count != uint64(expected) {
		decoder.err = fmt.Errorf("%w: invalid float array", ErrCorruptIndex)
		return nil
	}
	values := make([]float64, count)
	for position := range values {
		values[position] = decoder.float64()
	}
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			decoder.err = fmt.Errorf("%w: non-finite vector", ErrCorruptIndex)
			return nil
		}
	}
	return values
}

func encodeSnapshotBool(encoder *binaryEncoder, value bool) {
	if value {
		encoder.WriteByte(1)
	} else {
		encoder.WriteByte(0)
	}
}

func decodeSnapshotBool(decoder *binaryDecoder) bool {
	value := decoder.byte()
	if value > 1 {
		decoder.err = fmt.Errorf("%w: invalid boolean", ErrCorruptIndex)
	}
	return value == 1
}

func encodeSnapshotBools(encoder *binaryEncoder, values []bool) {
	encoder.uvarint(uint64(len(values)))
	for _, value := range values {
		encodeSnapshotBool(encoder, value)
	}
}

func decodeSnapshotBools(decoder *binaryDecoder, expected int) []bool {
	count := decoder.uvarint()
	if decoder.err != nil {
		return nil
	}
	if expected >= 0 && count != uint64(expected) || count > uint64(len(decoder.data)-decoder.offset) {
		decoder.err = fmt.Errorf("%w: invalid boolean array", ErrCorruptIndex)
		return nil
	}
	values := make([]bool, count)
	for position := range values {
		values[position] = decodeSnapshotBool(decoder)
	}
	return values
}

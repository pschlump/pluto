/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package search provides an embedded, in-memory document index with lexical,
// structured, vector, and hybrid retrieval. Documents have generic comparable
// IDs and typed fields. Indexes are immutable after New returns and safe for
// concurrent queries when their analyzers and distance functions are safe.
//
// Match and Phrase analyze their input; Term is an exact indexed-term lookup.
// Text fields use BM25 with per-field boosts. Boolean filters do not contribute
// to scores. Phrase uses analyzed relative positions. VectorSearch uses
// approximate HNSW retrieval, while Hybrid combines lexical and vector ranks
// with reciprocal rank fusion.
//
// This package implements M0, M1 analysis/query core, M2 live/durable indexing,
// M3 application-facing retrieval, M4 advanced vector/spatial retrieval, and the
// M5 hardening core described in docs/lucene-replacement-plan.md.
// Writer supports add/update/delete and refreshable durable snapshots. SearchWith
// adds projection, sorting, cursor pages, facets, highlighting, and reranking.
// Phrase slop, span/interval queries, function scoring, BM25F, and alternate
// similarities remain unimplemented.
package search

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"
	"sync/atomic"
	"unicode/utf8"

	"github.com/pschlump/pluto/analysis"
	"github.com/pschlump/pluto/bm25"
	"github.com/pschlump/pluto/hnsw"
	"github.com/pschlump/pluto/r_tree"
	"github.com/pschlump/pluto/vector_search"
)

var (
	ErrDuplicateID   = errors.New("search: duplicate document ID")
	ErrUnknownField  = errors.New("search: unknown field")
	ErrInvalidField  = errors.New("search: invalid field")
	ErrInvalidQuery  = errors.New("search: invalid query")
	ErrInvalidConfig = errors.New("search: invalid configuration")
)

// Analyzer converts text into index terms with consecutive positions.
type Analyzer func(text string) []string

// Token is analysis.Token, including offsets and position metadata.
type Token = analysis.Token

// TokenAnalyzer converts text into positioned tokens, for example with
// analysis.Pipeline.Analyze.
type TokenAnalyzer func(text string) []Token

// FieldKind identifies a field's indexed representation.
type FieldKind uint8

const (
	TextKind FieldKind = iota + 1
	KeywordKind
	Float64Kind
	VectorKind
	MultiVectorKind
	GeoPointKind
	GeoBoxKind
	GeoPolygonKind
	GeoSpherePolygonKind
	XYPointKind
	XYBoxKind
	XYPolygonKind
)

// Field is one typed document value. The constructors Text, Keyword, Float64,
// and Vector are preferred to direct struct literals. Stored fields are returned
// by Index.Document. Text and Keyword may repeat within a document. A document
// may have at most one value for a given vector field.
type Field struct {
	Name   string
	Kind   FieldKind
	Text   string
	Number float64
	Vector []float64
	Stored bool
}

// Text constructs a tokenized full-text field.
func Text(name, value string, stored bool) Field {
	return Field{Name: name, Kind: TextKind, Text: value, Stored: stored}
}

// Keyword constructs an exact, untokenized string field.
func Keyword(name, value string, stored bool) Field {
	return Field{Name: name, Kind: KeywordKind, Text: value, Stored: stored}
}

// Float64 constructs a numeric field supporting exact and range matching.
func Float64(name string, value float64, stored bool) Field {
	return Field{Name: name, Kind: Float64Kind, Number: value, Stored: stored}
}

// Vector constructs a dense float64 vector field. New copies the vector.
func Vector(name string, value []float64, stored bool) Field {
	return Field{Name: name, Kind: VectorKind, Vector: value, Stored: stored}
}

// MultiVector constructs one value in a repeated multi-vector field. Each document
// may repeat the field; LateInteractionSearch compares all query/document vectors.
func MultiVector(name string, value []float64, stored bool) Field {
	return Field{Name: name, Kind: MultiVectorKind, Vector: value, Stored: stored}
}

// Point is a latitude/longitude polygon vertex in degrees.
type Point struct {
	Latitude  float64
	Longitude float64
}

// GeoPoint constructs a latitude/longitude point in degrees.
func GeoPoint(name string, latitude, longitude float64, stored bool) Field {
	return Field{Name: name, Kind: GeoPointKind, Vector: []float64{latitude, longitude}, Stored: stored}
}

// GeoBox constructs a latitude/longitude bounding box. Antimeridian-crossing boxes
// are indexed and queried as two rectangles split at longitude +/-180.
func GeoBox(name string, minLatitude, minLongitude, maxLatitude, maxLongitude float64, stored bool) Field {
	return Field{Name: name, Kind: GeoBoxKind, Vector: []float64{minLatitude, minLongitude, maxLatitude, maxLongitude}, Stored: stored}
}

// GeoPolygon constructs a polygon from latitude/longitude vertices. Vertices are
// copied; at least three are required. The closing edge is implicit.
func GeoPolygon(name string, points []Point, stored bool) Field {
	values := make([]float64, 0, len(points)*2)
	for _, point := range points {
		values = append(values, point.Latitude, point.Longitude)
	}
	return Field{Name: name, Kind: GeoPolygonKind, Vector: values, Stored: stored}
}

// ByteVector converts bytes to numeric vector values. Use FieldConfig.Storage =
// hnsw.Uint8Storage for compact byte storage.
func ByteVector(name string, value []byte, stored bool) Field {
	vector := make([]float64, len(value))
	for index, element := range value {
		vector[index] = float64(element)
	}
	return Field{Name: name, Kind: VectorKind, Vector: vector, Stored: stored}
}

// GeoSpherePolygon constructs a convex spherical polygon whose edges follow great
// circles. It supports point containment; GeoWithin is limited to planar polygons.
func GeoSpherePolygon(name string, points []Point, stored bool) Field {
	field := GeoPolygon(name, points, stored)
	field.Kind = GeoSpherePolygonKind
	return field
}

// CartesianPoint is one X/Y polygon vertex.
type CartesianPoint struct {
	X float64
	Y float64
}

// XYPoint constructs a planar Cartesian point.
func XYPoint(name string, x, y float64, stored bool) Field {
	return Field{Name: name, Kind: XYPointKind, Vector: []float64{x, y}, Stored: stored}
}

// XYBox constructs an ordered planar Cartesian box.
func XYBox(name string, minX, minY, maxX, maxY float64, stored bool) Field {
	return Field{Name: name, Kind: XYBoxKind, Vector: []float64{minX, minY, maxX, maxY}, Stored: stored}
}

// XYPolygon constructs a planar Cartesian polygon with an implicit closing edge.
func XYPolygon(name string, points []CartesianPoint, stored bool) Field {
	values := make([]float64, 0, len(points)*2)
	for _, point := range points {
		values = append(values, point.X, point.Y)
	}
	return Field{Name: name, Kind: XYPolygonKind, Vector: values, Stored: stored}
}

// Document is one indexing input. IDs must be unique within an index.
type Document[ID comparable] struct {
	ID     ID
	Fields []Field
}

// FieldConfig configures one field. AnalyzeTokens supplies positioned analysis;
// Analyze is the backward-compatible consecutive-term form. Setting both is an
// error. When both are nil, Analyze defaults to bm25.UnicodeWords. Boost defaults
// to 1 and must be positive and finite. HNSW zero values use the hnsw defaults;
// Distance defaults to EuclideanDistance.
type FieldConfig struct {
	Analyze        Analyzer
	AnalyzeTokens  TokenAnalyzer
	Boost          float64
	M              int
	EfConstruction int
	Seed           uint64
	Distance       vector_search.Distance
	Storage        hnsw.Storage
	Quantizer      *vector_search.ProductQuantizer
	MaxMemoryBytes uint64
}

// Config controls scoring and field analysis. With no Config, K1=1.2 and
// B=0.75. A supplied Config requires positive finite K1 and B in [0,1].
// MaxExpansions limits dictionary or multi-phrase alternatives and defaults to
// 1024 when zero.
type Config struct {
	K1            float64
	B             float64
	Fields        map[string]FieldConfig
	MaxExpansions int
}

// DefaultConfig returns conventional BM25 parameters.
func DefaultConfig() Config { return Config{K1: 1.2, B: 0.75} }

type posting struct {
	document  int
	frequency int
	positions []int
	score     float64
}

type fieldData struct {
	name               string
	kind               FieldKind
	analyze            Analyzer
	analyzeTokens      TokenAnalyzer
	boost              float64
	postings           map[string][]posting
	topPostings        map[string][]int
	dictionary         []string
	dictionaryRunes    []int
	dictionaryASCII    []bool
	dictionaryAllASCII bool
	dictionaryAlphabet []byte
	present            []bool
	lengths            []int
	nextPosition       []int
	totalLength        int
	docCount           int
	averageLen         float64
	numbers            []numberEntry
	vectors            *hnsw.Index[int]
	vectorSegments     []vectorSegment
	multiVectors       map[int][][]float64
	multiANN           *hnsw.Index[int]
	multiANNDocs       []int
	multiANNSegments   []multiANNSegment
	spatial            *r_tree.Tree[int]
	spatialShapes      map[int][]Field
	spatialSegments    []spatialSegment
	vectorDim          int
	config             FieldConfig
	defaultAnalysis    bool
	scoreCache         *postingScoreCache
}

type vectorSegment struct {
	index     *hnsw.Index[int]
	documents []int
}

type multiANNSegment struct {
	index     *hnsw.Index[int]
	ordDocs   []int
	documents []int
}

type spatialSegment struct {
	tree      *r_tree.Tree[int]
	documents []int
}

type numberEntry struct {
	value    float64
	document int
}

type storedDocument[ID comparable] struct {
	id     ID
	fields []Field
}

// Index is an immutable search snapshot. A nil index behaves as empty for
// lexical queries and document iteration.
var indexGeneration atomic.Uint64

type Index[ID comparable] struct {
	generation    uint64
	documents     []storedDocument[ID]
	ids           map[ID]int
	fields        map[string]*fieldData
	k1            float64
	b             float64
	maxExpansions int
}

// New builds an immutable index. Construction is O(total analyzed tokens plus
// vector graph construction). Invalid fields, duplicate IDs, and invalid
// configuration return errors. Inputs, analyzer results, and vectors are copied.
func New[ID comparable](documents []Document[ID], options ...Config) (*Index[ID], error) {
	if len(options) > 1 {
		return nil, fmt.Errorf("%w: New accepts at most one Config", ErrInvalidConfig)
	}
	config := DefaultConfig()
	if len(options) == 1 {
		config = options[0]
	}
	if math.IsNaN(config.K1) || math.IsInf(config.K1, 0) || config.K1 <= 0 || math.IsNaN(config.B) || math.IsInf(config.B, 0) || config.B < 0 || config.B > 1 {
		return nil, fmt.Errorf("%w: K1 must be positive and finite and B must be in [0,1]", ErrInvalidConfig)
	}
	if config.MaxExpansions < 0 {
		return nil, fmt.Errorf("%w: negative MaxExpansions", ErrInvalidConfig)
	}
	if config.MaxExpansions == 0 {
		config.MaxExpansions = 1024
	}
	index := &Index[ID]{
		generation: indexGeneration.Add(1),
		documents:  make([]storedDocument[ID], len(documents)),
		ids:        make(map[ID]int, len(documents)),
		fields:     make(map[string]*fieldData),
		k1:         config.K1, b: config.B, maxExpansions: config.MaxExpansions,
	}
	fieldConfigs := make(map[string]FieldConfig, len(config.Fields))
	for name, fieldConfig := range config.Fields {
		if name == "" {
			return nil, fmt.Errorf("%w: empty configured field name", ErrInvalidConfig)
		}
		if fieldConfig.Analyze != nil && fieldConfig.AnalyzeTokens != nil {
			return nil, fmt.Errorf("%w: field %q sets both analyzers", ErrInvalidConfig, name)
		}
		if fieldConfig.Analyze == nil && fieldConfig.AnalyzeTokens == nil {
			fieldConfig.Analyze = bm25.UnicodeWords
		}
		if fieldConfig.Boost == 0 {
			fieldConfig.Boost = 1
		}
		if math.IsNaN(fieldConfig.Boost) || math.IsInf(fieldConfig.Boost, 0) || fieldConfig.Boost <= 0 {
			return nil, fmt.Errorf("%w: field %q has invalid boost", ErrInvalidConfig, name)
		}
		fieldConfigs[name] = fieldConfig
	}
	for number, document := range documents {
		if previous, exists := index.ids[document.ID]; exists {
			return nil, fmt.Errorf("%w %v at positions %d and %d", ErrDuplicateID, document.ID, previous, number)
		}
		index.ids[document.ID] = number
		index.documents[number].id = document.ID
		seenVectors := make(map[string]struct{})
		seenText := make(map[string]bool)
		for _, input := range document.Fields {
			if err := validateField(input); err != nil {
				return nil, fmt.Errorf("document %d: %w", number, err)
			}
			fieldConfig, configured := fieldConfigs[input.Name]
			if !configured {
				fieldConfig = FieldConfig{Analyze: bm25.UnicodeWords, Boost: 1}
			}
			field := index.fields[input.Name]
			if field == nil {
				field = &fieldData{
					name: input.Name, kind: input.Kind, analyze: fieldConfig.Analyze, analyzeTokens: fieldConfig.AnalyzeTokens,
					boost: fieldConfig.Boost, lengths: make([]int, len(documents)),
					present: make([]bool, len(documents)), nextPosition: make([]int, len(documents)), config: fieldConfig,
					defaultAnalysis: !configured,
				}
				if input.Kind == TextKind || input.Kind == KeywordKind {
					field.postings = make(map[string][]posting)
				}
				index.fields[input.Name] = field
			}
			if !compatibleFieldKinds(field.kind, input.Kind) {
				return nil, fmt.Errorf("document %d field %q: %w: inconsistent kinds", number, input.Name, ErrInvalidField)
			}
			if input.Stored {
				index.documents[number].fields = append(index.documents[number].fields, cloneField(input))
			}
			switch input.Kind {
			case TextKind, KeywordKind:
				field.present[number] = true
				if !seenText[input.Name] {
					field.docCount++
					seenText[input.Name] = true
				}
				if err := indexTextField(field, number, input); err != nil {
					return nil, fmt.Errorf("document %d field %q: %w", number, input.Name, err)
				}
			case Float64Kind:
				field.numbers = append(field.numbers, numberEntry{value: input.Number, document: number})
			case VectorKind:
				if _, exists := seenVectors[input.Name]; exists {
					return nil, fmt.Errorf("document %d field %q: %w: repeated vector", number, input.Name, ErrInvalidField)
				}
				seenVectors[input.Name] = struct{}{}
				if field.vectors == nil {
					dimension := len(input.Vector)
					field.vectorDim = dimension
					vectorIndex, err := hnsw.New[int](hnsw.Config{
						Dim: dimension, M: field.config.M, EfConstruction: field.config.EfConstruction,
						Distance: field.config.Distance, Seed: field.config.Seed, Storage: field.config.Storage,
						Quantizer: field.config.Quantizer, MaxMemoryBytes: field.config.MaxMemoryBytes,
					})
					if err != nil {
						return nil, fmt.Errorf("field %q: %w", input.Name, err)
					}
					field.vectors = vectorIndex
				}
				if err := field.vectors.Add(number, input.Vector); err != nil {
					return nil, fmt.Errorf("document %d field %q: %w", number, input.Name, err)
				}
			case MultiVectorKind:
				if field.multiVectors == nil {
					field.multiVectors = make(map[int][][]float64)
					field.vectorDim = len(input.Vector)
					multiIndex, err := hnsw.New[int](hnsw.Config{
						Dim: field.vectorDim, M: field.config.M, EfConstruction: field.config.EfConstruction,
						Distance: field.config.Distance, Seed: field.config.Seed, Storage: field.config.Storage,
						Quantizer: field.config.Quantizer, MaxMemoryBytes: field.config.MaxMemoryBytes,
					})
					if err != nil {
						return nil, fmt.Errorf("field %q: %w", input.Name, err)
					}
					field.multiANN = multiIndex
				}
				if len(input.Vector) != field.vectorDim {
					return nil, fmt.Errorf("document %d field %q: %w", number, input.Name, vector_search.ErrDimension)
				}
				field.multiVectors[number] = append(field.multiVectors[number], slices.Clone(input.Vector))
				ordinal := len(field.multiANNDocs)
				if err := field.multiANN.Add(ordinal, input.Vector); err != nil {
					return nil, fmt.Errorf("document %d field %q: %w", number, input.Name, err)
				}
				field.multiANNDocs = append(field.multiANNDocs, number)
			case GeoPointKind, GeoBoxKind, GeoPolygonKind, GeoSpherePolygonKind, XYPointKind, XYBoxKind, XYPolygonKind:
				if err := indexSpatialField(field, number, input); err != nil {
					return nil, fmt.Errorf("document %d field %q: %w", number, input.Name, err)
				}
			}
		}
	}
	for _, field := range index.fields {
		field.buildDictionary()
		if field.docCount != 0 {
			field.averageLen = float64(field.totalLength) / float64(field.docCount)
		}
		field.precomputeScores(config.K1, config.B)
		slices.SortStableFunc(field.numbers, func(a, b numberEntry) int {
			if a.value < b.value {
				return -1
			}
			if a.value > b.value {
				return 1
			}
			return a.document - b.document
		})
	}
	return index, nil
}

func validateField(field Field) error {
	if field.Name == "" {
		return fmt.Errorf("%w: empty name", ErrInvalidField)
	}
	switch field.Kind {
	case TextKind, KeywordKind:
		if field.Number != 0 || len(field.Vector) != 0 {
			return fmt.Errorf("%w: %q mixes string and numeric values", ErrInvalidField, field.Name)
		}
	case Float64Kind:
		if math.IsNaN(field.Number) || math.IsInf(field.Number, 0) || field.Text != "" || len(field.Vector) != 0 {
			return fmt.Errorf("%w: %q has an invalid number or mixed values", ErrInvalidField, field.Name)
		}
	case VectorKind, MultiVectorKind:
		if len(field.Vector) == 0 || field.Text != "" || field.Number != 0 {
			return fmt.Errorf("%w: %q has an empty vector or mixed values", ErrInvalidField, field.Name)
		}
		for _, value := range field.Vector {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return fmt.Errorf("%w: %q has a non-finite vector", ErrInvalidField, field.Name)
			}
		}
	case GeoPointKind, GeoBoxKind, GeoPolygonKind, GeoSpherePolygonKind, XYPointKind, XYBoxKind, XYPolygonKind:
		return validateGeoField(field)
	default:
		return fmt.Errorf("%w: %q has unknown kind %d", ErrInvalidField, field.Name, field.Kind)
	}
	return nil
}

type localPosting struct {
	frequency int
	positions []int
}

func indexTextField(field *fieldData, document int, input Field) error {
	local := make(map[string]*localPosting)
	position := field.nextPosition[document]
	if position != 0 {
		position++
	}
	lastPosition := position - 1
	count := 0
	add := func(term string, tokenPosition int) {
		if term == "" && input.Kind == TextKind {
			return
		}
		entry := local[term]
		if entry == nil {
			entry = &localPosting{}
			local[term] = entry
		}
		entry.frequency++
		entry.positions = append(entry.positions, tokenPosition)
		count++
	}
	if input.Kind == TextKind && field.analyzeTokens != nil {
		for index, token := range field.analyzeTokens(input.Text) {
			if token.PositionIncrement < 0 || index == 0 && token.PositionIncrement == 0 {
				return fmt.Errorf("%w: invalid position increment %d at token %d", ErrInvalidField, token.PositionIncrement, index)
			}
			lastPosition += token.PositionIncrement
			add(token.Term, lastPosition)
		}
	} else {
		tokens := []string{input.Text}
		if input.Kind == TextKind {
			tokens = field.analyze(input.Text)
		}
		for _, term := range tokens {
			lastPosition++
			add(term, lastPosition)
		}
	}
	for term, entry := range local {
		positions := entry.positions
		slices.Sort(positions)
		field.postings[term] = append(field.postings[term], posting{
			document: document, frequency: entry.frequency, positions: positions,
		})
	}
	if count != 0 {
		field.nextPosition[document] = lastPosition + 1
	}
	field.lengths[document] += count
	field.totalLength += count
	return nil
}

// Len returns the number of documents.
func (i *Index[ID]) Len() int {
	if i == nil {
		return 0
	}
	return len(i.documents)
}

// Document returns a caller-owned copy of the ID and stored fields. Unstored
// fields are omitted. The second result reports whether the ID exists.
func (i *Index[ID]) Document(id ID) (Document[ID], bool) {
	if i == nil {
		return Document[ID]{}, false
	}
	position, found := i.ids[id]
	if !found {
		return Document[ID]{}, false
	}
	document := i.documents[position]
	fields := make([]Field, len(document.fields))
	for position, field := range document.fields {
		fields[position] = cloneField(field)
	}
	return Document[ID]{ID: id, Fields: fields}, true
}

// All returns document IDs in indexing order.
func (i *Index[ID]) All() iter.Seq[ID] {
	return func(yield func(ID) bool) {
		if i == nil {
			return
		}
		for _, document := range i.documents {
			if !yield(document.id) {
				return
			}
		}
	}
}

func isVectorKind(kind FieldKind) bool {
	return kind == VectorKind || kind == MultiVectorKind
}

func isSpatialKind(kind FieldKind) bool {
	return isGeoKind(kind) || kind == XYPointKind || kind == XYBoxKind || kind == XYPolygonKind
}

func isGeoKind(kind FieldKind) bool {
	return kind == GeoPointKind || kind == GeoBoxKind || kind == GeoPolygonKind || kind == GeoSpherePolygonKind
}

func compatibleFieldKinds(a, b FieldKind) bool {
	return a == b || isGeoKind(a) && isGeoKind(b) || !isGeoKind(a) && !isGeoKind(b) && isSpatialKind(a) && isSpatialKind(b)
}

func cloneField(field Field) Field {
	field.Vector = slices.Clone(field.Vector)
	return field
}

func (f *fieldData) buildDictionary() {
	if f.postings == nil {
		return
	}
	f.dictionary = make([]string, 0, len(f.postings))
	for term := range f.postings {
		f.dictionary = append(f.dictionary, term)
	}
	slices.Sort(f.dictionary)
	f.dictionaryRunes = make([]int, len(f.dictionary))
	f.dictionaryASCII = make([]bool, len(f.dictionary))
	f.dictionaryAllASCII = true
	for index, term := range f.dictionary {
		f.dictionaryRunes[index] = utf8.RuneCountInString(term)
		f.dictionaryASCII[index] = asciiString(term)
		f.dictionaryAllASCII = f.dictionaryAllASCII && f.dictionaryASCII[index]
	}
	if f.dictionaryAllASCII {
		alphabet := make(map[byte]struct{})
		for _, term := range f.dictionary {
			for index := range len(term) {
				alphabet[term[index]] = struct{}{}
			}
		}
		f.dictionaryAlphabet = make([]byte, 0, len(alphabet))
		for value := range alphabet {
			f.dictionaryAlphabet = append(f.dictionaryAlphabet, value)
		}
		slices.Sort(f.dictionaryAlphabet)
	}
}

func (f *fieldData) terms(text string) []string {
	if f.analyzeTokens != nil {
		return analysis.Terms(f.analyzeTokens(text))
	}
	return f.analyze(text)
}

func (f *fieldData) positionedPhrase(text string) ([]PhrasePosition, error) {
	if f.analyzeTokens == nil {
		terms := nonemptyTerms(f.analyze(text))
		levels := make([]PhrasePosition, len(terms))
		for position, term := range terms {
			levels[position] = PhrasePosition{Position: position, Terms: []string{term}}
		}
		return levels, nil
	}
	var levels []PhrasePosition
	position := -1
	for index, token := range f.analyzeTokens(text) {
		if token.PositionIncrement < 0 || index == 0 && token.PositionIncrement == 0 {
			return nil, fmt.Errorf("%w: invalid first or negative position increment", ErrInvalidQuery)
		}
		position += token.PositionIncrement
		if token.Term == "" {
			continue
		}
		if token.PositionIncrement == 0 && len(levels) != 0 {
			last := &levels[len(levels)-1]
			last.Terms = append(last.Terms, token.Term)
		} else {
			levels = append(levels, PhrasePosition{Position: position, Terms: []string{token.Term}})
		}
	}
	return levels, nil
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/pschlump/pluto/hnsw"
	"github.com/pschlump/pluto/vector_search"
)

func sortedVectorIDs(hits []VectorHit[int]) []int {
	ids := make([]int, len(hits))
	for position, hit := range hits {
		ids[position] = hit.ID
	}
	slices.Sort(ids)
	return ids
}

func TestFilteredVectorSearchUsesExactFallback(t *testing.T) {
	documents := make([]Document[int], 6)
	for number := range documents {
		category := "odd"
		if number%2 == 0 {
			category = "even"
		}
		documents[number] = Document[int]{ID: number, Fields: []Field{
			Vector("v", []float64{float64(number)}, false), Keyword("category", category, false),
		}}
	}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.FilteredVectorSearch(context.Background(), "v", []float64{0}, Term("category", "even"), 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sortedVectorIDs(hits), []int{0, 2}; !slices.Equal(got, want) {
		t.Fatalf("filtered vector IDs = %v, want %v", got, want)
	}
	hits, err = index.FilteredVectorSearch(context.Background(), "v", []float64{5}, Term("category", "odd"), 3, 0)
	if err != nil || len(hits) != 3 {
		t.Fatalf("exact small filter = %v, %v", hits, err)
	}
	if _, err := index.FilteredVectorSearch(context.Background(), "v", []float64{1, 2}, Term("category", "missing"), 2, 0); !errors.Is(err, hnsw.ErrDimension) {
		t.Fatalf("empty filtered dimension error = %v", err)
	}
}

func TestFilteredVectorTraversalAvoidsExactFallback(t *testing.T) {
	const count = 1000
	documents := make([]Document[int], count)
	for number := range documents {
		category := "odd"
		if number%2 == 0 {
			category = "even"
		}
		documents[number] = Document[int]{ID: number, Fields: []Field{
			Vector("v", []float64{float64(number)}, false), Keyword("category", category, false),
		}}
	}
	distanceCalls := 0
	index, err := New(documents, Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{
		"v": {Seed: 42, Distance: func(a, b []float64) (float64, error) {
			distanceCalls++
			return vector_search.EuclideanDistance(a, b)
		}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	distanceCalls = 0
	hits, err := index.FilteredVectorSearch(context.Background(), "v", []float64{501}, Term("category", "even"), 5, 10)
	if err != nil || len(hits) != 5 {
		t.Fatalf("filtered hits = %v, %v", hits, err)
	}
	want := []int{500, 502, 498, 504, 496}
	for position, hit := range hits {
		if hit.ID != want[position] {
			t.Fatalf("filtered hits = %v, want %v", hits, want)
		}
	}
	if distanceCalls >= count {
		t.Fatalf("filtered traversal used exact fallback: %d distance calls", distanceCalls)
	}
}

func TestVectorRecallAndDotProduct(t *testing.T) {
	index, err := New(benchmarkDocuments(200))
	if err != nil {
		t.Fatal(err)
	}
	queries := [][]float64{benchmarkVector(1), benchmarkVector(50), benchmarkVector(199)}
	recall, err := index.VectorRecall("embedding", queries, 10, 100)
	if err != nil || recall < 0 || recall > 1 {
		t.Fatalf("recall = %g, %v", recall, err)
	}
	for _, test := range []struct {
		a, b []float64
		want float64
	}{
		{a: []float64{1, 0}, b: []float64{1, 0}, want: 0.5},
		{a: []float64{-1}, b: []float64{1}, want: 2},
		{a: []float64{0, 0}, b: []float64{9, 9}, want: 1},
	} {
		got, err := vector_search.DotProductDistance(test.a, test.b)
		if err != nil || got != test.want {
			t.Errorf("DotProductDistance(%v,%v) = %g, %v; want %g", test.a, test.b, got, err, test.want)
		}
	}
}

func TestMultiVectorLateInteractionAndPersistence(t *testing.T) {
	documents := []Document[string]{
		{ID: "one", Fields: []Field{MultiVector("mv", []float64{0, 0}, true), MultiVector("mv", []float64{10, 10}, true)}},
		{ID: "two", Fields: []Field{MultiVector("mv", []float64{2, 0}, true)}},
	}
	index, err := New(documents)
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.LateInteractionSearch("mv", [][]float64{{1, 0}, {9, 10}}, 2)
	if err != nil || len(hits) != 2 || hits[0].ID != "one" || hits[0].Distance != 2 {
		t.Fatalf("late interaction = %#v, %v", hits, err)
	}

	config := WriterConfig[string]{Directory: t.TempDir(), IDs: StringIDCodec()}
	writer, err := NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	writer.AddBlock(documents)
	if err := writer.Commit(); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	writer, err = NewWriter(config)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	searcher, _ := NewSearcher(writer)
	hits, err = searcher.LateInteractionSearch("mv", [][]float64{{1, 0}}, 1)
	if err != nil || len(hits) != 1 || hits[0].ID != "one" {
		t.Fatalf("persisted late interaction = %#v, %v", hits, err)
	}
}

func spatialDocuments() []Document[string] {
	return []Document[string]{
		{ID: "point", Fields: []Field{GeoPoint("where", 39.7392, -104.9903, true)}},
		{ID: "box", Fields: []Field{GeoBox("where", 30, -110, 45, -95, true)}},
		{ID: "polygon", Fields: []Field{GeoPolygon("where", []Point{
			{Latitude: 0, Longitude: 0}, {Latitude: 0, Longitude: 10},
			{Latitude: 10, Longitude: 10}, {Latitude: 10, Longitude: 0},
		}, true)}},
	}
}

func TestSpatialQueriesAndValidation(t *testing.T) {
	index, err := New(spatialDocuments())
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.GeoWithin("where", 35, -106, 42, -100, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := sortedStringHits(hits), []string{"box", "point"}; !slices.Equal(got, want) {
		t.Fatalf("GeoWithin = %v, want %v", got, want)
	}
	for _, query := range []struct {
		minLat, minLon, maxLat, maxLon float64
	}{
		{2, 2, 3, 3},     // box contained by polygon
		{-5, -5, 15, 15}, // box contains polygon
		{-5, 8, 5, 15},   // edge crossing and containment
	} {
		hits, err := index.GeoWithin("where", query.minLat, query.minLon, query.maxLat, query.maxLon, 10)
		if err != nil || len(hits) != 1 || hits[0].ID != "polygon" {
			t.Errorf("polygon box %+v = %v, %v", query, hits, err)
		}
	}
	hits, err = index.GeoContainsPoint("where", 10, 5, 10)
	if err != nil || len(hits) != 1 || hits[0].ID != "polygon" {
		t.Fatalf("polygon boundary = %v, %v", hits, err)
	}
	crossing, err := New([]Document[int]{{ID: 1, Fields: []Field{GeoBox("where", 0, 170, 10, -170, false)}}})
	if err != nil {
		t.Fatal(err)
	}
	crossingHits, err := crossing.GeoWithin("where", 1, 175, 5, -175, 10)
	if err != nil || len(crossingHits) != 1 {
		t.Fatalf("antimeridian crossing = %v, %v", crossingHits, err)
	}
}

func TestSpatialDeletionThroughMerge(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	writer.AddBlock(spatialDocuments())
	searcher, _ := NewSearcher(writer)
	writer.Delete("polygon")
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	hits, err := searcher.Index().GeoContainsPoint("where", 5, 5, 10)
	if err != nil || len(hits) != 0 {
		t.Fatalf("deleted polygon = %v, %v", hits, err)
	}
}

func TestSphericalAndCartesianGeometry(t *testing.T) {
	spherical, err := New([]Document[int]{{ID: 1, Fields: []Field{GeoSpherePolygon("where", []Point{
		{Latitude: 0, Longitude: 0}, {Latitude: 0, Longitude: 10},
		{Latitude: 10, Longitude: 10}, {Latitude: 10, Longitude: 0},
	}, false)}}})
	if err != nil {
		t.Fatal(err)
	}
	if hits, err := spherical.GeoContainsPoint("where", 5, 5, 10); err != nil || len(hits) != 1 {
		t.Fatalf("spherical containment = %v, %v", hits, err)
	}
	if hits, err := spherical.GeoContainsPoint("where", 15, 5, 10); err != nil || len(hits) != 0 {
		t.Fatalf("spherical exclusion = %v, %v", hits, err)
	}

	cartesian, err := New([]Document[int]{
		{ID: 1, Fields: []Field{XYPoint("where", 2, 2, false)}},
		{ID: 2, Fields: []Field{XYBox("where", 0, 0, 5, 5, false)}},
		{ID: 3, Fields: []Field{XYPolygon("where", []CartesianPoint{{X: 10, Y: 10}, {X: 10, Y: 15}, {X: 15, Y: 15}, {X: 15, Y: 10}}, false)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if hits, err := cartesian.CartesianWithin("where", 1, 1, 3, 3, 10); err != nil || len(hits) != 2 {
		t.Fatalf("CartesianWithin = %v, %v", hits, err)
	}
	if hits, err := cartesian.CartesianContainsPoint("where", 12, 12, 10); err != nil || len(hits) != 1 || hits[0].ID != 3 {
		t.Fatalf("CartesianContainsPoint = %v, %v", hits, err)
	}
}

func TestLateInteractionApproxAfterMerge(t *testing.T) {
	writer, err := NewWriter(WriterConfig[string]{})
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	writer.AddBlock([]Document[string]{
		{ID: "one", Fields: []Field{MultiVector("mv", []float64{0, 0}, false), MultiVector("mv", []float64{10, 10}, false)}},
	})
	searcher, _ := NewSearcher(writer)
	writer.Add(Document[string]{ID: "two", Fields: []Field{MultiVector("mv", []float64{2, 0}, false)}})
	if err := searcher.Refresh(); err != nil {
		t.Fatal(err)
	}
	hits, err := searcher.LateInteractionApprox("mv", [][]float64{{1, 0}}, 2, 10, 100)
	if err != nil || len(hits) != 2 || hits[0].ID != "one" {
		t.Fatalf("approx late interaction = %v, %v", hits, err)
	}
}

func TestSearchCompactVectorField(t *testing.T) {
	index, err := New([]Document[int]{
		{ID: 1, Fields: []Field{Vector("v", []float64{0, 0}, false)}},
		{ID: 2, Fields: []Field{Vector("v", []float64{1, 1}, false)}},
	}, Config{K1: 1.2, B: 0.75, Fields: map[string]FieldConfig{"v": {Storage: hnsw.Float32Storage}}})
	if err != nil {
		t.Fatal(err)
	}
	hits, err := index.VectorSearch("v", []float64{1, 1}, 1, 100)
	if err != nil || len(hits) != 1 || hits[0].ID != 2 {
		t.Fatalf("compact vector search = %v, %v", hits, err)
	}
}

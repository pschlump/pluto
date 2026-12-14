/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package main

import (
	"math"
	"testing"
	"time"
)

func TestSampleMetric(t *testing.T) {
	values := []float64{4, 1, 3, 2}
	result := sampleMetric(values)
	if result.Mean != 2.5 || result.P50 != 2 || result.P95 != 4 || result.P99 != 4 || result.Min != 1 || result.Max != 4 {
		t.Fatalf("sampleMetric() = %#v", result)
	}
	if got := durationMetric([]time.Duration{1500 * time.Nanosecond}).Mean; got != 1.5 {
		t.Fatalf("duration mean = %g µs, want 1.5", got)
	}
	if !math.IsNaN(percentile(nil, 50)) || !math.IsNaN(percentile([]float64{1}, 101)) {
		t.Fatal("invalid percentile input did not return NaN")
	}
}

func TestLatencyCollector(t *testing.T) {
	collector := newLatencyCollector(10, 42)
	for position := 1; position <= 100; position++ {
		collector.add(time.Duration(position) * time.Microsecond)
	}
	if collector.count != 100 || len(collector.samples) != 10 || collector.total != 5050 {
		t.Fatalf("collector state = %#v", collector)
	}
	result := combineLatencyCollectors([]*latencyCollector{collector})
	if result.Operations != 100 || result.Mean != 50.5 || result.Min != 1 || result.Max != 100 {
		t.Fatalf("collector metric = %#v", result)
	}
}

func TestBenchmarkCorpus(t *testing.T) {
	if got := expectedCommonTerms(10000); got != 5001 {
		t.Fatalf("common terms = %d, want 5001", got)
	}
	if got := benchmarkVector(17); len(got) != 16 {
		t.Fatalf("vector dimensions = %d, want 16", len(got))
	}
	documents := benchmarkDocuments(17)
	if len(documents) != 17 || documents[16].ID != 16 || len(documents[0].Fields) != 3 {
		t.Fatalf("unexpected generated corpus: %#v", documents)
	}
}

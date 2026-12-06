/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadJavaReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "java.json")
	contents := `[
	  {
	    "benchmark": "search.bench.LuceneWorkloadBenchmark.queryPhrase",
	    "primaryMetric": {
	      "score": 0.052,
	      "scoreUnit": "ms/op",
	      "scorePercentiles": {"0.0": 0.040, "50.0": 0.051, "95.0": 0.070, "99.0": 0.090, "100.0": 0.120}
	    },
	    "secondaryMetrics": {}
	  },
	  {
	    "benchmark": "search.bench.LuceneWorkloadBenchmark.concurrent",
	    "primaryMetric": {"score": 1, "scoreUnit": "us/op", "scorePercentiles": {}},
	    "secondaryMetrics": {
	      "concurrentReader": {"score": 7, "scoreUnit": "us/op", "scorePercentiles": {"50.0": 6, "95.0": 10, "99.0": 12}},
	      "concurrentReader:p0.50": {"score": 6, "scoreUnit": "us/op", "scorePercentiles": {}},
	      "p0.50": {"score": 6, "scoreUnit": "us/op", "scorePercentiles": {}}
	    }
	  }
	]`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	result, err := readJavaReport(path)
	if err != nil {
		t.Fatal(err)
	}
	phrase := result.Metrics["query.phrase"]
	if phrase.Mean != 52 || phrase.P95 != 70 || phrase.P99 != 90 {
		t.Fatalf("phrase metric = %#v", phrase)
	}
	if result.Metrics["concurrent.reader"].Mean != 7 {
		t.Fatalf("concurrent metrics = %#v", result.Metrics)
	}
	if _, exists := result.Metrics["concurrent"]; exists {
		t.Fatal("group aggregate should be omitted when secondary metrics exist")
	}
	if _, exists := result.Metrics["p0.50"]; exists {
		t.Fatal("JMH auxiliary percentile metrics should be omitted")
	}
	if _, exists := result.Metrics["concurrentReader:p0.50"]; exists {
		t.Fatal("JMH per-thread percentile metrics should be omitted")
	}
}

func TestPeakRSS(t *testing.T) {
	directory := t.TempDir()
	macPath := filepath.Join(directory, "mac.time")
	if err := os.WriteFile(macPath, []byte("  10485760 maximum resident set size\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := peakRSS(macPath); err != nil || got != 10485760 {
		t.Fatalf("macOS RSS = %g, %v", got, err)
	}
	linuxPath := filepath.Join(directory, "linux.time")
	if err := os.WriteFile(linuxPath, []byte("Maximum resident set size (kbytes): 10240\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := peakRSS(linuxPath); err != nil || got != 10485760 {
		t.Fatalf("Linux RSS = %g, %v", got, err)
	}
}

func TestMedian(t *testing.T) {
	if got := median([]float64{4, 1, 3, 2}); got != 2.5 {
		t.Fatalf("median = %g, want 2.5", got)
	}
	if got := displayUnit(aggregate{values: []metric{{Mean: 1500}}}); got != "ms" {
		t.Fatalf("display unit = %q, want ms", got)
	}
}

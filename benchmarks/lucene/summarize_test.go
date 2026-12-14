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

func TestParseBenchmarkSamples(t *testing.T) {
	directory := t.TempDir()
	goPath := filepath.Join(directory, "go.txt")
	goOutput := "BenchmarkLuceneTerm-14 100 9000 ns/op 720 B/op 4 allocs/op\n" +
		"BenchmarkLuceneTerm-14 100 11000 ns/op 720 B/op 4 allocs/op\n"
	if err := os.WriteFile(goPath, []byte(goOutput), 0o600); err != nil {
		t.Fatal(err)
	}
	goResults, err := parseGo(goPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(goResults["BenchmarkLuceneTerm"]) != 2 || goResults["BenchmarkLuceneTerm"][0].micros != 9 || goResults["BenchmarkLuceneTerm"][0].allocByte != 720 {
		t.Fatalf("Go results = %#v", goResults)
	}

	jmhPath := filepath.Join(directory, "jmh.txt")
	jmhOutput := "# Benchmark: search.bench.LuceneBenchmark.term\n# Fork: 1 of 2\n" +
		"Iteration 1: 90 ops/ms\nIteration 2: 110 ops/ms\n" +
		"# Fork: 2 of 2\nIteration 1: 40 ops/ms\nIteration 2: 60 ops/ms\n"
	if err := os.WriteFile(jmhPath, []byte(jmhOutput), 0o600); err != nil {
		t.Fatal(err)
	}
	jmhResults, err := parseJMH(jmhPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(jmhResults["LuceneBenchmark.term"]) != 2 || jmhResults["LuceneBenchmark.term"][0].micros != 10 || jmhResults["LuceneBenchmark.term"][1].micros != 20 {
		t.Fatalf("JMH results = %#v", jmhResults)
	}
}

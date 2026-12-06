/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBudgetCheck(t *testing.T) {
	directory := t.TempDir()
	report := report{
		Documents: 100, Architecture: runtime.GOARCH, SteadyRSSBytes: 10 << 20,
		Metrics: map[string]metric{"query.common": {Mean: 2, P95: 3, P99: 4}},
	}
	contents, _ := json.Marshal(report)
	if err := os.WriteFile(filepath.Join(directory, "go-1.json"), contents, 0o600); err != nil {
		t.Fatal(err)
	}
	limits := budget{
		Architecture: runtime.GOARCH, Documents: 100, MaxSteadyRSSMiB: 11,
		Metrics: map[string]limit{"query.common": {MaxMeanMicros: 2, MaxP95Micros: 3, MaxP99Micros: 4}},
	}
	path := filepath.Join(t.TempDir(), "budget.json")
	contents, _ = json.Marshal(limits)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := check(directory, path); err != nil {
		t.Fatal(err)
	}
	limits.Metrics["query.common"] = limit{MaxMeanMicros: 1}
	contents, _ = json.Marshal(limits)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := check(directory, path); err == nil {
		t.Fatal("regression budget did not fail")
	}
}

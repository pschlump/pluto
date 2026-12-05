package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltInSearchAndExplain(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"lexical", "search"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "bm25") {
		t.Fatalf("output=%q", stdout.String())
	}
	stdout.Reset()
	if code := run([]string{"-explain", "graphs", "shortest", "paths"}, &stdout, &stderr); code != 0 {
		t.Fatalf("explain exit=%d stderr=%s", code, stderr.String())
	}
	for _, expected := range []string{"graphs", `"shortest" tf=1`, `"paths" tf=1`} {
		if !strings.Contains(stdout.String(), expected) {
			t.Fatalf("explanation %q lacks %q", stdout.String(), expected)
		}
	}
}

func TestDirectoryAndUsage(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "one.txt"), []byte("unique searchable text"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-dir", directory, "unique"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "one.txt") {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Fatalf("empty query exit=%d", code)
	}
}

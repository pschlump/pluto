package aho_corasick_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/pschlump/pluto/aho_corasick"
)

var benchmarkPatterns = func() []string {
	patterns := make([]string, 100)
	for n := range patterns {
		patterns[n] = fmt.Sprintf("keyword-%d", n)
	}
	return patterns
}()

var benchmarkText = strings.Repeat("ordinary text without a signature; ", 1000) + "keyword-99"

func BenchmarkFindAllString(b *testing.B) {
	matcher, err := aho_corasick.Compile(benchmarkPatterns)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		if !matcher.Contains(benchmarkText) {
			b.Fatal("not found")
		}
	}
}

func BenchmarkRepeatedIndex(b *testing.B) {
	for b.Loop() {
		found := false
		for _, pattern := range benchmarkPatterns {
			if strings.Contains(benchmarkText, pattern) {
				found = true
			}
		}
		if !found {
			b.Fatal("not found")
		}
	}
}

func BenchmarkRepeatedNaiveSearch(b *testing.B) {
	text := []byte(benchmarkText)
	for b.Loop() {
		matches := 0
		for _, pattern := range benchmarkPatterns {
			for offset := 0; offset+len(pattern) <= len(text); offset++ {
				if bytes.Equal(text[offset:offset+len(pattern)], []byte(pattern)) {
					matches++
				}
			}
		}
		if matches != 2 {
			b.Fatalf("matches=%d", matches)
		}
	}
}

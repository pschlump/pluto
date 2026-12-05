package aho_corasick_test

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"sort"
	"testing"

	"github.com/pschlump/pluto/aho_corasick"
)

func naiveMatches(patterns []string, text []byte) []aho_corasick.Match {
	var result []aho_corasick.Match
	for patternIndex, pattern := range patterns {
		for start := 0; start+len(pattern) <= len(text); start++ {
			if bytes.Equal(text[start:start+len(pattern)], []byte(pattern)) {
				result = append(result, aho_corasick.Match{Pattern: patternIndex, Start: start, End: start + len(pattern)})
			}
		}
	}
	sort.Slice(result, func(a, b int) bool {
		if result[a].End != result[b].End {
			return result[a].End < result[b].End
		}
		if result[a].Start != result[b].Start {
			return result[a].Start < result[b].Start
		}
		return result[a].Pattern < result[b].Pattern
	})
	return result
}

func TestDifferentialNaiveOracle(t *testing.T) {
	for _, alphabet := range [][]byte{{'a', 'b', 'c'}, {0, 1, 255}} {
		rng := rand.New(rand.NewPCG(42, uint64(alphabet[0])+1))
		for trial := 0; trial < 250; trial++ {
			patterns := make([]string, rng.IntN(10))
			for n := range patterns {
				pattern := make([]byte, 1+rng.IntN(7))
				for offset := range pattern {
					pattern[offset] = alphabet[rng.IntN(len(alphabet))]
				}
				patterns[n] = string(pattern)
			}
			text := make([]byte, rng.IntN(50))
			for offset := range text {
				text[offset] = alphabet[rng.IntN(len(alphabet))]
			}
			matcher, err := aho_corasick.Compile(patterns)
			if err != nil {
				t.Fatal(err)
			}
			want := naiveMatches(patterns, text)
			got := collectBytes(matcher, text)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("trial=%d patterns=%q text=%v\ngot=%v\nwant=%v", trial, patterns, text, got, want)
			}
			stream := matcher.NewStream()
			var streamed []aho_corasick.Match
			for len(text) > 0 {
				chunk := 1 + rng.IntN(len(text))
				streamed = append(streamed, stream.Write(text[:chunk])...)
				text = text[chunk:]
			}
			if !reflect.DeepEqual(streamed, want) {
				t.Fatalf("stream trial=%d got=%v want=%v", trial, streamed, want)
			}
		}
	}
}

func collectBytes(matcher *aho_corasick.Matcher, text []byte) []aho_corasick.Match {
	var result []aho_corasick.Match
	for match := range matcher.FindAll(text) {
		result = append(result, match)
	}
	return result
}

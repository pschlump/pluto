/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"testing"

	"github.com/pschlump/pluto/analysis"
)

func FuzzParseQuery(f *testing.F) {
	for _, input := range []string{"quick AND (brown OR fox)", `body:"quick fox"`, `rating:[-1 TO 10]`, `body:car*~1`, `(`, `"`} {
		f.Add(input)
	}
	index := resultsFixture(f)
	f.Fuzz(func(t *testing.T, input string) {
		query, err := ParseQuery("title", input)
		if err == nil {
			_, _ = index.Search(query, 2)
		}
	})
}

func FuzzAnalysisPipeline(f *testing.F) {
	for _, input := range []string{"The quick foxes", "Crème brûlée", "\x00\xff", "a b c"} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		tokens := analysis.Standard().Analyze(input)
		for _, token := range tokens {
			if token.StartOffset < 0 || token.EndOffset > len(input) || token.StartOffset >= token.EndOffset {
				t.Fatalf("invalid token offsets: %#v", token)
			}
		}
	})
}

func FuzzWildcard(f *testing.F) {
	for _, input := range []string{"car*", "ca?e", `car\*`, "[", `\`, "é*"} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input string) {
		_, _ = wildcardRegexp(input)
	})
}

func FuzzSnapshotDocumentDecode(f *testing.F) {
	for _, input := range [][]byte{nil, {}, {1, 2, 3}, []byte("snapshot")} {
		f.Add(input)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		writer := &Writer[string]{ids: StringIDCodec()}
		decoder := binaryDecoder{data: input}
		_, _ = writer.decodeDocumentBody(&decoder)
	})
}

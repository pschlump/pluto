/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/pschlump/pluto/analysis"
	"github.com/pschlump/pluto/edit_distance"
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
		matcher := compileWildcard(input)
		reference, err := wildcardRegexp(input)
		if err != nil {
			t.Fatal(err)
		}
		for _, term := range []string{"", "car", "café", "a*b?c\\d", "\xff"} {
			if got, want := matcher.match(term), reference.MatchString(term); got != want {
				t.Fatalf("pattern %q term %q: got %t, want %t", input, term, got, want)
			}
		}
	})
}

func FuzzFuzzyMatcher(f *testing.F) {
	for _, seed := range [][2]string{{"serch", "search"}, {"café", "cafe"}, {"", ""}, {"a😀", "😀a"}, {"\xff", "\xfe"}} {
		f.Add(seed[0], seed[1])
	}
	field := &fieldData{postings: make(map[string][]posting)}
	for _, value := range []string{"", "a", "ab", "ba", "abc", "car", "care", "search", "serch"} {
		field.postings[value] = []posting{{}}
	}
	field.buildDictionary()
	f.Fuzz(func(t *testing.T, query, term string) {
		if len(query) > 2048 || len(term) > 2048 || utf8.RuneCountInString(query) > 70 || utf8.RuneCountInString(term) > 70 {
			t.Skip()
		}
		matcher := newFuzzyMatcher(query)
		termLength := utf8.RuneCountInString(term)
		for limit := 0; limit <= 2; limit++ {
			want := edit_distance.Runes(query, term) <= limit
			if got := matcher.within(term, termLength, limit); got != want {
				t.Fatalf("query %q term %q limit %d: got %t, want %t", query, term, limit, got, want)
			}
		}
		if asciiString(query) {
			got := expandOneEditASCII(field, query)
			var want []string
			for _, candidate := range field.dictionary {
				if edit_distance.Runes(query, candidate) <= 1 {
					want = append(want, candidate)
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("generated query %q: got %q, want %q", query, got, want)
			}
		}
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

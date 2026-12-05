/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package aho_corasick_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/pschlump/pluto/aho_corasick"
)

func TestCompileAndMetadata(t *testing.T) {
	if _, err := aho_corasick.Compile([]string{"ok", ""}); err == nil {
		t.Fatal("empty pattern accepted")
	}
	matcher, err := aho_corasick.Compile([]string{"a", "a", "bc"})
	if err != nil {
		t.Fatal(err)
	}
	if matcher.Len() != 3 || !matcher.Contains("bc") || matcher.Contains("x") {
		t.Fatal("bad matcher metadata/search")
	}
	if pattern, found := matcher.Pattern(-1); found || pattern != "" {
		t.Fatal("negative pattern index accepted")
	}
	patterns := matcher.Patterns()
	patterns[0] = "changed"
	if pattern, _ := matcher.Pattern(0); pattern != "a" {
		t.Fatal("Patterns aliases matcher")
	}
	var nilMatcher *aho_corasick.Matcher
	if nilMatcher.Len() != 0 || nilMatcher.Contains("a") || len(slices.Collect(nilMatcher.FindAllString("a"))) != 0 {
		t.Fatal("nil matcher contract")
	}
	var zero aho_corasick.Matcher
	if zero.Contains("a") {
		t.Fatal("zero matcher matched")
	}
}

func TestLazyFindAndEarlyStop(t *testing.T) {
	matcher, err := aho_corasick.Compile([]string{"aa", "a"})
	if err != nil {
		t.Fatal(err)
	}
	first, found := matcher.Find("aaaa")
	if !found || first.Pattern != 1 || first.Start != 0 || first.End != 1 {
		t.Fatalf("first=%+v found=%t", first, found)
	}
	var matches []aho_corasick.Match
	for match := range matcher.FindAllString("aaaa") {
		matches = append(matches, match)
		if len(matches) == 2 {
			break
		}
	}
	if len(matches) != 2 {
		t.Fatal("early stop did not stop")
	}
	if got := slices.Collect(matcher.FindAllString("aa")); len(got) != 3 {
		t.Fatalf("iterator retained state after early stop: %v", got)
	}
}

func TestStreamBoundariesAndReset(t *testing.T) {
	matcher, err := aho_corasick.Compile([]string{"abcde", "cd", "e"})
	if err != nil {
		t.Fatal(err)
	}
	whole := slices.Collect(matcher.FindAllString("xxabcdecd"))
	for split := 0; split <= len("xxabcdecd"); split++ {
		stream := matcher.NewStream()
		var got []aho_corasick.Match
		got = append(got, stream.Write([]byte("xxabcdecd")[:split])...)
		got = append(got, stream.Write([]byte("xxabcdecd")[split:])...)
		if !reflect.DeepEqual(got, whole) {
			t.Fatalf("split=%d got=%v want=%v", split, got, whole)
		}
		stream.Reset()
		if got := stream.Write([]byte("abcde")); len(got) != 3 || got[0].Start != 2 || got[1].Start != 0 || got[2].End != 5 {
			t.Fatalf("reset matches=%v", got)
		}
	}
	var nilStream *aho_corasick.Stream
	if nilStream.Write([]byte("x")) != nil {
		t.Fatal("nil stream")
	}
}

func TestEmptyPatternSet(t *testing.T) {
	matcher, err := aho_corasick.Compile(nil)
	if err != nil {
		t.Fatal(err)
	}
	if matcher.Contains("anything") || len(matcher.NewStream().Write([]byte("anything"))) != 0 {
		t.Fatal("empty automaton matched")
	}
}

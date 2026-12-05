/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package aho_corasick_test

import (
	"fmt"

	"github.com/pschlump/pluto/aho_corasick"
)

func Example() {
	matcher, err := aho_corasick.Compile([]string{"error", "timeout", "503"})
	if err != nil {
		panic(err)
	}
	for match := range matcher.FindAllString("timeout after 30s: error 503") {
		fmt.Printf("pattern=%d [%d:%d]\n", match.Pattern, match.Start, match.End)
	}
	// Output:
	// pattern=1 [0:7]
	// pattern=0 [19:24]
	// pattern=2 [25:28]
}

func ExampleMatcher_FindAllString() {
	matcher, err := aho_corasick.Compile([]string{"he", "she", "hers", "she"})
	if err != nil {
		panic(err)
	}
	for match := range matcher.FindAllString("ushers") {
		pattern, _ := matcher.Pattern(match.Pattern)
		fmt.Printf("%d:%s:[%d:%d]\n", match.Pattern, pattern, match.Start, match.End)
	}
	// Output:
	// 1:she:[1:4]
	// 3:she:[1:4]
	// 0:he:[2:4]
	// 2:hers:[2:6]
}

func ExampleStream_Write() {
	matcher, err := aho_corasick.Compile([]string{"needle"})
	if err != nil {
		panic(err)
	}
	stream := matcher.NewStream()
	fmt.Println(stream.Write([]byte("a ne")))
	fmt.Println(stream.Write([]byte("edle and needle")))
	// Output:
	// []
	// [{0 2 8} {0 13 19}]
}

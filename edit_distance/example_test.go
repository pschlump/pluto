package edit_distance_test

import (
	"fmt"

	"github.com/pschlump/pluto/edit_distance"
)

func ExampleRunes() {
	fmt.Println(edit_distance.Runes("kitten", "sitting"))
	fmt.Println(edit_distance.Runes("café", "cafe"))
	// Output:
	// 3
	// 1
}

func ExampleBytes() {
	fmt.Println(edit_distance.Bytes([]byte{0, 1, 2}, []byte{0, 2}))
	fmt.Println(edit_distance.ByteStrings("aaa", "aaaa"))
	// Output:
	// 1
	// 1
}

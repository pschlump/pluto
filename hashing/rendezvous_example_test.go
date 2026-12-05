package hashing_test

import (
	"fmt"

	"github.com/pschlump/pluto/hashing"
)

func ExampleRendezvousString() {
	nodes := []string{"cache-a.example", "cache-b.example", "cache-c.example"}
	index := hashing.RendezvousString("user:42", nodes, hashing.Murmur3_128())
	fmt.Println(index >= 0, nodes[index])
	fmt.Println(hashing.RendezvousString("user:42", nil, hashing.Murmur3_128()))
	// Output:
	// true cache-b.example
	// -1
}

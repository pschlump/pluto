package cuckoo_filter_test

import (
	"fmt"

	"github.com/pschlump/pluto/cuckoo_filter"
	"github.com/pschlump/pluto/hashing"
)

func Example() {
	filter, err := cuckoo_filter.New[string](1000, .01, hashing.StringFunnel)
	if err != nil {
		panic(err)
	}
	fmt.Println(filter.Insert("session:42"), filter.Contains("session:42"))
	fmt.Println(filter.Delete("session:42"), filter.Contains("session:42"))
	// Output:
	// true true
	// true false
}

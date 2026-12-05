package count_min_test

import (
	"fmt"

	"github.com/pschlump/pluto/count_min"
	"github.com/pschlump/pluto/hashing"
)

func Example() {
	sketch, err := count_min.New[string](0.01, 0.01, hashing.StringFunnel)
	if err != nil {
		panic(err)
	}
	if err := sketch.Add("requests", 10); err != nil {
		panic(err)
	}
	if err := sketch.Increment("requests"); err != nil {
		panic(err)
	}
	fmt.Println(sketch.Estimate("requests"), sketch.Count())
	// Output:
	// 11 11
}

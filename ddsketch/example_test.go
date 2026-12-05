package ddsketch_test

import (
	"fmt"

	"github.com/pschlump/pluto/ddsketch"
)

func Example() {
	sketch, err := ddsketch.New(0.01)
	if err != nil {
		panic(err)
	}
	for value := 1; value <= 100; value++ {
		if err := sketch.Add(float64(value)); err != nil {
			panic(err)
		}
	}
	p99, err := sketch.Quantile(0.99)
	fmt.Println(sketch.Count(), err == nil, p99 >= 98 && p99 <= 100)
	// Output:
	// 100 true true
}

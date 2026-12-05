package count_min_test

import (
	"fmt"
	"testing"

	"github.com/pschlump/pluto/count_min"
	"github.com/pschlump/pluto/hashing"
)

func BenchmarkIncrementAndEstimate(b *testing.B) {
	sketch, err := count_min.New[string](.001, .001, hashing.StringFunnel)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		for index := range 100 {
			value := fmt.Sprintf("key-%d", index)
			if err := sketch.Increment(value); err != nil {
				b.Fatal(err)
			}
			_ = sketch.Estimate(value)
		}
	}
}

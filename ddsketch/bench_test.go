package ddsketch_test

import (
	"testing"

	"github.com/pschlump/pluto/ddsketch"
	"github.com/pschlump/pluto/stats"
)

func BenchmarkAdd(b *testing.B) {
	sketch, _ := ddsketch.New(.01)
	for b.Loop() {
		for index := 1; index <= 1000; index++ {
			if err := sketch.Add(float64(index)); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkQuantile(b *testing.B) {
	sketch, _ := ddsketch.New(.01)
	values := make([]float64, 10000)
	for index := range values {
		values[index] = float64(index)
		if err := sketch.Add(values[index]); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := sketch.Quantile(.99); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExactQuantile(b *testing.B) {
	values := make([]float64, 10000)
	for index := range values {
		values[index] = float64(index)
	}
	b.ResetTimer()
	for b.Loop() {
		if _, err := stats.Quantile(values, 100, 99); err != nil {
			b.Fatal(err)
		}
	}
}

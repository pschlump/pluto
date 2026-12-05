package cuckoo_filter_test

import (
	"fmt"
	"testing"

	"github.com/pschlump/pluto/bloom_filter"
	"github.com/pschlump/pluto/cuckoo_filter"
	"github.com/pschlump/pluto/hashing"
)

func BenchmarkCuckooInsertContains(b *testing.B) {
	for b.Loop() {
		filter, err := cuckoo_filter.New[string](1000, .01, hashing.StringFunnel)
		if err != nil {
			b.Fatal(err)
		}
		for index := range 1000 {
			value := fmt.Sprintf("value-%d", index)
			if !filter.Insert(value) || !filter.Contains(value) {
				b.Fatal("insert/contains")
			}
		}
	}
}

func BenchmarkBloomPutContains(b *testing.B) {
	for b.Loop() {
		filter := bloom_filter.New(1000, .01, hashing.StringFunnel)
		for index := range 1000 {
			value := fmt.Sprintf("value-%d", index)
			filter.Put(value)
			if !filter.MightContain(value) {
				b.Fatal("put/contains")
			}
		}
	}
}

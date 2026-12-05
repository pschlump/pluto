package cuckoo_filter_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/pschlump/pluto/cuckoo_filter"
	"github.com/pschlump/pluto/hashing"
)

func TestInsertDeleteAndNoFalseNegatives(t *testing.T) {
	filter, err := cuckoo_filter.New[string](5000, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	for index := range 5000 {
		if !filter.Insert(fmt.Sprintf("value-%d", index)) {
			t.Fatalf("insert %d failed", index)
		}
	}
	for index := range 5000 {
		if !filter.Contains(fmt.Sprintf("value-%d", index)) {
			t.Fatalf("false negative at %d", index)
		}
	}
	for index := 0; index < 5000; index += 2 {
		if !filter.Delete(fmt.Sprintf("value-%d", index)) {
			t.Fatalf("delete %d failed", index)
		}
	}
	for index := 1; index < 5000; index += 2 {
		if !filter.Contains(fmt.Sprintf("value-%d", index)) {
			t.Fatalf("false negative after deletion at %d", index)
		}
	}
	if filter.Count() != 2500 || filter.BucketCount() < 2 || filter.FingerprintBits() < 1 {
		t.Fatal("metadata")
	}
	filter.Clear()
	if filter.Count() != 0 || filter.Contains("value-1") {
		t.Fatal("clear")
	}
}

func TestDuplicateBound(t *testing.T) {
	filter, _ := cuckoo_filter.New[string](100, .01, hashing.StringFunnel)
	for index := 0; index < 2*filter.BucketCapacity(); index++ {
		if !filter.Insert("duplicate") {
			t.Fatalf("duplicate %d rejected", index)
		}
	}
	if filter.Insert("duplicate") || filter.Count() != 8 {
		t.Fatal("duplicate limit")
	}
	for range 8 {
		if !filter.Delete("duplicate") {
			t.Fatal("duplicate deletion")
		}
	}
	if filter.Contains("duplicate") {
		t.Fatal("duplicate remains")
	}
}

func TestFailureRollback(t *testing.T) {
	filter, _ := cuckoo_filter.New[string](8, .01, hashing.StringFunnel)
	var inserted []string
	for index := 0; index < 1000; index++ {
		value := fmt.Sprintf("value-%d", index)
		if !filter.Insert(value) {
			count := filter.Count()
			if filter.Insert(value) || filter.Count() != count {
				t.Fatal("repeated failed insertion changed count")
			}
			break
		}
		inserted = append(inserted, value)
	}
	if len(inserted) == 1000 || filter.Count() != uint64(len(inserted)) {
		t.Fatal("expected exhaustion")
	}
	for _, value := range inserted {
		if !filter.Contains(value) {
			t.Fatalf("lost fingerprint %q after failed insertion", value)
		}
	}
}

func TestMeasuredFalsePositiveRate(t *testing.T) {
	filter, _ := cuckoo_filter.New[string](2000, .01, hashing.StringFunnel)
	for index := range 2000 {
		filter.Insert(fmt.Sprintf("present-%d", index))
	}
	positives := 0
	for index := range 10000 {
		if filter.Contains(fmt.Sprintf("absent-%d", index)) {
			positives++
		}
	}
	if rate := float64(positives) / 10000; rate > .04 {
		t.Fatalf("false-positive rate=%g", rate)
	}
}

func TestInvalidAndZero(t *testing.T) {
	if _, err := cuckoo_filter.New[string](0, .01, hashing.StringFunnel); !errors.Is(err, cuckoo_filter.ErrInvalidShape) {
		t.Fatal("invalid capacity")
	}
	if _, err := cuckoo_filter.New[string](1, 1, hashing.StringFunnel); !errors.Is(err, cuckoo_filter.ErrInvalidShape) {
		t.Fatal("invalid fpp")
	}
	var zero cuckoo_filter.Filter[string]
	if zero.Insert("x") || zero.Contains("x") || zero.Delete("x") || zero.Count() != 0 {
		t.Fatal("zero filter")
	}
}

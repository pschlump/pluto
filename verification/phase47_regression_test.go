package verification_test

import (
	"fmt"
	"testing"

	"github.com/pschlump/pluto/cuckoo_filter"
	"github.com/pschlump/pluto/hashing"
)

func TestPhase47CuckooFilterLegalOperationModel(t *testing.T) {
	filter, err := cuckoo_filter.New[string](5000, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 5000; index++ {
		if !filter.Insert(fmt.Sprintf("present-%d", index)) {
			t.Fatalf("insert %d failed", index)
		}
	}
	for index := 0; index < 5000; index += 2 {
		if !filter.Delete(fmt.Sprintf("present-%d", index)) {
			t.Fatalf("delete %d failed", index)
		}
	}
	for index := 1; index < 5000; index += 2 {
		if !filter.Contains(fmt.Sprintf("present-%d", index)) {
			t.Fatalf("false negative for %d", index)
		}
	}
	if filter.Count() != 2500 {
		t.Fatalf("count=%d, want 2500", filter.Count())
	}
}

func TestPhase47CuckooFilterFingerprintWidth(t *testing.T) {
	filter, err := cuckoo_filter.New[string](5000, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 1000; index++ {
		value := fmt.Sprintf("fingerprint-%d", index)
		if !filter.Insert(value) || !filter.Contains(value) {
			t.Fatalf("membership failed at %d", index)
		}
	}
	if filter.FingerprintBits() < 1 || filter.FingerprintBits() > 32 {
		t.Fatal("invalid fingerprint width")
	}
}

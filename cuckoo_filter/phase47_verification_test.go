package cuckoo_filter

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/pschlump/pluto/hashing"
)

func TestPhase47AlternateInvolution(t *testing.T) {
	filter, err := New[string](128, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	for index := uint32(0); index <= filter.mask; index++ {
		for _, fingerprint := range []uint32{1, 2, 3, 17, 0xdeadbeef} {
			alternate := filter.alternate(index, fingerprint)
			if alternate > filter.mask || filter.alternate(alternate, fingerprint) != index {
				t.Fatalf("alternate involution failed: index=%d fingerprint=%x", index, fingerprint)
			}
		}
	}
}

func TestPhase47FailureRollbackExact(t *testing.T) {
	filter, err := New[string](8, .01, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 1000; index++ {
		before := append([]bucket(nil), filter.buckets...)
		count := filter.count
		value := fmt.Sprintf("rollback-%d", index)
		if filter.Insert(value) {
			continue
		}
		if filter.count != count || !reflect.DeepEqual(filter.buckets, before) {
			t.Fatal("failed insertion changed fingerprint multiset or count")
		}
		return
	}
	t.Fatal("test did not reach a failed insertion")
}

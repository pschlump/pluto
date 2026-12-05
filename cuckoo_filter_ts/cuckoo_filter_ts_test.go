package cuckoo_filter_ts_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/pschlump/pluto/cuckoo_filter_ts"
	"github.com/pschlump/pluto/hashing"
)

func TestConcurrentUseAndCompounds(t *testing.T) {
	filter, err := cuckoo_filter_ts.New[string](10000, .001, hashing.StringFunnel)
	if err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := 0; index < 1000; index++ {
				value := fmt.Sprintf("value-%d", worker*1000+index)
				filter.Insert(value)
				filter.Contains(value)
			}
		}()
	}
	wait.Wait()
	if filter.Count() != 8000 {
		t.Fatalf("count=%d", filter.Count())
	}
	filter.Lock()
	if !filter.NlContains("value-1") || !filter.NlDelete("value-1") || filter.NlCount() != 7999 {
		t.Fatal("Nl compound")
	}
	filter.Unlock()
	if filter.Contains("value-1") {
		t.Fatal("delete")
	}
	if filter.Capacity() != filter.BucketCount()*4 || filter.FingerprintBits() == 0 {
		t.Fatal("metadata")
	}
	filter.Clear()
	if filter.Count() != 0 {
		t.Fatal("clear")
	}
}

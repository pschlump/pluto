package verification

import (
	"slices"
	"sync"
	"testing"

	"github.com/pschlump/pluto/hash_tab_ts"
)

func TestPhase39HashConcurrentInsertAndSnapshot(t *testing.T) {
	table := hash_tab_ts.NewHashTab[int](2048)
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if !table.Insert(worker*100 + i) {
					t.Errorf("insert %d failed", worker*100+i)
					return
				}
			}
		}()
	}
	wg.Wait()
	if table.Len() != 800 {
		t.Fatalf("length=%d, want 800", table.Len())
	}
	seq := table.All()
	for i := 1000; i < 1100; i++ {
		table.Insert(i)
	}
	var got []int
	for _, value := range seq {
		got = append(got, value)
	}
	slices.Sort(got)
	if len(got) != 800 {
		t.Fatalf("snapshot length=%d, want 800", len(got))
	}
	for i, value := range got {
		if i != value {
			t.Fatalf("snapshot[%d]=%d", i, value)
		}
	}
}

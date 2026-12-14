package verification

import (
	"strconv"
	"sync"
	"testing"

	"github.com/pschlump/pluto/bloom_ts"
)

func TestPhase40BloomConcurrentAddAndMembership(t *testing.T) {
	filter := bloom_ts.NewBloom(1000, 0.01)
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				filter.Add([]byte(strconv.Itoa(worker*100 + i)))
			}
		}()
	}
	wg.Wait()
	for i := 0; i < 800; i++ {
		if !filter.MayContain([]byte(strconv.Itoa(i))) {
			t.Fatalf("false negative for %d", i)
		}
	}
}

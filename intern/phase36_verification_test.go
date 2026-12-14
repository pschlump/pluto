package intern

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestPhase36ConcurrentMissReturnsOneRepresentative(t *testing.T) {
	type value struct {
		text string
		id   *int
	}
	var calls atomic.Int32
	var ready sync.WaitGroup
	ready.Add(2)
	release := make(chan struct{})
	i := NewFunc(func(a, b value) bool {
		if a.text == b.text {
			return true
		}
		if calls.Add(1) <= 2 {
			ready.Done()
			<-release
		}
		return false
	}, func(value) uint64 { return 1 })
	other := 0
	i.Intern(value{"other", &other})
	x, y := 1, 2
	results := make(chan value, 2)
	for _, candidate := range []value{{"same", &x}, {"same", &y}} {
		go func() { results <- i.Intern(candidate) }()
	}
	ready.Wait()
	close(release)
	a, b := <-results, <-results
	if a.id != b.id || i.Len() != 2 {
		t.Fatalf("non-canonical results: %+v/%+v len=%d", a, b, i.Len())
	}
}

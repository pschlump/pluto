package verification

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pschlump/pluto/cache"
	"github.com/pschlump/pluto/intern"
)

func TestPhase36CacheSingleFlightAndExpiration(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})
	loader := cache.New[string, int](cache.WithConcurrencyLevel[string, int](1))
	load := func(ctx context.Context, _ string) (int, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
		return 42, nil
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			value, err := loader.GetWith(t.Context(), "key", load)
			if err != nil || value != 42 {
				t.Errorf("Get = %d, %v", value, err)
			}
		}()
	}
	<-started
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("loader calls = %d", calls.Load())
	}
	expiring := cache.New[string, int](cache.WithExpireAfterWrite[string, int](time.Millisecond))
	expiring.Put("temporary", 1)
	time.Sleep(3 * time.Millisecond)
	if _, ok := expiring.GetIfPresent("temporary"); ok || len(expiring.Snapshot()) != 0 {
		t.Fatal("expired entry remained visible")
	}
}

func TestPhase36InternRepresentativeRace(t *testing.T) {
	type boxed struct {
		value    string
		identity *int
	}
	for range 100 {
		i := intern.NewFunc(func(a, b boxed) bool { return a.value == b.value }, func(v boxed) uint64 { return uint64(len(v.value)) })
		start := make(chan struct{})
		results := make(chan boxed, 2)
		x, y := 1, 2
		for _, value := range []boxed{{"same", &x}, {"same", &y}} {
			go func() {
				<-start
				results <- i.Intern(value)
			}()
		}
		close(start)
		a, b := <-results, <-results
		if a.value != "same" || b.value != "same" || a.identity != b.identity || i.Len() != 1 {
			t.Fatalf("intern results = %+v/%+v len=%d", a, b, i.Len())
		}
	}
}

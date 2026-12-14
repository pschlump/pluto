package bimap_ts

import (
	"sync"
	"testing"
)

func TestPhase39ConcurrentPut(t *testing.T) {
	m := NewHashBiMap[int, int]()
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				key := worker*100 + i
				if err := m.Put(key, key+1000); err != nil {
					t.Errorf("Put(%d): %v", key, err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if m.Len() != 800 {
		t.Fatalf("Len=%d, want 800", m.Len())
	}
	for key := 0; key < 800; key++ {
		if value, ok := m.GetValue(key); !ok || value != key+1000 {
			t.Fatalf("GetValue(%d)=(%d,%v)", key, value, ok)
		}
	}
}

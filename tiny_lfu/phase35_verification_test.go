package tiny_lfu

import "testing"

func TestPhase35SegmentAndVetoInvariants(t *testing.T) {
	c := NewTinyLfuWithSegments[int, int](4, 1, 2)
	for key := 0; key < 4; key++ {
		c.Put(key, key)
	}
	for _, key := range []int{1, 2, 3} {
		if _, ok := c.Get(key); !ok {
			t.Fatalf("Get(%d) missed", key)
		}
	}
	if c.sizeProtected > c.maxProtected {
		t.Fatalf("protected weight %d exceeds %d", c.sizeProtected, c.maxProtected)
	}
	checkCacheInvariants(t, c)
	blocked := NewTinyLfuFunc[int, int](1, func(_, _ int) bool { return false })
	blocked.Put(1, 1)
	blocked.Put(2, 2)
	if blocked.Size() != 2 {
		t.Fatalf("all-vetoed size = %d", blocked.Size())
	}
}

package verification

import (
	"testing"
	"time"

	"github.com/pschlump/pluto/lfu"
	"github.com/pschlump/pluto/lru"
	"github.com/pschlump/pluto/tiny_lfu"
)

func TestPhase35LruRecencyAndVeto(t *testing.T) {
	c := lru.NewLru[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	if got, ok := c.Peek("a"); !ok || got != 1 {
		t.Fatalf("Peek = %d, %v", got, ok)
	}
	c.Put("c", 3)
	if _, ok := c.Get("a"); ok {
		t.Fatal("least-recent entry survived")
	}
	c.Get("b")
	c.Put("d", 4)
	if _, ok := c.Get("c"); ok {
		t.Fatal("Get did not refresh recency")
	}
	veto := lru.NewLruFunc[int, int](1, func(key, _ int) bool { return key != 1 })
	veto.Put(1, 1)
	veto.Put(2, 2)
	if veto.Len() != 2 {
		t.Fatalf("vetoed cache length = %d", veto.Len())
	}
	if key, _, ok := veto.PopOldest(); !ok || key != 2 {
		t.Fatalf("PopOldest = %d, %v", key, ok)
	}
}

func TestPhase35LfuClockAndReset(t *testing.T) {
	now := time.Unix(60*65535, 0)
	c := lfu.NewLfuWithClock[string](0, 1, func() time.Time { return now })
	c.Add("a")
	now = time.Unix(60*65536, 0)
	if got, ok := c.IdleMinutes("a"); !ok || got != 0 {
		t.Fatalf("wrapped idle = %d, %v", got, ok)
	}
	now = time.Unix(60*65537, 0)
	if got := c.Touch("a"); got != 5 {
		t.Fatalf("decayed touch = %d", got)
	}
	c.Add("a")
	if got, _ := c.Counter("a"); got != lfu.InitVal {
		t.Fatalf("reset counter = %d", got)
	}
}

func TestPhase35TinyLfuAdmissionAndWeights(t *testing.T) {
	c := tiny_lfu.NewTinyLfuWithSegments[int, int](2, 0, 0)
	c.Put(1, 1)
	c.Put(2, 2)
	for range 4 {
		c.Get(1)
	}
	c.Put(3, 3)
	if _, ok := c.Peek(1); !ok {
		t.Fatal("frequent resident was evicted")
	}
	if c.Size() > c.Capacity() {
		t.Fatalf("size %d exceeds capacity %d", c.Size(), c.Capacity())
	}
	weighted := tiny_lfu.NewTinyLfuWeighted[int, int](10, func(_, value int) int { return value })
	weighted.Put(1, 6)
	weighted.Put(2, 4)
	weighted.Put(1, 3)
	if weighted.Size() != 7 {
		t.Fatalf("updated weight = %d", weighted.Size())
	}
}

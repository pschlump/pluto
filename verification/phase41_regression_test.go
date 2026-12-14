package verification

import (
	"testing"

	"github.com/pschlump/pluto/lru_disk_ts"
)

func TestPhase41DiskCacheReindex(t *testing.T) {
	dir := t.TempDir()
	encode := func(v string) []byte { return []byte(v) }
	decode := func(b []byte) (string, error) { return string(b), nil }
	cache, err := lru_disk_ts.NewLruDisk[string](4, dir, encode, decode)
	if err != nil {
		t.Fatal(err)
	}
	if err := cache.Put("key", "durable-value"); err != nil {
		t.Fatal(err)
	}
	reopened, err := lru_disk_ts.NewLruDisk[string](4, dir, encode, decode)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := reopened.Get("key"); !ok || got != "durable-value" {
		t.Fatalf("reopened Get = %q, %v", got, ok)
	}
}

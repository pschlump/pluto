package verification

import (
	"testing"

	"github.com/pschlump/pluto/roaring"
)

func TestPhase45ContainerConversionAndOwnership(t *testing.T) {
	bitmap := roaring.New()
	for value := uint32(0); value <= 4096; value++ {
		bitmap.Add(value)
	}
	if bitmap.Cardinality() != 4097 || bitmap.Rank(4096) != 4097 {
		t.Fatalf("cardinality/rank mismatch: %d/%d", bitmap.Cardinality(), bitmap.Rank(4096))
	}
	for _, index := range []uint64{0, 63, 64, 4095, 4096} {
		value, found := bitmap.Select(index)
		if !found || value != uint32(index) {
			t.Fatalf("select %d = %d, %v", index, value, found)
		}
	}
	clone := bitmap.Clone()
	frozen := bitmap.Freeze()
	bitmap.Remove(0)
	bitmap.Remove(4096)
	if clone.Contains(0) && clone.Contains(4096) && frozen.Contains(0) && frozen.Contains(4096) {
		return
	}
	t.Fatal("clone or frozen bitmap aliased mutable source")
}

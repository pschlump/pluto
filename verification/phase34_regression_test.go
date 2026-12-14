package verification_test

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/ppmd"
	"github.com/pschlump/pluto/ppmd8"
)

func TestPhase34PPMdRoundTripsAndHostileInputs(t *testing.T) {
	rng := rand.New(rand.NewSource(34))
	cases := [][]byte{nil, {0}, bytes.Repeat([]byte("abcabc"), 10000)}
	for i := 0; i < 20; i++ {
		b := make([]byte, rng.Intn(50000))
		rng.Read(b)
		cases = append(cases, b)
	}
	for _, in := range cases {
		h := ppmd.Encode(in, 6, 1<<20)
		if got := ppmd.Decode(h, 6, 1<<20, int64(len(in))); !bytes.Equal(got, in) {
			t.Fatalf("variant H changed %d bytes", len(in))
		}
		for _, restore := range []int{0, 1} {
			props := ppmd8.Props{Order: 6, MemMB: 1, Restor: restore}
			encoded := ppmd8.Encode(in, props)
			if got := ppmd8.Decode(encoded, props, int64(len(in))); !bytes.Equal(got, in) {
				t.Fatalf("variant I restore %d changed %d bytes", restore, len(in))
			}
			if got := ppmd8.Decode(encoded, props, int64(len(in))+1); got != nil {
				t.Fatal("variant I accepted wrong output size")
			}
			for _, n := range []int{0, 1, len(encoded) / 2, len(encoded) - 1} {
				if n >= 0 && n < len(encoded) && ppmd8.Decode(encoded[:n], props, -1) != nil {
					t.Fatalf("variant I accepted truncation %d", n)
				}
			}
		}
	}
	if _, ok := ppmd8.ParseProps([]byte{5, 0x20}); ok {
		t.Fatal("ParseProps accepted unsupported restore method 2")
	}
	for _, props := range []ppmd8.Props{{Order: 1, MemMB: 1}, {Order: 17, MemMB: 1}, {Order: 6, MemMB: 0}, {Order: 6, MemMB: 257}, {Order: 6, MemMB: 1, Restor: -1}, {Order: 6, MemMB: 1, Restor: 2}} {
		if got := ppmd8.Decode(nil, props, -1); got != nil {
			t.Fatalf("accepted invalid properties %+v", props)
		}
	}
}

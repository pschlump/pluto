package verification_test

import (
	"bytes"
	"io"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/zstd"
)

func TestPhase33RoundTripsConcatenationAndStreaming(t *testing.T) {
	r := rand.New(rand.NewSource(33))
	cases := [][]byte{nil, {}, {0}, bytes.Repeat([]byte{0}, 131072), bytes.Repeat([]byte("abcabcabc"), 20000)}
	for n := 0; n < 40; n++ {
		b := make([]byte, r.Intn(100000))
		r.Read(b)
		cases = append(cases, b)
	}
	for _, in := range cases {
		encoded := zstd.Compress(in)
		if got := zstd.Expand(encoded); !bytes.Equal(got, in) {
			t.Fatalf("round trip failed for %d bytes", len(in))
		}
		if got := zstd.Expand(append(append([]byte{}, encoded...), encoded...)); !bytes.Equal(got, append(append([]byte{}, in...), in...)) {
			t.Fatal("concatenated frames differ")
		}
		var compressed bytes.Buffer
		w := zstd.NewWriter(&compressed)
		for p := 0; p < len(in); {
			n := 1 + r.Intn(8191)
			if p+n > len(in) {
				n = len(in) - p
			}
			if _, err := w.Write(in[p : p+n]); err != nil {
				t.Fatal(err)
			}
			p += n
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		reader := zstd.NewReader(bytes.NewReader(compressed.Bytes()))
		got, err := io.ReadAll(reader)
		if err != nil || !bytes.Equal(got, in) {
			t.Fatalf("stream round trip: %v", err)
		}
	}
}

func TestPhase33FrameHeadersAndHostileInputs(t *testing.T) {
	valid := zstd.Compress(bytes.Repeat([]byte("frame"), 10000))
	for i := 1; i < len(valid); i++ {
		if got := zstd.Expand(valid[:i]); got != nil {
			t.Fatalf("accepted truncation at %d", i)
		}
	}
	for _, descriptor := range []byte{8, 16, 24} {
		bad := append([]byte{}, valid...)
		bad[4] |= descriptor
		if got := zstd.Expand(bad); got != nil {
			t.Fatalf("accepted reserved descriptor bits %x", descriptor)
		}
	}
	for n := 0; n < 500; n++ {
		bad := append([]byte{}, valid...)
		for j := 0; j < 4; j++ {
			bad[5+rand.Intn(len(bad)-5)] ^= byte(1 << uint(rand.Intn(8)))
		}
		_ = zstd.Expand(bad)
	}
}

package verification_test

import (
	"bytes"
	"io"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/internal/lzmacore"
	"github.com/pschlump/pluto/lzma"
	"github.com/pschlump/pluto/xz"
)

type phase32ByteReader struct{ r io.Reader }

func (r phase32ByteReader) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.r.Read(p)
}

func TestPhase32LZMAAndXZRoundTrips(t *testing.T) {
	for props := 0; props < 225; props++ {
		state := lzmacore.NewLzmaState(byte(props))
		if state.Pb != props/45 || state.Lp != props/9%5 || state.Lc != props%9 {
			t.Fatalf("properties %d: got %d,%d,%d", props, state.Pb, state.Lp, state.Lc)
		}
	}
	rng := rand.New(rand.NewSource(3202))
	corpora := [][]byte{nil, {0}, bytes.Repeat([]byte("ab"), 20000), bytes.Repeat([]byte("the quick brown fox "), 10000)}
	for _, n := range []int{1, 17, 272, 273, 274, 65535, 65536, 200000} {
		data := make([]byte, n)
		for i := range data {
			if i > 300 && rng.Intn(3) == 0 {
				data[i] = data[i-rng.Intn(300)-1]
			} else {
				data[i] = byte(rng.Intn(256))
			}
		}
		corpora = append(corpora, data)
	}
	for _, data := range corpora {
		alone := lzma.Compress(data)
		if got := lzma.Expand(alone); !bytes.Equal(got, data) {
			t.Fatalf("LZMA round trip changed %d bytes", len(data))
		}
		if got := lzma.DecodeRaw(alone[13:], alone[:5], -1); !bytes.Equal(got, data) {
			t.Fatalf("raw LZMA round trip changed %d bytes", len(data))
		}
		got, err := io.ReadAll(lzma.NewReader(phase32ByteReader{bytes.NewReader(alone)}))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("streaming LZMA for %d bytes: %v, equal=%v", len(data), err, bytes.Equal(got, data))
		}

		framed := xz.Compress(data)
		if got := xz.Expand(framed); !bytes.Equal(got, data) {
			t.Fatalf("xz round trip changed %d bytes", len(data))
		}
		got, err = io.ReadAll(xz.NewReader(phase32ByteReader{bytes.NewReader(framed)}))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("streaming xz: %v, equal=%v", err, bytes.Equal(got, data))
		}
		var streamed bytes.Buffer
		w := xz.NewWriter(&streamed)
		for len(data) > 0 {
			n := 1 + rng.Intn(1000)
			if n > len(data) {
				n = len(data)
			}
			if _, err := w.Write(data[:n]); err != nil {
				t.Fatal(err)
			}
			data = data[n:]
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if got := xz.Expand(streamed.Bytes()); got == nil {
			t.Fatal("xz writer output did not decode")
		}
	}
}

func TestPhase32TerminationConcatenationAndHostileInputs(t *testing.T) {
	data := bytes.Repeat([]byte("known size and marker "), 100)
	alone := lzma.Compress(data)
	known := append([]byte{}, alone...)
	for i := 0; i < 8; i++ {
		known[5+i] = byte(uint64(len(data)) >> (8 * i))
	}
	if got := lzma.Expand(known); !bytes.Equal(got, data) {
		t.Fatal("known-size LZMA stream with marker failed")
	}
	known[5]++
	if got := lzma.Expand(known); got != nil {
		t.Fatal("LZMA size/end-marker disagreement was accepted")
	}
	if _, err := io.ReadAll(lzma.NewReader(bytes.NewReader(known))); err == nil {
		t.Fatal("streaming LZMA size/end-marker disagreement was accepted")
	}
	if got := lzma.DecodeRaw(nil, []byte{225, 0, 0, 0, 0}, 0); got != nil {
		t.Fatal("invalid raw LZMA properties were accepted")
	}
	badProps := append([]byte{}, alone...)
	badProps[0] = 225
	if got := lzma.Expand(badProps); got != nil {
		t.Fatal("invalid LZMA properties were accepted")
	}
	for i := 13; i < len(alone); i++ {
		if got := lzma.Expand(alone[:i]); got != nil {
			t.Fatalf("truncated LZMA prefix %d decoded", i)
		}
	}

	a := xz.Compress([]byte("first"))
	b := xz.Compress([]byte("second"))
	joined := append(append(append([]byte{}, a...), 0, 0, 0, 0), b...)
	if got := xz.Expand(joined); string(got) != "firstsecond" {
		t.Fatalf("xz concatenation got %q", got)
	}
	badCheck := append([]byte{}, b...)
	badCheck[7] = 0
	if got := xz.Expand(badCheck); got != nil {
		t.Fatal("unsupported xz check was accepted")
	}
	corruptCheck := append([]byte{}, b...)
	pos := 12 + (int(corruptCheck[12])+1)*4
	for corruptCheck[pos] != 0 {
		control := corruptCheck[pos]
		pos++
		size := (int(corruptCheck[pos])<<8 | int(corruptCheck[pos+1])) + 1
		pos += 2
		if control >= 128 {
			if control&0x40 != 0 {
				pos++
			}
		}
		pos += size
	}
	pos++
	pos += (4 - (pos-12)%4) % 4
	corruptCheck[pos] ^= 1
	if got := xz.Expand(corruptCheck); got != nil {
		t.Fatal("xz block checksum mismatch was accepted")
	}
	for i := 1; i < len(b); i++ {
		if got := xz.Expand(b[:i]); got != nil {
			t.Fatalf("truncated xz prefix %d decoded", i)
		}
	}
}

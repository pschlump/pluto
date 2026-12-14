package verification

import (
	"bytes"
	stdflate "compress/flate"
	stdgzip "compress/gzip"
	stdzlib "compress/zlib"
	"io"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/crc"
	"github.com/pschlump/pluto/deflate"
	"github.com/pschlump/pluto/gzip"
	"github.com/pschlump/pluto/zlib"
)

func phase30Corpora() [][]byte {
	random := make([]byte, 70000)
	rng := rand.New(rand.NewSource(3001))
	rng.Read(random)
	repeated := bytes.Repeat([]byte("abcabcabcXYZ"), 12000)
	allBytes := make([]byte, 256*300)
	for i := range allBytes {
		allBytes[i] = byte(i)
	}
	return [][]byte{nil, {}, {0}, []byte("hello hello hello"), random, repeated, allBytes}
}

func TestPhase30DeflateCrossImplementation(t *testing.T) {
	for i, input := range phase30Corpora() {
		compressed := deflate.Compress(input)
		got, consumed := deflate.Expand(append(append([]byte{}, compressed...), 99, 88))
		if !bytes.Equal(got, input) || consumed != len(compressed) {
			t.Fatalf("corpus %d raw round trip or consumed length", i)
		}
		r := stdflate.NewReader(bytes.NewReader(compressed))
		standard, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(standard, input) {
			t.Fatalf("corpus %d standard decoder: %v", i, err)
		}
		for _, level := range []int{stdflate.NoCompression, stdflate.HuffmanOnly, stdflate.DefaultCompression, stdflate.BestCompression} {
			var encoded bytes.Buffer
			w, _ := stdflate.NewWriter(&encoded, level)
			_, _ = w.Write(input)
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			decoded, n := deflate.Expand(encoded.Bytes())
			if !bytes.Equal(decoded, input) || n != encoded.Len() {
				t.Fatalf("corpus %d level %d standard stream rejected", i, level)
			}
		}
	}
	for _, malformed := range [][]byte{nil, {}, {7}, {1, 0, 0, 0, 0}, {5, 2}} {
		if out, n := deflate.Expand(malformed); out != nil || n != 0 {
			t.Fatalf("malformed raw stream %x accepted", malformed)
		}
	}
	stored := []byte{1, 1, 0, 0xfe, 0xff, 'x'}
	if got, n := deflate.Expand(stored); n != len(stored) || !bytes.Equal(got, []byte{'x'}) {
		t.Fatalf("independent stored block: %x %d", got, n)
	}
	bad := append([]byte{}, stored...)
	bad[3] ^= 1
	if got, n := deflate.Expand(bad); got != nil || n != 0 {
		t.Fatal("bad stored complement accepted")
	}
}

func TestPhase30FramingCrossImplementation(t *testing.T) {
	for i, input := range phase30Corpora() {
		gz := gzip.Compress(input)
		if !bytes.Equal(gzip.Expand(gz), input) {
			t.Fatalf("gzip corpus %d", i)
		}
		zr, err := stdgzip.NewReader(bytes.NewReader(gz))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(zr)
		if err != nil || !bytes.Equal(got, input) {
			t.Fatalf("standard gzip corpus %d: %v", i, err)
		}
		var stdGz bytes.Buffer
		zw := stdgzip.NewWriter(&stdGz)
		_, _ = zw.Write(input)
		_ = zw.Close()
		if !bytes.Equal(gzip.Expand(stdGz.Bytes()), input) {
			t.Fatalf("standard gzip encoding corpus %d rejected", i)
		}

		z := zlib.Compress(input)
		if len(z) < 2 || z[0] != 0x78 || z[1] != 0x9c || !bytes.Equal(zlib.Expand(z), input) {
			t.Fatalf("zlib corpus %d", i)
		}
		reader, err := stdzlib.NewReader(bytes.NewReader(z))
		if err != nil {
			t.Fatal(err)
		}
		got, err = io.ReadAll(reader)
		if err != nil || !bytes.Equal(got, input) {
			t.Fatalf("standard zlib corpus %d: %v", i, err)
		}
		var stdZ bytes.Buffer
		w := stdzlib.NewWriter(&stdZ)
		_, _ = w.Write(input)
		_ = w.Close()
		if !bytes.Equal(zlib.Expand(stdZ.Bytes()), input) {
			t.Fatalf("standard zlib encoding corpus %d rejected", i)
		}
	}
}

func phase30OptionalGzip(input []byte) []byte {
	plain := gzip.Compress(input)
	header := append([]byte{}, plain[:10]...)
	header[3] = 1<<1 | 1<<2 | 1<<3 | 1<<4
	header = append(header, 3, 0, 'x', 'y', 'z')
	header = append(header, 'n', 0, 'c', 0)
	h := uint16(crc.Checksum32(header, crc.IEEETable))
	header = append(header, byte(h), byte(h>>8))
	return append(header, plain[10:]...)
}

func TestPhase30GzipMembersOptionalFieldsAndHostileInput(t *testing.T) {
	a, b := []byte("first member"), bytes.Repeat([]byte("second"), 100)
	multi := append(gzip.Compress(a), gzip.Compress(b)...)
	if got := gzip.Expand(multi); !bytes.Equal(got, append(append([]byte{}, a...), b...)) {
		t.Fatal("multi-member concatenation")
	}
	optional := phase30OptionalGzip(a)
	if got := gzip.Expand(optional); !bytes.Equal(got, a) {
		t.Fatal("optional fields/FHCRC")
	}
	bad := append([]byte{}, optional...)
	bad[12] ^= 1
	if gzip.Expand(bad) != nil {
		t.Fatal("FHCRC mismatch accepted")
	}
	gz := gzip.Compress(a)
	for i := 1; i < len(gz); i++ {
		if gzip.Expand(gz[:i]) != nil {
			t.Fatalf("gzip prefix %d accepted", i)
		}
	}
	for _, at := range []int{0, 1, 2, len(gz) - 8, len(gz) - 4} {
		bad := append([]byte{}, gz...)
		bad[at] ^= 1
		if gzip.Expand(bad) != nil {
			t.Fatalf("gzip corruption at %d accepted", at)
		}
	}
	reserved := append([]byte{}, gz...)
	reserved[3] = 0x20
	if gzip.Expand(reserved) != nil {
		t.Fatal("reserved gzip flag accepted")
	}
	if gzip.Expand(append(gz, 0)) != nil {
		t.Fatal("gzip trailing garbage accepted")
	}
}

func TestPhase30ZlibHostileInput(t *testing.T) {
	z := zlib.Compress([]byte("check framing"))
	for i := 0; i < len(z); i++ {
		if zlib.Expand(z[:i]) != nil {
			t.Fatalf("zlib prefix %d accepted", i)
		}
	}
	for _, at := range []int{0, 1, len(z) - 1} {
		bad := append([]byte{}, z...)
		bad[at] ^= 1
		if zlib.Expand(bad) != nil {
			t.Fatalf("zlib corruption at %d accepted", at)
		}
	}
	bad := append([]byte{}, z...)
	bad[1] |= 0x20
	if zlib.Expand(bad) != nil {
		t.Fatal("FDICT accepted")
	}
	if zlib.Expand(append(z, 0)) != nil {
		t.Fatal("zlib trailing bytes accepted")
	}
}

func TestPhase30StreamingEquivalence(t *testing.T) {
	input := bytes.Repeat([]byte("streaming-data-"), 3000)
	var raw bytes.Buffer
	dw := deflate.NewWriter(&raw)
	for _, b := range input {
		_, _ = dw.Write([]byte{b})
	}
	if err := dw.Close(); err != nil {
		t.Fatal(err)
	}
	dr := deflate.NewReader(bytes.NewReader(raw.Bytes()))
	got, err := io.ReadAll(dr)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatalf("deflate stream: %v", err)
	}
	var gz bytes.Buffer
	gw := gzip.NewWriter(&gz)
	if _, err := gw.Write(input[:100]); err != nil {
		t.Fatal(err)
	}
	_ = gw.Flush()
	_, _ = gw.Write(input[100:])
	_ = gw.Close()
	gr, err := gzip.NewReader(bytes.NewReader(gz.Bytes())), error(nil)
	got, err = io.ReadAll(gr)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatalf("gzip stream: %v", err)
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	_, _ = zw.Write(input)
	_ = zw.Close()
	zr := zlib.NewReader(bytes.NewReader(z.Bytes()))
	got, err = io.ReadAll(zr)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatalf("zlib stream: %v", err)
	}
}

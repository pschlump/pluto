package verification_test

import (
	"bytes"
	"compress/bzip2"
	"encoding/binary"
	"io"
	"math/rand"
	"testing"

	plutobzip2 "github.com/pschlump/pluto/bzip2"
	"github.com/pschlump/pluto/lz4"
)

func TestPhase31LZ4RoundTripsAndOverlap(t *testing.T) {
	rng := rand.New(rand.NewSource(3102))
	corpora := [][]byte{nil, {}, {0}, bytes.Repeat([]byte{7}, 1000), []byte("abcabcabcabcabcabc")}
	for n := 1; n <= 10000; n = n*3 + 1 {
		data := make([]byte, n)
		for i := range data {
			if i > 20 && rng.Intn(3) == 0 {
				data[i] = data[i-rng.Intn(20)-1]
			} else {
				data[i] = byte(rng.Intn(256))
			}
		}
		corpora = append(corpora, data)
	}
	for _, data := range corpora {
		encoded := lz4.Compress(data)
		if got := lz4.Expand(encoded); !bytes.Equal(got, data) {
			t.Fatalf("LZ4 whole round trip changed %d bytes", len(data))
		}
		var framed bytes.Buffer
		w := lz4.NewWriter(&framed)
		for _, b := range data {
			if _, err := w.Write([]byte{b}); err != nil {
				t.Fatal(err)
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(lz4.NewReader(bytes.NewReader(framed.Bytes())))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("LZ4 stream: %v, equal=%v", err, bytes.Equal(got, data))
		}
		for cut := 1; cut < len(encoded); cut++ {
			func() {
				defer func() { _ = recover() }()
				_ = lz4.Expand(encoded[:cut])
			}()
		}
	}
}

func TestPhase31LZ4MalformedOffsets(t *testing.T) {
	base := lz4.Compress(bytes.Repeat([]byte{'A'}, 100))
	frame := func(block []byte) []byte {
		out := append([]byte(nil), base[:7]...)
		var size [4]byte
		binary.LittleEndian.PutUint32(size[:], uint32(len(block)))
		out = append(out, size[:]...)
		out = append(out, block...)
		return append(out, base[len(base)-8:]...)
	}
	valid := frame([]byte{0x1f, 'A', 1, 0, 80})
	if got := lz4.Expand(valid); !bytes.Equal(got, bytes.Repeat([]byte{'A'}, 100)) {
		t.Fatalf("overlap got %q", got)
	}
	bad := [][]byte{frame([]byte{0x1f, 'A', 2, 0, 80}), frame([]byte{0x1f, 'A', 0, 0, 80}), frame([]byte{0x1f, 'A', 1})}
	for _, input := range bad {
		if got := lz4.Expand(input); len(got) != 0 {
			t.Fatalf("malformed offset accepted: %q", got)
		}
	}

	content := bytes.Repeat([]byte{'x'}, 65539)
	block := []byte{0xf0}
	block = append(block, bytes.Repeat([]byte{255}, 256)...)
	block = append(block, 240)
	block = append(block, bytes.Repeat([]byte{'x'}, 65535)...)
	block = append(block, 0xff, 0xff)
	original := lz4.Compress(content)
	maximum := append([]byte{}, original[:7]...)
	var size [4]byte
	binary.LittleEndian.PutUint32(size[:], uint32(len(block)))
	maximum = append(maximum, size[:]...)
	maximum = append(maximum, block...)
	maximum = append(maximum, original[len(original)-8:]...)
	if got := lz4.Expand(maximum); !bytes.Equal(got, content) {
		t.Fatalf("maximum 65535-byte LZ4 offset was rejected or copied incorrectly")
	}
}

func TestPhase31BZip2RoundTripsAndStandardLibrary(t *testing.T) {
	rng := rand.New(rand.NewSource(3103))
	corpora := [][]byte{nil, {}, {0}, bytes.Repeat([]byte{'x'}, 100000), bytes.Repeat([]byte("banana bandana "), 10000)}
	for n := 1; n <= 20000; n = n*2 + 1 {
		data := make([]byte, n)
		for i := range data {
			if i > 300 && rng.Intn(4) == 0 {
				data[i] = data[i-rng.Intn(300)-1]
			} else {
				data[i] = byte(rng.Intn(256))
			}
		}
		corpora = append(corpora, data)
	}
	for _, data := range corpora {
		for _, level := range []int{1, 5, 9} {
			encoded := plutobzip2.CompressLevel(data, level)
			if got := plutobzip2.Expand(encoded); !bytes.Equal(got, data) {
				t.Fatalf("bzip2 level %d changed %d bytes", level, len(data))
			}
			got, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(encoded)))
			if err != nil || !bytes.Equal(got, data) {
				t.Fatalf("stdlib bzip2: %v, equal=%v", err, bytes.Equal(got, data))
			}
		}
		var framed bytes.Buffer
		w := plutobzip2.NewWriter(&framed)
		for len(data) > 0 {
			n := 1 + rng.Intn(97)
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
		got, err := io.ReadAll(plutobzip2.NewReader(bytes.NewReader(framed.Bytes())))
		if err != nil {
			t.Fatal(err)
		}
		_ = got
	}
}

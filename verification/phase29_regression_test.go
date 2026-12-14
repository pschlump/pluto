package verification

import (
	"bytes"
	"errors"
	"io"
	"math/rand"
	"testing"

	"github.com/pschlump/pluto/compress_z"
	"github.com/pschlump/pluto/huffman"
	"github.com/pschlump/pluto/lzw"
	"github.com/pschlump/pluto/run_length"
)

func phase29Data(rng *rand.Rand, n, mode int) []byte {
	data := make([]byte, n)
	for i := range data {
		switch mode {
		case 0:
			data[i] = byte(rng.Intn(256))
		case 1:
			data[i] = byte(rng.Intn(4))
		case 2:
			data[i] = byte(i / 37)
		case 3:
			data[i] = 0xa5
		}
	}
	return data
}

func TestPhase29RunLengthRoundTripsAndGrammar(t *testing.T) {
	rng := rand.New(rand.NewSource(2901))
	for mode := 0; mode < 4; mode++ {
		for n := 0; n <= 300; n++ {
			data := phase29Data(rng, n, mode)
			original := append([]byte(nil), data...)
			blob := run_length.Compress(data)
			if got := run_length.Expand(blob); !bytes.Equal(got, data) {
				t.Fatalf("mode %d n %d: round trip mismatch", mode, n)
			}
			if !bytes.Equal(data, original) {
				t.Fatal("Compress modified its input")
			}
			if n > 0 {
				other := run_length.Compress(data)
				if !bytes.Equal(blob, other) {
					t.Fatal("nondeterministic encoding")
				}
			}
		}
	}
	if got := run_length.Compress([]byte{0}); !bytes.Equal(got, []byte{8}) {
		t.Fatalf("zero byte counts %v", got)
	}
	if got := run_length.Compress([]byte{0xff}); !bytes.Equal(got, []byte{0, 8}) {
		t.Fatalf("one byte counts %v", got)
	}
	exactRun := append(bytes.Repeat([]byte{0xff}, 31), 0xfe)
	if got := run_length.Compress(exactRun); !bytes.Equal(got, []byte{0, 255, 1}) {
		t.Fatalf("exact 255-bit run counts %v", got)
	}
	longRun := bytes.Repeat([]byte{0xff}, 40)
	if got := run_length.Compress(longRun); !bytes.Equal(got, []byte{0, 255, 0, 65}) {
		t.Fatalf("split run counts %v", got)
	}
	if got := run_length.Expand([]byte{1}); got != nil {
		t.Fatalf("partial byte accepted: %v", got)
	}
	if got := run_length.Expand([]byte{0, 0}); got != nil {
		t.Fatalf("zero-length nonempty blob should be nil: %v", got)
	}
}

func TestPhase29HuffmanDeterminismAndHostileInput(t *testing.T) {
	rng := rand.New(rand.NewSource(2902))
	corpora := [][]byte{[]byte("ab"), []byte("aaaaabbbbcccdde"), bytes.Repeat([]byte{7}, 1000)}
	for mode := 0; mode < 4; mode++ {
		corpora = append(corpora, phase29Data(rng, 2000, mode))
	}
	for i, data := range corpora {
		blob := huffman.Compress(data)
		if !bytes.Equal(blob, huffman.Compress(data)) {
			t.Fatalf("corpus %d: nondeterministic trie", i)
		}
		if got := huffman.Expand(blob); !bytes.Equal(got, data) {
			t.Fatalf("corpus %d: round trip mismatch", i)
		}
		for cut := 0; cut < len(blob); cut++ {
			if got := huffman.Expand(blob[:cut]); got != nil {
				t.Fatalf("corpus %d: accepted truncation at %d", i, cut)
			}
		}
	}
	if got := huffman.Expand(make([]byte, 100)); got != nil {
		t.Fatalf("accepted trie beyond 511 nodes: %v", got)
	}
}

func TestPhase29LZWLockstepAndHostileInput(t *testing.T) {
	rng := rand.New(rand.NewSource(2903))
	for mode := 0; mode < 4; mode++ {
		for _, n := range []int{0, 1, 2, 31, 300, 1000, 10000} {
			data := phase29Data(rng, n, mode)
			blob := lzw.Compress(data)
			got := lzw.Expand(blob)
			if !bytes.Equal(got, data) {
				t.Fatalf("mode %d n %d: round trip mismatch", mode, n)
			}
			if n > 0 {
				for _, cut := range []int{0, 1, len(blob) / 2, len(blob) - 1} {
					if cut >= 0 && cut < len(blob) && lzw.Expand(blob[:cut]) != nil {
						t.Fatalf("mode %d n %d: accepted truncation %d", mode, n, cut)
					}
				}
			}
		}
	}
	wide := phase29Data(rng, 500000, 0)
	wideBlob := lzw.Compress(wide)
	if len(wideBlob) != 626113 {
		t.Fatalf("16-bit corpus encoded length changed: %d", len(wideBlob))
	}
	if got := lzw.Expand(wideBlob); !bytes.Equal(got, wide) {
		t.Fatal("16-bit dictionary ceiling round trip mismatch")
	}
	if got := lzw.Expand([]byte{0x81, 0x00}); got != nil {
		t.Fatalf("accepted out-of-range first codeword: %v", got)
	}
}

type phase29LSBWriter struct {
	out []byte
	acc uint64
	n   uint
	pos int
}

func (w *phase29LSBWriter) code(code uint32, width uint) {
	w.acc |= uint64(code) << w.n
	w.n += width
	w.pos += int(width)
	for w.n >= 8 {
		w.out = append(w.out, byte(w.acc))
		w.acc >>= 8
		w.n -= 8
	}
}

func (w *phase29LSBWriter) realign(width uint) {
	group := 8 * int(width)
	pad := (group - w.pos%group) % group
	w.code(0, uint(pad))
	w.pos = 0
}

func (w *phase29LSBWriter) bytes() []byte {
	if w.n > 0 {
		w.out = append(w.out, byte(w.acc))
	}
	return w.out
}

func TestPhase29CompressZClearWidthsAndStreaming(t *testing.T) {
	rng := rand.New(rand.NewSource(2904))
	for width := 9; width <= 16; width++ {
		for mode := 0; mode < 4; mode++ {
			data := phase29Data(rng, 12000, mode)
			blob := compress_z.CompressBits(data, width)
			if got := compress_z.Expand(blob); !bytes.Equal(got, data) {
				t.Fatalf("width %d mode %d: whole-buffer mismatch", width, mode)
			}
			var streamed bytes.Buffer
			w := compress_z.NewWriterBits(&streamed, width)
			for _, b := range data {
				if _, err := w.Write([]byte{b}); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(streamed.Bytes(), blob) {
				t.Fatalf("width %d mode %d: stream encoding differs", width, mode)
			}
			r := compress_z.NewReader(bytes.NewReader(blob))
			decoded, err := io.ReadAll(r)
			if err != nil || !bytes.Equal(decoded, data) {
				t.Fatalf("width %d mode %d: stream decode err=%v", width, mode, err)
			}
		}
	}
	for _, width := range []int{9, 12, 16} {
		if got := compress_z.Expand(compress_z.CompressBits(nil, width)); len(got) != 0 {
			t.Fatalf("empty width %d decoded %v", width, got)
		}
	}
	var clearStream phase29LSBWriter
	clearStream.code('A', 9)
	clearStream.code(256, 9)
	clearStream.realign(9)
	clearStream.code('B', 9)
	blob := append([]byte{0x1f, 0x9d, 0x90}, clearStream.bytes()...)
	if got := compress_z.Expand(blob); !bytes.Equal(got, []byte("AB")) {
		t.Fatalf("CLEAR lockstep decoded %q", got)
	}
	if got := compress_z.Expand([]byte{0, 0x9d, 0x90}); got != nil {
		t.Fatalf("accepted bad magic: %v", got)
	}
	if got := compress_z.Expand([]byte{0x1f, 0x9d, 0x88}); got != nil {
		t.Fatalf("accepted bad width: %v", got)
	}
	var bad phase29LSBWriter
	bad.code(300, 9)
	blob = append([]byte{0x1f, 0x9d, 0x90}, bad.bytes()...)
	if got := compress_z.Expand(blob); got != nil {
		t.Fatalf("accepted nonliteral first code: %v", got)
	}
	_, err := io.ReadAll(compress_z.NewReader(bytes.NewReader([]byte{0x1f})))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("short streaming header error %v", err)
	}
}

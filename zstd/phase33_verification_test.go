package zstd

import "testing"

func TestPhase33FrameWindowAndOffsets(t *testing.T) {
	for wd := 0; wd <= 136; wd++ {
		header := []byte{0x28, 0xb5, 0x2f, 0xfd, 0, byte(wd)}
		fi, _, err := parseFrameHeader(header)
		if err != nil {
			t.Fatalf("window descriptor %d: %v", wd, err)
		}
		base := int64(1) << uint(10+wd/8)
		want := base + base/8*int64(wd%8)
		if fi.window != want {
			t.Fatalf("window descriptor %d: got %d want %d", wd, fi.window, want)
		}
	}
	d := &decoder{rep: [3]uint64{1, 4, 8}}
	for value := uint64(4); value < 1000; value++ {
		offset, ok := d.resolveOffset(value, true)
		if !ok || offset != value-3 {
			t.Fatalf("offset %d resolved to %d, %v", value, offset, ok)
		}
	}
}

func TestPhase33RejectsInvalidHuffmanWeights(t *testing.T) {
	for _, weights := range [][]byte{{2}, {1, 1, 1, 2}, {}} {
		if _, err := buildHuff(weights); err == nil {
			t.Fatalf("accepted weights %v", weights)
		}
	}
}

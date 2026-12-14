package xz

import "testing"

func TestPhase32VLIMaximum(t *testing.T) {
	valid := []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x3f}
	if _, _, ok := readVLI(valid, 0); !ok {
		t.Fatal("maximum 63-bit VLI was rejected")
	}
	invalid := append([]byte{}, valid...)
	invalid[8] = 0x40
	if _, _, ok := readVLI(invalid, 0); ok {
		t.Fatal("VLI above the XZ 63-bit limit was accepted")
	}
}

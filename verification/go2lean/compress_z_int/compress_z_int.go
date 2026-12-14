package compress_z_int

import "github.com/pschlump/pluto/compress_z"

func RoundTrip(xs []int, maxBits int) bool {
	if len(xs) > 512 || maxBits < 9 || maxBits > 16 {
		return true
	}
	data := make([]byte, len(xs))
	for i, x := range xs {
		data[i] = byte(x)
	}
	decoded := compress_z.Expand(compress_z.CompressBits(data, maxBits))
	if len(decoded) != len(data) {
		return false
	}
	for i := range data {
		if decoded[i] != data[i] {
			return false
		}
	}
	return true
}

// go2lean:spec RoundTrip
func SpecRoundTrip(_ []int, _ int, ok bool) bool { return ok }

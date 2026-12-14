package lzw_int

import "github.com/pschlump/pluto/lzw"

func RoundTrip(xs []int) bool {
	if len(xs) > 512 {
		return true
	}
	data := make([]byte, len(xs))
	for i, x := range xs {
		data[i] = byte(x)
	}
	decoded := lzw.Expand(lzw.Compress(data))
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
func SpecRoundTrip(_ []int, ok bool) bool { return ok }

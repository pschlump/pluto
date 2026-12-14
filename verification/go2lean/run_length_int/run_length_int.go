package run_length_int

import "github.com/pschlump/pluto/run_length"

func RoundTrip(xs []int) bool {
	if len(xs) > 256 {
		return true
	}
	data := make([]byte, len(xs))
	for i, x := range xs {
		data[i] = byte(x)
	}
	decoded := run_length.Expand(run_length.Compress(data))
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

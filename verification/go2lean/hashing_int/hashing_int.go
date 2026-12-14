/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package hashing_int provides go2lean wrappers and specs directly calling
// pluto/hashing.  Each wrapper names a property the Dafny model hashing.dfy
// proves (hashing.dfy is the proof; this package is search evidence).  The
// specs state the expected answer as arithmetic on the bytes, never through
// a HashCode.
package hashing_int

import "github.com/pschlump/pluto/hashing"

// orderOf is the order the functions under test build their codes with.
// (Only they call it; the specs never do.)
func orderOf(bigEndian bool) hashing.ByteOrder {
	if bigEndian {
		return hashing.BigEndian
	}
	return hashing.LittleEndian
}

// LenAndBits: a code is as long as its bytes, and eight times as many bits.
func LenAndBits(data []byte, bigEndian bool) (length, bits int) {
	code := hashing.NewHashCode(data, orderOf(bigEndian))
	return code.Len(), code.Bits()
}

// go2lean:spec LenAndBits
func SpecLenAndBits(data []byte, bigEndian bool, length, bits int) bool {
	return length == len(data) && bits == 8*len(data)
}

// OrderIsKept: a code keeps the order it was built with.
func OrderIsKept(data []byte, bigEndian bool) (gotBig bool) {
	return hashing.NewHashCode(data, orderOf(bigEndian)).Order() == hashing.BigEndian
}

// go2lean:spec OrderIsKept
func SpecOrderIsKept(data []byte, bigEndian, gotBig bool) bool {
	return gotBig == bigEndian
}

// AsUint32IsLittleEndian: the low four bytes of a little-endian code, least
// significant first; nothing (ok false) when there are fewer than four.
func AsUint32IsLittleEndian(data []byte) (value uint32, ok bool) {
	if len(data) < 4 {
		return 0, false
	}
	return hashing.NewHashCode(data, hashing.LittleEndian).AsUint32(), true
}

// go2lean:spec AsUint32IsLittleEndian
func SpecAsUint32IsLittleEndian(data []byte, value uint32, ok bool) bool {
	if len(data) < 4 {
		return !ok && value == 0
	}
	return ok && uint64(value) == uint64(data[0])+256*uint64(data[1])+65536*uint64(data[2])+16777216*uint64(data[3])
}

// AsUint32IsBigEndian: the low four bytes of a big-endian code, most
// significant first.
func AsUint32IsBigEndian(data []byte) (value uint32, ok bool) {
	if len(data) < 4 {
		return 0, false
	}
	return hashing.NewHashCode(data, hashing.BigEndian).AsUint32(), true
}

// go2lean:spec AsUint32IsBigEndian
func SpecAsUint32IsBigEndian(data []byte, value uint32, ok bool) bool {
	if len(data) < 4 {
		return !ok && value == 0
	}
	return ok && uint64(value) == 16777216*uint64(data[0])+65536*uint64(data[1])+256*uint64(data[2])+uint64(data[3])
}

// AsUint64IsLittleEndian: the low eight bytes of a little-endian code;
// nothing when there are fewer than eight.
func AsUint64IsLittleEndian(data []byte) (value uint64, ok bool) {
	if len(data) < 8 {
		return 0, false
	}
	return hashing.NewHashCode(data, hashing.LittleEndian).AsUint64(), true
}

// go2lean:spec AsUint64IsLittleEndian
func SpecAsUint64IsLittleEndian(data []byte, value uint64, ok bool) bool {
	if len(data) < 8 {
		return !ok && value == 0
	}
	var sum uint64
	for i := 0; i < 8; i++ {
		sum += uint64(data[i]) << (8 * i)
	}
	return ok && value == sum
}

// AsUint64IsBigEndian: the low eight bytes of a big-endian code.
func AsUint64IsBigEndian(data []byte) (value uint64, ok bool) {
	if len(data) < 8 {
		return 0, false
	}
	return hashing.NewHashCode(data, hashing.BigEndian).AsUint64(), true
}

// go2lean:spec AsUint64IsBigEndian
func SpecAsUint64IsBigEndian(data []byte, value uint64, ok bool) bool {
	if len(data) < 8 {
		return !ok && value == 0
	}
	var sum uint64
	for i := 0; i < 8; i++ {
		sum += uint64(data[i]) << (8 * (7 - i))
	}
	return ok && value == sum
}

// PadToUint64IsLittleEndian: a little-endian code shorter than eight bytes,
// padded with zeros above (the low bytes, least significant first); eight
// bytes or more read as AsUint64.
func PadToUint64IsLittleEndian(data []byte) uint64 {
	return hashing.NewHashCode(data, hashing.LittleEndian).PadToUint64()
}

// go2lean:spec PadToUint64IsLittleEndian
func SpecPadToUint64IsLittleEndian(data []byte, value uint64) bool {
	var sum uint64
	for i := 0; i < len(data) && i < 8; i++ {
		sum += uint64(data[i]) << (8 * i)
	}
	return value == sum
}

// PadToUint64IsBigEndian: a big-endian code shorter than eight bytes,
// padded with zeros above (so the first byte weighs least); eight bytes or
// more read as AsUint64.
func PadToUint64IsBigEndian(data []byte) uint64 {
	return hashing.NewHashCode(data, hashing.BigEndian).PadToUint64()
}

// go2lean:spec PadToUint64IsBigEndian
func SpecPadToUint64IsBigEndian(data []byte, value uint64) bool {
	var sum uint64
	width := len(data)
	if width > 8 {
		width = 8
	}
	for i := 0; i < width; i++ {
		sum += uint64(data[i]) << (8 * (width - 1 - i))
	}
	return value == sum
}

// EqualOnlyToSameOrder: a code equals itself, and never the same bytes in
// the other order.
func EqualOnlyToSameOrder(data []byte, bigEndian bool) (self, swapped bool) {
	code := hashing.NewHashCode(data, orderOf(bigEndian))
	return code.Equal(code), code.Equal(hashing.NewHashCode(data, orderOf(!bigEndian)))
}

// go2lean:spec EqualOnlyToSameOrder
func SpecEqualOnlyToSameOrder(data []byte, bigEndian, self, swapped bool) bool {
	return self && !swapped
}

// BytesAreACopy: the bytes of a code are its bytes, and changing the copy
// leaves the code's bytes as they were.
func BytesAreACopy(data []byte, bigEndian bool) (length int, same, independent bool) {
	code := hashing.NewHashCode(data, orderOf(bigEndian))
	copied := code.Bytes()
	same = len(copied) == len(data)
	for i := 0; same && i < len(data); i++ {
		same = copied[i] == data[i]
	}
	if len(copied) > 0 {
		copied[0]++
	}
	again := code.Bytes()
	independent = len(again) == len(data)
	for i := 0; independent && i < len(data); i++ {
		independent = again[i] == data[i]
	}
	return len(copied), same, independent
}

// go2lean:spec BytesAreACopy
func SpecBytesAreACopy(data []byte, bigEndian bool, length int, same, independent bool) bool {
	return length == len(data) && same && independent
}

// CombineOrderedOfOneIsItself: one code combined in order is itself, in
// its own order.
func CombineOrderedOfOneIsItself(data []byte, bigEndian bool) (got []byte, gotBig bool) {
	code := hashing.NewHashCode(data, orderOf(bigEndian))
	combined := hashing.CombineOrdered(code)
	return combined.Bytes(), combined.Order() == hashing.BigEndian
}

// go2lean:spec CombineOrderedOfOneIsItself
func SpecCombineOrderedOfOneIsItself(data []byte, bigEndian bool, got []byte, gotBig bool) bool {
	if len(got) != len(data) || gotBig != bigEndian {
		return false
	}
	for i := range data {
		if got[i] != data[i] {
			return false
		}
	}
	return true
}

// CombineUnorderedOfTwoAddsBytes: two codes combined unordered add their
// bytes modulo 256.  Nothing (nil) for codes of different lengths or none.
func CombineUnorderedOfTwoAddsBytes(a, b []byte) []byte {
	if len(a) == 0 || len(a) != len(b) {
		return nil
	}
	return hashing.CombineUnordered(hashing.NewHashCode(a, hashing.LittleEndian),
		hashing.NewHashCode(b, hashing.LittleEndian)).Bytes()
}

// go2lean:spec CombineUnorderedOfTwoAddsBytes
func SpecCombineUnorderedOfTwoAddsBytes(a, b, got []byte) bool {
	if len(a) == 0 || len(a) != len(b) {
		return got == nil
	}
	if len(got) != len(a) {
		return false
	}
	for i := range a {
		if int(got[i]) != (int(a[i])+int(b[i]))%256 {
			return false
		}
	}
	return true
}

// CombineOrderedOfTwoMixesBytes: two codes combined in order take each
// byte of the first times 37, then xor the second's.  Nothing for codes of
// different lengths or none.
func CombineOrderedOfTwoMixesBytes(a, b []byte) []byte {
	if len(a) == 0 || len(a) != len(b) {
		return nil
	}
	return hashing.CombineOrdered(hashing.NewHashCode(a, hashing.LittleEndian),
		hashing.NewHashCode(b, hashing.LittleEndian)).Bytes()
}

// go2lean:spec CombineOrderedOfTwoMixesBytes
func SpecCombineOrderedOfTwoMixesBytes(a, b, got []byte) bool {
	if len(a) == 0 || len(a) != len(b) {
		return got == nil
	}
	if len(got) != len(a) {
		return false
	}
	for i := range a {
		if int(got[i]) != ((int(a[i])*37)%256)^int(b[i]) {
			return false
		}
	}
	return true
}

// functionOf is the hash function the rendezvous and hasher wrappers use,
// by number: 0 Murmur3_128, 1 SipHash-2-4, 2 FarmHash Fingerprint64 and 3
// Fingerprint2011, the 64- and 128-bit functions Rendezvous accepts, and 4
// Murmur3_32 for the hasher; nil for any other number.  (Only the functions
// under test call it.)
func functionOf(function int) hashing.HashFunction {
	switch function {
	case 0:
		return hashing.Murmur3_128()
	case 1:
		return hashing.SipHash24()
	case 2:
		return hashing.FarmHashFingerprint64()
	case 3:
		return hashing.Fingerprint2011()
	case 4:
		return hashing.Murmur3_32()
	}
	return nil
}

// RendezvousOfNoNodes: with no nodes to choose from, the answer is -1,
// whichever wide hash is asked (and -2 for any other function number).
func RendezvousOfNoNodes(function int, key []byte) int {
	if function < 0 || function > 3 {
		return -2
	}
	return hashing.Rendezvous(key, nil, functionOf(function))
}

// go2lean:spec RendezvousOfNoNodes
func SpecRendezvousOfNoNodes(function int, key []byte, got int) bool {
	if function < 0 || function > 3 {
		return got == -2
	}
	return got == -1
}

// RendezvousStringOfNoNodes: the same for string nodes.
func RendezvousStringOfNoNodes(function int, key string) int {
	if function < 0 || function > 3 {
		return -2
	}
	return hashing.RendezvousString(key, nil, functionOf(function))
}

// go2lean:spec RendezvousStringOfNoNodes
func SpecRendezvousStringOfNoNodes(function int, key string, got int) bool {
	if function < 0 || function > 3 {
		return got == -2
	}
	return got == -1
}

// RendezvousOfOneNode: with one node it is the pick, whatever it weighs.
func RendezvousOfOneNode(function int, key, node []byte) int {
	if function < 0 || function > 3 {
		return -2
	}
	return hashing.Rendezvous(key, [][]byte{node}, functionOf(function))
}

// go2lean:spec RendezvousOfOneNode
func SpecRendezvousOfOneNode(function int, key, node []byte, got int) bool {
	if function < 0 || function > 3 {
		return got == -2
	}
	return got == 0
}

// ChunkIndependence: a hasher fed a message in two puts hashes the same
// bytes as HashBytes of the whole message.  Nothing for a split outside
// the message or an unknown function number.
func ChunkIndependence(function int, message []byte, split int) (whole, chunked []byte) {
	if function < 0 || function > 4 || split < 0 || split > len(message) {
		return nil, nil
	}
	f := functionOf(function)
	h := f.NewHasher()
	h.PutBytes(message[:split])
	h.PutBytes(message[split:])
	return f.HashBytes(message).Bytes(), h.Hash().Bytes()
}

// go2lean:spec ChunkIndependence
func SpecChunkIndependence(function int, message []byte, split int, whole, chunked []byte) bool {
	if function < 0 || function > 4 || split < 0 || split > len(message) {
		return whole == nil && chunked == nil
	}
	if len(whole) != len(chunked) {
		return false
	}
	for i := range whole {
		if whole[i] != chunked[i] {
			return false
		}
	}
	return true
}

/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package bitmap_int provides go2lean wrappers and specs directly calling
// pluto/bitmap.  Each wrapper names a property the Dafny model bitmap.dfy
// proves (bitmap.dfy is the proof; this package is search evidence).  The
// specs read bits off the bytes themselves — bit 0 is the most significant
// bit of byte 0 — and never call the package.
package bitmap_int

import (
	"math/bits"

	"github.com/pschlump/pluto/bitmap"
)

// setBitBound keeps a SetBit from growing a buffer beyond what a search
// can build.  (Only the functions under test know it.)
const setBitBound = 256

// copyOf is the buffer SetBit is given: it writes in place when it need not
// grow, and buf is to stay as it was given.  (Only the functions under test
// call it.)
func copyOf(buf []byte) []byte {
	return append([]byte{}, buf...)
}

// GetBitIsTheBit: GetBit is the bit at the offset; -1 for an offset past
// the buffer (which GetBit answers 0).
func GetBitIsTheBit(buf []byte, offset uint64) int {
	if offset >= uint64(len(buf))*8 {
		return -1
	}
	return bitmap.GetBit(buf, offset)
}

// go2lean:spec GetBitIsTheBit
func SpecGetBitIsTheBit(buf []byte, offset uint64, got int) bool {
	if offset >= uint64(len(buf))*8 {
		return got == -1
	}
	return got == (int(buf[offset/8])>>(7-offset%8))%2
}

// SetBitSetsTheBit: after SetBit the bit is the one asked for, and the
// value returned with it is the bit as it was.  Nothing (ok false) for a
// bit that is not 0 or 1, or an offset that would grow past the bound.
func SetBitSetsTheBit(buf []byte, offset uint64, bit int) (ok bool, previous, now int) {
	if (bit != 0 && bit != 1) || offset >= setBitBound {
		return false, 0, 0
	}
	rv, previous, err := bitmap.SetBit(copyOf(buf), offset, bit)
	if err != nil {
		return false, 0, 0
	}
	return true, previous, bitmap.GetBit(rv, offset)
}

// go2lean:spec SetBitSetsTheBit
func SpecSetBitSetsTheBit(buf []byte, offset uint64, bit int, ok bool, previous, now int) bool {
	if (bit != 0 && bit != 1) || offset >= setBitBound {
		return !ok && previous == 0 && now == 0
	}
	was := 0
	if offset/8 < uint64(len(buf)) {
		was = (int(buf[offset/8]) >> (7 - offset%8)) % 2
	}
	return ok && now == bit && previous == was
}

// SetBitKeepsOtherBits: after SetBit every other bit of the buffer reads
// as it did.
func SetBitKeepsOtherBits(buf []byte, offset uint64, bit int, other uint64) (ok, same bool) {
	if (bit != 0 && bit != 1) || offset >= setBitBound || other == offset || other >= uint64(len(buf))*8 {
		return false, false
	}
	rv, _, err := bitmap.SetBit(copyOf(buf), offset, bit)
	if err != nil {
		return false, false
	}
	return true, bitmap.GetBit(rv, other) == bitmap.GetBit(buf, other)
}

// go2lean:spec SetBitKeepsOtherBits
func SpecSetBitKeepsOtherBits(buf []byte, offset uint64, bit int, other uint64, ok, same bool) bool {
	if (bit != 0 && bit != 1) || offset >= setBitBound || other == offset || other >= uint64(len(buf))*8 {
		return !ok && !same
	}
	return ok && same
}

// SetBitBadBitChangesNothing: a bit that is not 0 or 1 is an error, and
// the buffer comes back as it was.  Nothing (unchanged false) for an
// offset past the package's maximum, which is an error of its own.
func SetBitBadBitChangesNothing(buf []byte, offset uint64, bit int) (unchanged bool) {
	if offset > bitmap.MaxBitOffset {
		return false
	}
	rv, _, err := bitmap.SetBit(copyOf(buf), offset, bit)
	if err == nil || len(rv) != len(buf) {
		return false
	}
	for i := range buf {
		if rv[i] != buf[i] {
			return false
		}
	}
	return true
}

// go2lean:spec SetBitBadBitChangesNothing
func SpecSetBitBadBitChangesNothing(buf []byte, offset uint64, bit int, unchanged bool) bool {
	if offset > 4294967295 {
		return !unchanged
	}
	return unchanged == (bit != 0 && bit != 1)
}

// BitCountWholeIsSumOfOnes: BitCount over the whole buffer, in bytes, is
// the sum of the ones in its bytes.
func BitCountWholeIsSumOfOnes(buf []byte) int64 {
	return bitmap.BitCount(buf, 0, -1, bitmap.ByteUnit)
}

// go2lean:spec BitCountWholeIsSumOfOnes
func SpecBitCountWholeIsSumOfOnes(buf []byte, count int64) bool {
	var sum int64
	for _, b := range buf {
		sum += int64(bits.OnesCount8(b))
	}
	return count == sum
}

// BitCountIsWithinRange: a count is between zero and the buffer's bits,
// for either unit; nothing (ok false) for any other unit.
func BitCountIsWithinRange(buf []byte, start, end int64, unit int) (ok bool, count int64) {
	if unit != 0 && unit != 1 {
		return false, 0
	}
	return true, bitmap.BitCount(buf, start, end, bitmap.Unit(unit))
}

// go2lean:spec BitCountIsWithinRange
func SpecBitCountIsWithinRange(buf []byte, start, end int64, unit int, ok bool, count int64) bool {
	if unit != 0 && unit != 1 {
		return !ok && count == 0
	}
	return ok && count >= 0 && count <= int64(len(buf))*8
}

// BitPosFoundIsThatBit: where BitPos says the bit is, the bit is; nothing
// found comes back as -1.  Nothing (ok false) for a bit or a unit out of
// range.
func BitPosFoundIsThatBit(buf []byte, bit int, start, end int64, unit int, endGiven bool) (ok bool, pos int64, found bool, value int) {
	if (bit != 0 && bit != 1) || (unit != 0 && unit != 1) {
		return false, 0, false, 0
	}
	pos, found = bitmap.BitPos(buf, bit, start, end, bitmap.Unit(unit), endGiven)
	if found {
		value = bitmap.GetBit(buf, uint64(pos))
	}
	return true, pos, found, value
}

// go2lean:spec BitPosFoundIsThatBit
func SpecBitPosFoundIsThatBit(buf []byte, bit int, start, end int64, unit int, endGiven bool, ok bool, pos int64, found bool, value int) bool {
	if (bit != 0 && bit != 1) || (unit != 0 && unit != 1) {
		return !ok && pos == 0 && !found && value == 0
	}
	if !ok {
		return false
	}
	if !found {
		return pos == -1
	}
	return pos >= 0 && pos <= int64(len(buf))*8 && value == bit
}

// BitOpNotTwiceIsItself: complementing a buffer twice gives the buffer.
func BitOpNotTwiceIsItself(src []byte) (same bool) {
	twice := bitmap.BitOpNot(bitmap.BitOpNot(src))
	same = len(twice) == len(src)
	for i := 0; same && i < len(src); i++ {
		same = twice[i] == src[i]
	}
	return same
}

// go2lean:spec BitOpNotTwiceIsItself
func SpecBitOpNotTwiceIsItself(src []byte, same bool) bool {
	return same
}

// BitOpAndWithItselfIsItself: one source ANDed is a copy of itself.
func BitOpAndWithItselfIsItself(src []byte) (same bool) {
	and := bitmap.BitOpAnd(src)
	same = len(and) == len(src)
	for i := 0; same && i < len(src); i++ {
		same = and[i] == src[i]
	}
	return same
}

// go2lean:spec BitOpAndWithItselfIsItself
func SpecBitOpAndWithItselfIsItself(src []byte, same bool) bool {
	return same
}

// BitOpXorWithItselfIsZero: a source XORed with itself is all zero bytes,
// as long as the source.
func BitOpXorWithItselfIsZero(src []byte) (length int, zero bool) {
	xor := bitmap.BitOpXor(src, src)
	zero = true
	for _, b := range xor {
		zero = zero && b == 0
	}
	return len(xor), zero
}

// go2lean:spec BitOpXorWithItselfIsZero
func SpecBitOpXorWithItselfIsZero(src []byte, length int, zero bool) bool {
	return length == len(src) && zero
}

// BitOpOfNoSourceIsEmpty: AND, OR and XOR of no sources are empty.
func BitOpOfNoSourceIsEmpty(operation int) (length int, ok bool) {
	var got []byte
	switch operation {
	case 0:
		got = bitmap.BitOpAnd()
	case 1:
		got = bitmap.BitOpOr()
	case 2:
		got = bitmap.BitOpXor()
	default:
		return 0, false
	}
	return len(got), true
}

// go2lean:spec BitOpOfNoSourceIsEmpty
func SpecBitOpOfNoSourceIsEmpty(operation int, length int, ok bool) bool {
	if operation < 0 || operation > 2 {
		return !ok && length == 0
	}
	return ok && length == 0
}

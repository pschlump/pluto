/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

// Package crc_int provides go2lean wrappers and specs directly calling
// pluto/crc.  Each wrapper names a property the Dafny model crc.dfy proves
// (crc.dfy is the proof; this package is search evidence); the specs state
// the expected answer without going through a table or an update.
package crc_int

import "github.com/pschlump/pluto/crc"

// UpdateKeepsOnEmpty32: an update of no bytes leaves the running value.
func UpdateKeepsOnEmpty32(poly, running uint32) uint32 {
	return crc.Update32(running, crc.MakeTable32(poly), nil)
}

// go2lean:spec UpdateKeepsOnEmpty32
func SpecUpdateKeepsOnEmpty32(poly, running, got uint32) bool {
	return got == running
}

// ChecksumEmptyIsZero32: the checksum of no bytes is zero.
func ChecksumEmptyIsZero32(poly uint32) uint32 {
	return crc.Checksum32(nil, crc.MakeTable32(poly))
}

// go2lean:spec ChecksumEmptyIsZero32
func SpecChecksumEmptyIsZero32(poly, got uint32) bool {
	return got == 0
}

// ChecksumIsUpdateFromZero32: a checksum is an update of zero.
func ChecksumIsUpdateFromZero32(poly uint32, data []byte) (checksum, fromZero uint32) {
	tab := crc.MakeTable32(poly)
	return crc.Checksum32(data, tab), crc.Update32(0, tab, data)
}

// go2lean:spec ChecksumIsUpdateFromZero32
func SpecChecksumIsUpdateFromZero32(poly uint32, data []byte, checksum, fromZero uint32) bool {
	return checksum == fromZero
}

// UpdateAppends32: updating with a then b is updating with a + b.
func UpdateAppends32(running, poly uint32, a, b []byte) (two, whole uint32) {
	tab := crc.MakeTable32(poly)
	both := make([]byte, 0, len(a)+len(b))
	both = append(both, a...)
	both = append(both, b...)
	return crc.Update32(crc.Update32(running, tab, a), tab, b), crc.Update32(running, tab, both)
}

// go2lean:spec UpdateAppends32
func SpecUpdateAppends32(running, poly uint32, a, b []byte, two, whole uint32) bool {
	return two == whole
}

// UpdateKeepsOnEmpty64: an update of no bytes leaves the running value.
func UpdateKeepsOnEmpty64(poly, running uint64) uint64 {
	return crc.Update64(running, crc.MakeTable64(poly), nil)
}

// go2lean:spec UpdateKeepsOnEmpty64
func SpecUpdateKeepsOnEmpty64(poly, running, got uint64) bool {
	return got == running
}

// ChecksumEmptyIsZero64: the checksum of no bytes is zero.
func ChecksumEmptyIsZero64(poly uint64) uint64 {
	return crc.Checksum64(nil, crc.MakeTable64(poly))
}

// go2lean:spec ChecksumEmptyIsZero64
func SpecChecksumEmptyIsZero64(poly, got uint64) bool {
	return got == 0
}

// ChecksumIsUpdateFromZero64: a checksum is an update of zero.
func ChecksumIsUpdateFromZero64(poly uint64, data []byte) (checksum, fromZero uint64) {
	tab := crc.MakeTable64(poly)
	return crc.Checksum64(data, tab), crc.Update64(0, tab, data)
}

// go2lean:spec ChecksumIsUpdateFromZero64
func SpecChecksumIsUpdateFromZero64(poly uint64, data []byte, checksum, fromZero uint64) bool {
	return checksum == fromZero
}

// UpdateAppends64: updating with a then b is updating with a + b.
func UpdateAppends64(running, poly uint64, a, b []byte) (two, whole uint64) {
	tab := crc.MakeTable64(poly)
	both := make([]byte, 0, len(a)+len(b))
	both = append(both, a...)
	both = append(both, b...)
	return crc.Update64(crc.Update64(running, tab, a), tab, b), crc.Update64(running, tab, both)
}

// go2lean:spec UpdateAppends64
func SpecUpdateAppends64(running, poly uint64, a, b []byte, two, whole uint64) bool {
	return two == whole
}

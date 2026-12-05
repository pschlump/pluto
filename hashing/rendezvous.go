/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package hashing

// RendezvousString selects a node by highest random weight (rendezvous
// hashing). It returns -1 for an empty node list. The hash input is the
// length-framed sequence key, node, so concatenation ambiguities cannot change
// assignments. Equal hash weights choose the lowest input index; duplicate node
// strings therefore make the earliest duplicate win. Distinct node identities
// are independent of input order. A nil function or a hash shorter than 64 bits
// panics.
//
// Complexity is O(len(nodes)) hash computations and O(1) auxiliary space.
// Removing a node remaps only keys assigned to it; adding a node moves only keys
// for which the new node wins.
func RendezvousString(key string, nodes []string, function HashFunction) int {
	if len(nodes) == 0 {
		return -1
	}
	if function == nil {
		panic("hashing: RendezvousString requires a non-nil hash function")
	}
	bestIndex, bestWeight := -1, uint64(0)
	for index, node := range nodes {
		hasher := function.NewHasher()
		hasher.PutUint64(uint64(len(key)))
		hasher.PutString(key)
		hasher.PutUint64(uint64(len(node)))
		hasher.PutString(node)
		code := hasher.Hash()
		if code.Bits() < 64 {
			panic("hashing: RendezvousString requires a hash of at least 64 bits")
		}
		weight := code.PadToUint64()
		if bestIndex == -1 || weight > bestWeight {
			bestIndex, bestWeight = index, weight
		}
	}
	return bestIndex
}

// Rendezvous is RendezvousString for arbitrary byte strings. Node and key
// slices are read only and are not retained.
func Rendezvous(key []byte, nodes [][]byte, function HashFunction) int {
	if len(nodes) == 0 {
		return -1
	}
	if function == nil {
		panic("hashing: Rendezvous requires a non-nil hash function")
	}
	bestIndex, bestWeight := -1, uint64(0)
	for index, node := range nodes {
		hasher := function.NewHasher()
		hasher.PutUint64(uint64(len(key)))
		hasher.PutBytes(key)
		hasher.PutUint64(uint64(len(node)))
		hasher.PutBytes(node)
		code := hasher.Hash()
		if code.Bits() < 64 {
			panic("hashing: Rendezvous requires a hash of at least 64 bits")
		}
		weight := code.PadToUint64()
		if bestIndex == -1 || weight > bestWeight {
			bestIndex, bestWeight = index, weight
		}
	}
	return bestIndex
}

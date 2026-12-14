# Phase 45 verification report

## Scope

`roaring`.

## Evidence

- `verification/dafny/roaring.dfy` verifies high/low split-and-join, inclusive rank bounds, rank/select agreement for ordered unique sequences, positive bit weights and membership, and exact intersection/union/difference/xor membership laws. Dafny verified 20 declarations with no errors.
- `verification/dafny/phase45_diff_test.go` compares split/join, four ranks, three selects, four algebra cardinalities, and bit membership against real Go.
- Real-Go regression crosses the 4,096/4,097 array-bitset boundary, checks inclusive rank and bitset select, and verifies clone/freeze independence from later mutation. Existing randomized model tests exercise mutation and algebra across representations.
- The production package suite passed. The SHA-256 manifest and README Formal Verification section record the source boundary.

## Mutation analysis

Seven exact-source mutations broke duplicate cardinality, conversion threshold, inclusive rank mask, bitset select, deep cloning, difference, and xor. Real package tests killed 7/7. Every source was restored in `finally`.

## Claim boundary

The Dafny model proves mathematical set and sequence laws and representative bit arithmetic. Slice non-aliasing and production container invariants are covered by real-Go regression/model tests rather than a separate Gobra ownership proof. Go integer and bit-operation semantics are trusted.

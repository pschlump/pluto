# Phase 47 verification report

Scope: `cuckoo_filter`.

## Proofs and checks

- `verification/dafny/cuckoo_filter.dfy` verifies 13 declarations. Bit-vector
  reasoning proves alternate-bucket involution for a fixed power-of-two mask.
  Sequence lemmas prove swap involution and membership preservation; arithmetic
  establishes nonzero fingerprints, the eight-duplicate limit, and the kick
  bound.
- `verification/gobra/cuckoo_filter/cuckoo_filter.gobra` verifies the nonzero
  result, duplicate-limit predicate, and bounded-kick precondition.
- The Dafny differential test compares the public duplicate/count behavior.
  Package-internal Go tests exhaust the production mask's alternate involution
  for representative fingerprints and compare exact bucket arrays before and
  after a failed insertion. Real-Go regressions cover legal-operation false
  negatives, deletion/count conservation, fingerprint width, and membership.
- Seven exact-source mutations were killed: alternate XOR, duplicate limit,
  kick bound, rollback order, insert count, delete count, and Clear count.

## Claim boundary

Hash uniformity, the configured false-positive probability, and load-factor
behavior are empirical assumptions. The proof does not establish a numeric FPP
bound. Deleting an absent colliding key remains outside the legal-use contract.
The Dafny mask lemma uses a fixed 4-bit mask; production Go tests exercise the
actual configured mask and implementation.

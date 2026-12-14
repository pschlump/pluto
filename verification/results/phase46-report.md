# Phase 46 verification report

Scope: `bk_tree` and `minhash`.

## Proofs and checks

- `verification/dafny/metric_minhash.dfy` verifies 11 declarations. It proves
  pruning completeness from all three triangle inequalities, transitive
  distance/insertion ordering, bounded equal-position counts, explicit empty-set
  similarity, and that a shared band satisfies the candidate predicate.
- `verification/gobra/bk_tree/bk_tree.gobra` verifies the integer pruning and
  minimum helpers. `verification/gobra/minhash/minhash.gobra` verifies the copy
  contents and fractional source/full destination slice permissions for Freeze.
- The Dafny driver and real-Go differential test compare pruning outcomes,
  signature agreement, and empty-set behavior. Real-Go regressions cover exact
  radius boundaries, distance/insertion ties, duplicate insertion, snapshots,
  Freeze independence, replacement, stale-band removal, removal, and stable
  candidate order.
- Eight exact-source mutations were killed: pruning boundary, BK result order,
  MinHash minimum, Freeze copy, empty-set result, seed compatibility, LSH band
  insertion, and candidate order.

## Claim boundary

Metric laws and deterministic hashes are assumptions. The Dafny band model
abstracts Murmur3 hashing; production tests check the actual implementation.
MinHash estimator accuracy and LSH recall remain probabilistic properties. The
existing fixed-family accuracy test is empirical evidence, not a proved
false-candidate or false-negative bound.

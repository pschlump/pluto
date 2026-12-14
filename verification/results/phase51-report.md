# Phase 51 verification report

Scope: `roaring_ts`, `cuckoo_filter_ts`, and `r_tree_ts`.

## Proofs and checks

- `verification/specs/ts_new_twins.tla` models shared readers, exclusive writers,
  stable snapshots, Lock/Nl compound writes, bounded fingerprints, and separate
  left/right operand snapshots followed by lock-free algebra. TLC checked 7,650
  distinct states at depth 20 with no type, mutual-exclusion, snapshot, or
  algebra-bound violation.
- `verification/gobra/ts_new_twins/ts_new_twins.gobra` verifies three concurrent
  wrapper operations against a shared mutex invariant protecting bitmap,
  fingerprint, and tree-entry state.
- All three package suites and the Phase 51 regression tests passed with
  `go test -race`. Existing tests exercise concurrent mutation/reads, zero/nil
  behavior, snapshots, and Lock/Nl compounds. New tests run opposite-way roaring
  unions concurrently and check R-tree All/Overlaps snapshots after mutation.
- Seven exact-source lock-removal mutations were killed under the race detector:
  roaring Add/snapshot, filter Insert/Contains, and tree Insert/Overlaps/All.

## Claim boundary

TLA+ verifies the bounded lock/snapshot protocol; sequential bitmap, filter, and
R-tree laws are covered by Phases 45, 47, and 49. Operand-at-a-time algebra avoids
holding two locks and therefore avoids opposite-way lock cycles; operands can
represent different instants. Gobra v26.09 provides a `sync.Mutex` stub but no
`sync.RWMutex` stub, so its proof covers the exclusive ownership core while the
RWMutex reader/writer protocol is covered by TLC and race-detector tests.

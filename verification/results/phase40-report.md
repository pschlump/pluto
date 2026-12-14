# Phase 40 verification report

## Scope

Six thread-safe cache and probabilistic packages: `lru_ts`, `lfu_ts`, `tiny_lfu_ts`, `bloom_ts`, `bloom_filter_ts`, and `hyperloglog_ts`.

## Evidence

- `verification/specs/ts_caches_probabilistic.tla` models shared readers, exclusive writers, monotonic bit merges, exact cached cardinality, merge snapshots, and an epoch-stamped event ring. TLC checked 2,484 distinct states at depth 20; mutual exclusion, count-cache consistency, snapshot refinement, and stale-event suppression held.
- Real-Go regression performs 800 concurrent Bloom additions and checks membership of every inserted value.
- All six production package suites passed with `go test -race`.
- SHA-256 manifests and README claim sections pin exact sources and the bounded model.

## Mutation analysis

Five exact-source mutations removed LRU put, LFU touch, TinyLFU sketch increment, Bloom add, and HyperLogLog add locking. All 5/5 were killed under the race detector; every source was restored in `finally`.

## Claim boundary

Cache policy semantics and probabilistic approximation bounds retain their earlier differential evidence. This phase's TLA+ claim is the bounded lock/merge/event protocol; race-detector runs connect representative production operations to that protocol without claiming whole-program linearizability or exact cardinality estimates.

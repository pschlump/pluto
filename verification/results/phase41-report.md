# Phase 41 verification report

## Scope

Three disk-backed packages: `b_tree_disk_ts`, `hash_index_disk_ts`, and `lru_disk_ts`.

## Evidence

- `verification/specs/disk_indexes.tla` separates durable pages from volatile cached pages and models exclusive writers, commits, two bounded crashes, and recovery. TLC checked 323 distinct states at depth 11; single ownership, crash owner release, recovery-to-durable state, and directory bounds held.
- All three production suites passed with `go test -race`, including their crash recovery, close/reopen persistence, corruption, and concurrency tests.
- A real-Go regression writes an LRU disk value, constructs a fresh cache over the same directory, and checks reindexing and retrieval.
- SHA-256 manifests pin exact sources, routes, assumptions, and proof files.

## Mutation analysis

Five exact-source mutations removed LRU put, B-tree insert, and hash-index insert locks and replaced both disk stores' dirty-block journal snapshots with zeroed buffers. All 5/5 were killed by real package suites; every source was restored in `finally`. Initial fsync-elision mutants survived because ordinary process-level tests cannot simulate power loss, so the final set uses observable journal-snapshot corruption instead.

## Claim boundary

The model proves safety for a bounded abstract commit/recovery protocol. Production crash tests exercise write-ahead-log replay and persistence at process boundaries. Physical storage durability, filesystem crash semantics, and the Go runtime remain trusted; no claim of unbounded crash freedom or physical power-failure testing is made.

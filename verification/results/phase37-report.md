# Phase 37 verification report

## Scope

Seventeen thread-safe linear containers: `stack_ts`, `stack_sll_ts`, `queue_ts`, `bag_ts`, `dqueue_ts`, `evicting_queue_ts`, `sll_ts`, `dll_ts`, `quicklist_ts`, `stream_ts`, `union_find_ts`, `heap_ts`, `heap_sort_ts`, `priority_queue_ts`, `multiway_pq_ts`, `min_max_pq_ts`, and `index_pq_ts`.

## Evidence

- `verification/specs/ts_linear.tla` models three workers acquiring one lock for reads, bounded writes, and eager snapshots. TLC exhaustively checked 205,140 distinct states at depth 20; mutual exclusion, snapshot stability, and read bounds held.
- Real-Go regressions exercise concurrent stack pushes and queue enqueues, snapshot stability under later mutation, queue draining, concurrent union/find path compression, and stream `Lock`/`Nl*`/`Unlock` compound operations.
- All 17 production package test suites passed with `go test -race`.
- SHA-256 manifests pin every non-test Go source file in each package. Existing READMEs received bounded-verification claim sections.

## Mutation analysis

Five exact-source mutations removed stack write locking, stack snapshot copying, queue read locking, union-find write locking, and heap pop locking. All 5/5 were killed by real package tests under the race detector. Every source was restored in `finally`.

## Claim boundary

The TLC model establishes safety of the bounded abstract protocol. The real-Go tests connect those properties to representative implementations and exercise every listed package under the race detector; they do not constitute a whole-program linearizability proof. Go scheduling and runtime primitives remain trusted.

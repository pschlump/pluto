# Phase 39 verification report

## Scope

Twenty thread-safe hash, map, graph, and spatial packages: `hash_tab_ts`, `hash_tab_bt_ts`, `hash_tab_dll_ts`, `hash_grow_ts`, `hash_set_ts`, `cuckoo_ts`, `cuckoo_grow15_ts`, `sharded_hash_ts`, `bimap_ts`, `linked_hash_map_ts`, `multiset_ts`, `multimap_ts`, `table_ts`, `graph_ts`, `digraph_ts`, `dijkstra_ts`, `mst_ts`, `bellman_ford_ts`, `floyd_warshall_ts`, and `kd_tree_ts`.

## Evidence

- `verification/specs/ts_hashes_graphs.tla` models shared readers, exclusive writers, atomic multi-key insertion, graph edges, and resizing under a write lock. TLC checked 22,912 distinct states at depth 25; mutual exclusion, resize safety, and map read/snapshot refinement held.
- Real-Go regression inserts 800 distinct keys concurrently, checks exact length, and verifies that an iterator snapshot does not observe 100 later insertions.
- A new bimap regression concurrently inserts 800 unique key/value pairs and checks both associations.
- All 20 production package suites passed with `go test -race`.
- SHA-256 manifests and README claim sections pin the exact sources and bounded model.

## Mutation analysis

Five exact-source mutations removed hash insertion locking, growing-table upsert locking, bimap put locking, graph edge insertion locking, and sharded-stripe locking. All 5/5 were killed under the race detector; sources were restored in `finally`.

## Claim boundary

The model proves the bounded abstract locking/resizing protocol and monotonic map refinement. Concrete hash algorithms, graph algorithms, and spatial searches retain their earlier semantic evidence and production tests; this phase adds concurrency checks rather than a whole-program linearizability proof.

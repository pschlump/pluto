# hnsw notes

Incremental generic HNSW with deterministic random levels, greedy upper layers,
bounded best-first layer search, diversified neighbor selection, M/2M degree
limits, copied vectors, and stable distance/insertion ties. Config defaults M=16,
EfConstruction=200; nil distance is Euclidean. Search efSearch defaults to
max(k,EfConstruction). Approximate recall is explicitly measured against
vector_search on seeded clustered data. Delete tombstones IDs, removes links, and
reconnects/prunes neighbors; All/Search/Vector exclude deleted entries. Compact
storage supports float32, signed scalar int8, unsigned byte, and product codes.
MaxMemoryBytes prechecks an estimated graph/vector size before mutation; MemoryBytes
reports that estimate. Compact vectors reconstruct for Distance, trading speed for
memory. SearchFiltered traverses rejected vertices but retains only accepted IDs in
its bounded result candidate set. ExactSearch scans all accepted live vectors with
one query validation and exact typed top-k selection. DistanceTo and ordinary Float64
search avoid vector copies; typed candidate heaps avoid container/heap's any conversions.
Queries limit sorting to k returned results, and pooled generation-stamped visited arrays
replace per-query maps without clearing on ordinary reuse. Pool capacity scales with graph
size and is not an additional hard memory limit. Snapshot and Restore provide
validated deep-copy graph persistence with caller-supplied configuration. No locking
or embedding generation. Custom distances must be deterministic and total.

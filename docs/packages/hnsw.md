# hnsw notes

Incremental generic HNSW with deterministic random levels, greedy upper layers,
bounded best-first layer search, diversified neighbor selection, M/2M degree
limits, copied vectors, and stable distance/insertion ties. Config defaults M=16,
EfConstruction=200; nil distance is Euclidean. Search efSearch defaults to
max(k,EfConstruction). Approximate recall is explicitly measured against
vector_search on seeded clustered data. No deletion, locking, persistence, or
embedding generation. Custom distances must be deterministic and total.

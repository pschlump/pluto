# Phase 50 verification report

Scope: `hnsw`.

## Proofs and checks

- `verification/dafny/hnsw.dfy` verifies 13 declarations. It proves strict
  distance/insertion-order comparisons, M/2M degree caps, bounded candidate
  retention and subset preservation, diversified-neighbor acceptance,
  greedy-descent progress, and visited-set monotonicity.
- `verification/gobra/hnsw/hnsw.gobra` verifies candidate ordering, degree-cap,
  and greedy-progress arithmetic.
- The Dafny differential test compares caps and stable top-k results with a real
  index. Package-internal tests validate every node/ID mapping, level/link
  bound, and M/2M degree cap across 160 insertions; compare identical seeded
  graphs; check bounded sorted unique search candidates; exercise diversified
  selection; and prove Search leaves a deep graph snapshot unchanged. Existing
  tests cover vector copying and recall against exact search.
- Ten exact-source mutations cover input/output vector copies, level assignment,
  greedy progress, visited membership, candidate bounds, diversification, base
  degree, stable ordering, and distance validation.

## Claim boundary

No exact-nearest-neighbor theorem is claimed. The existing 600-vector,
100-query workload checks recall@10 >= 0.95 as an empirical distribution and
parameter property. Floating-point distances, custom-distance contracts, seeded
PRNG behavior, and concrete recursive graph ownership are checked in real Go;
Dafny models their integer graph/search laws.

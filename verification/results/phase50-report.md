# Phase 50 verification report

Scope: `hnsw`, re-verified after the Lucene M6 compact-storage, deletion,
filtered/exact-search, memory-limit, and snapshot changes.

## Proofs and checks

- `verification/dafny/hnsw.dfy` verifies 28 declarations. It proves strict
  distance/insertion-order comparisons, M/2M degree caps, bounded candidate
  retention and subset preservation, diversified-neighbor acceptance,
  greedy-descent progress, visited-set monotonicity, live-count deletion,
  searchable restored links, first-entry restart, nonzero generation wrap,
  atomic memory rejection, and product-code bounds.
- `verification/gobra/hnsw/hnsw.gobra` verifies candidate ordering, degree-cap,
  greedy-progress, first-entry, and memory-rejection arithmetic.
- The Dafny differential test compares caps, stable top-k results, live counts,
  and rejected-add memory behavior with a real index. Package-internal tests
  validate every live node/ID mapping, level/link bound, and M/2M degree cap;
  compare identical seeded graphs; exercise diversified selection and candidate
  limits; and prove queries leave a deep graph snapshot unchanged.
- New regressions cover concurrent readers under the race detector, exact and
  filtered reference comparisons, deletion of the highest-level entry, reused
  IDs across tombstones, all-tombstone snapshot round trips, restart after all
  live nodes are deleted, hostile links and compact codes, float32 overflow,
  memory-rejection atomicity, and visited-generation wrap.
- Twenty-six exact-source mutations cover input/output vector copies, level
  assignment, greedy progress, visited membership, candidate bounds,
  diversification, base degree, stable ordering, distance validation, first
  entry, compact finiteness, memory rejection, deletion/filter semantics,
  generation clearing, and snapshot validation. All 26 were killed.

## Production defects corrected

Re-verification found and fixed restore failures for valid tombstone snapshots,
including deleted high-level entries and IDs reused after deletion. Restore now
handles an all-tombstone graph and rejects malformed product codes, non-finite
float32 values, self/duplicate/excess links, and links to lower-level or deleted
nodes. Add now restarts correctly when every prior node is a tombstone and
rejects finite float64 inputs that overflow float32 storage. The Phase 52
integration suite also exposed raw-vs-normalized degree validation during
restore; Restore now consistently uses the normalized configuration for degree
checks and memory accounting.

## Claim boundary

No exact-nearest-neighbor theorem is claimed for approximate HNSW search.
`ExactSearch` is checked against the exact vector-search implementation. The
existing 600-vector, 100-query workload checks recall@10 >= 0.95 as an empirical
distribution and parameter property. Floating-point distances, compact codecs,
custom-distance contracts, seeded PRNG behavior, and concrete graph ownership
are checked in real Go; Dafny models their integer graph/search laws.

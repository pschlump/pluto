# Phase 44 verification report

## Scope

`astar` and `vector_search`, including the Lucene M6 product-quantizer implementation in `vector_search/quantize.go`.

## Evidence

- `verification/dafny/astar_vector.dfy` verifies nonnegative relaxation, cheaper-route reopening, exact path-cost summation, stale-entry detection, transitive stable distance ordering, zero identical squared distance, nearest-centroid minimality and first-center tie-breaking, and bounded-code center selection. Dafny verified 18 declarations with no errors.
- `verification/dafny/phase44_diff_test.go` compares path cost, direct and reopened relaxations, stale detection, four squared distances, nearest and tied centroid choices, and decoding against real Go.
- Real-Go regressions check reopened-path reconstruction and exact cost, stable top-k ordering, deterministic product codes, Lloyd centroid means, decode ownership, and invalid quantizer configurations.
- `vector_search/phase44_verification_test.go` connects nearest-centroid, tie, mean, code, and dimension properties to the production package's mutation suite.
- Both production package suites passed. Regenerated SHA-256 manifests include `vector_search/quantize.go`; the README Formal Verification section records the expanded source boundary.

## Mutation analysis

Twelve exact-source mutations broke stale-entry handling, positive-cost acceptance, `g+h` priority, reopening, stable ordering, top-k truncation, nearest-centroid tie-breaking, code bounds and values, decoded shape, dimension divisibility, and Lloyd averaging. Real package tests killed 12/12. Every source was restored in `finally`.

## Claim boundary

The verified model establishes bounded relaxation, ordering, and exact integer arithmetic laws. A* optimality for admissible heuristics, floating-point rounding/overflow behavior, cosine zero-vector handling, and floating-point Lloyd-update behavior are covered by real-Go tests rather than a separate IEEE-754 formalization. Differential cases use exact integer-representable distances. Empty-cluster replacement is deterministic for a fixed seed and input order; no statistical compression or recall guarantee is claimed.

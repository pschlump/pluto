# Phase 44 verification report

## Scope

`astar` and `vector_search`.

## Evidence

- `verification/dafny/astar_vector.dfy` verifies nonnegative relaxation, cheaper-route reopening, exact path-cost summation, stale-entry detection, transitive stable distance ordering, and zero identical squared distance. Dafny verified 12 declarations with no errors.
- `verification/dafny/phase44_diff_test.go` compares path cost, direct and reopened relaxations, stale detection, and four squared distances against real Go.
- Real-Go regressions check reopened-path reconstruction and exact cost, plus stable top-k ordering for equal vector distances.
- Both production package suites passed. SHA-256 manifests and README Formal Verification sections record the source boundary.

## Mutation analysis

Six exact-source mutations broke stale-entry handling, positive-cost acceptance, `g+h` priority, reopening, stable ordering, and top-k truncation. Real package tests killed 6/6. An initial stale-entry mutation was observationally redundant because stale higher-cost entries cannot change the optimal result; it was replaced with an effective valid-entry mutation. Every source was restored in `finally`.

## Claim boundary

The verified model establishes bounded relaxation and ordering laws. A* optimality for admissible heuristics, floating-point rounding/overflow behavior, and cosine zero-vector handling are covered by the existing production tests rather than a separate IEEE-754 formalization. Differential cases use exact integer-representable distances.

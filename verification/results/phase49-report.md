# Phase 49 verification report

Scope: `r_tree`.

## Proofs and checks

- `verification/dafny/r_tree.dfy` verifies 14 declarations. It proves inclusive
  rectangle overlap, bounding-box containment, completeness of linear overlap
  filtering, split occupancy/entry preservation, and exact-index deletion with
  order and multiset preservation.
- `verification/gobra/r_tree/r_tree.gobra` verifies the pure finite-geometry
  abstraction: validity, inclusive intersection, and combined-bound containment.
- The Dafny differential test checks touching overlap, a split, exact deletion,
  and ordered query results against the real tree. Existing randomized tests
  compare queries with a linear model. Package-internal tests force quadratic
  splits and delete 180 entries one at a time, validating common leaf depth,
  occupancy, parent/child bounds, and count after every deletion. Snapshot and
  exact-value deletion tests cover ordering and duplicate semantics.
- Eight exact-source mutations were killed: bounds ordering, combined minima,
  split minimum, exact deletion, overlap traversal, root condensation,
  underflow rebuilding, and insertion ordering.

## Claim boundary

Dafny uses integer rectangles to state exact geometry and sequence laws. Real-Go
tests cover IEEE-754 NaN/infinity rejection, overflow/NaN area handling, and
custom equality. The split model proves preservation for every valid partition
size; deterministic quadratic seed/assignment behavior and recursive ownership
are checked by direct package tests. Asymptotic bounds remain implementation
analysis rather than a verified complexity theorem.

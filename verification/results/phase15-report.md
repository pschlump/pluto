# Phase 15 — AVL tree and TreeSet

Date: 2026-12-13
Branch: `verify/phase-15-avl-and-tree-set`

## Scope and gate

Phase 15 covers `avl_tree` (6 production Go files) and `tree_set` (4). The proof
routes are Dafny 4.11.0 with Z3 4.16.0, Gobra v26.09 with Z3 4.16.0, executable
Dafny differential tests, deterministic real-Go regressions, and the complete
`make -C verification all` gate. Production Go is unchanged.

## Measured results

- Full `make -C verification all`: **passed** in **1307.00 seconds real time**,
  including all earlier-phase manifests, proofs, differential tests, Go/Lean
  checks, Gobra models, and mutation campaigns.
- `verification/dafny/avl_tree.dfy`: **39 verification units, 0 errors**. The
  unbounded recursive model proves sorted membership, cached heights, AVL
  balance, single/double rotations, insertion/deletion, Floor/Ceil/Index/closed
  Range, exact linear set algebra, and balanced midpoint construction.
- `verification/dafny/tree_set.dfy`: proves union/intersection/difference and
  subset, proper-subset, and disjointness laws over finite sets.
- `verification/dafny/phase15_driver.dfy`: verifies and compiles as the
  executable oracle.
- `TestPhase15AVLAndTreeSetDiff`: **80 seeded trials × 90 operations for each
  real Go tree type**, comparing length, complete ordered contents, Floor/Ceil,
  Index, and closed Range after every operation.
- `TestPhase15TreeSetAlgebraDiff`: **160 randomized algebra trials** compare all
  four set operations against the compiled Dafny model.
- `verification/gobra/avl_tree/avl_tree.gobra`: **0 errors**. The bounded model
  owns a root and up to two leaf children and proves exact size, cached heights,
  strict order, bounded Insert/DeleteMin, and inorder-preserving rotations on
  shapes whose result stays within the model.
- `verification/phase15_regressions_test.go` passes custom-key Upsert
  replacement, every deletion shape, navigation, closed ranges, aliased algebra,
  and set relations.
- `python3 verification/phase15_mutations.py`: **12/12 one-at-a-time production
  mutants killed** by production tests. Covered rotations, length accounting,
  retracing, successor splicing and parent repair, navigation, union payload
  choice, intersection, and closed ranges.

## Proof scope and correspondence

Dafny verifies arbitrary finite functional AVL values. The separately compiled
Dafny driver is an executable specification, not generated production Go;
seeded differential traces establish behavioral correspondence with the real Go
AVL and TreeSet APIs. Gobra v26.09 does not parse the production generics, so its
non-generic ownership model is bounded to three nodes. Rotations that would
produce depth three carry an explicit precondition excluding that shape.

Caller comparators must implement a strict total order, and algebra operands
must use consistent comparisons. Iterators, clone/equality, JSON,
nil/zero-value behavior, and convenience methods are pinned by production and
Phase 15 regression tests but are not all modeled formally. No runtime or
allocation complexity claim about production Go is proved.

The mutation harness initially matched three union replacement sites; the
replacement was made context-specific and the complete campaign then killed all
12 mutants. No production defect was found.

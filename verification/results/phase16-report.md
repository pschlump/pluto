# Phase 16 — Red-black tree and interval tree

Date: 2026-12-13
Branch: `verify/phase-16-rb-and-interval`

## Scope and gate

Phase 16 covers `rb_tree` (4 production Go files) and `interval_tree` (5).
The proof routes are Dafny 4.11.0 with Z3 4.16.0, Gobra v26.09 with Z3
4.16.0, executable Dafny differential tests, deterministic real-Go
regressions, a mutation campaign, and the complete `make -C verification all`
gate. Production Go is unchanged. The complete gate passed in 1695.84 s real
time, 3863.47 s user time, and 960.80 s system time.

## Measured results

- `verification/dafny/rb_tree.dfy`: **29 verification units, 0 errors** over
  arbitrary finite red-black values. It proves sorted contents, equal black
  height, no red-red edges, root color, pure rotations, standard recolored
  rotation cases, and exact sorted-sequence insertion/deletion.
- `verification/dafny/interval_tree.dfy`: **18 verification units, 0 errors**.
  It proves exact lexicographic map updates, inclusive closed-overlap and
  stabbing semantics, true subtree maxima, and cache-preserving rotations.
- `verification/dafny/phase16_driver.dfy`: **15 verification units, 0 errors**
  and compiles as the executable specification.
- `TestPhase16RBTreeDiff`: **80 seeded trials × 100 operations**, comparing
  complete contents, forward/reverse traversal, extrema, and Search membership.
- `TestPhase16IntervalTreeDiff`: **80 seeded trials × 90 operations**,
  comparing complete forward/reverse contents and exact overlap/stabbing
  results. AnyOverlap is checked for exact existence and returned validity.
- `verification/gobra/rb_tree/rb_tree.gobra` and
  `verification/gobra/interval_tree/interval_tree.gobra`: **0 errors** each.
  They prove bounded ownership, exact size/order, red-black or maxHi cache
  invariants, and both one-child rotation shapes.
- `verification/phase16_regressions_test.go` passes custom-key replacement,
  deletion and parent-successor traces, extrema deletion, inclusive queries,
  augmentation repair, duplicate interval replacement, and inverted-input
  rejection.
- `python3 verification/phase16_mutations.py`: **14/14 one-at-a-time production
  mutants killed**. Two malformed-parent/successor mutants were killed by test
  timeout; the other 12 failed production assertions. Covered rotations,
  parent links, red-black fixups, successor deletion, length accounting,
  maxHi repair, and closed-query pruning.

## Proof scope and correspondence

Dafny verifies arbitrary finite functional red-black and interval values. The
separately compiled driver is an executable specification, not generated
production Go; seeded differential traces establish behavioral correspondence
with the real APIs. The complete unbounded CLRS insertion/deletion fixup
branches are exercised by production invariant tests and these traces. The
formal development proves their underlying red-black and local rotation
invariants, rather than translation validation of every fixup branch.

Gobra v26.09 does not parse the production generics. Its non-generic models
are bounded to a root with up to two leaf children and prove the two one-child
rotation shapes. Caller comparators must implement strict total orders.
Iterators are differentially checked, while JSON, clone/equality,
nil/zero-value behavior, range adapters, and convenience methods are pinned by
Go tests rather than all being modeled formally. No runtime or allocation
complexity claim about production Go is proved. No production defect was found.

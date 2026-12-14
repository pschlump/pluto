# Phase 17 — B-tree and skip list

Date: 2026-12-13
Branch: `verify/phase-17-btree-and-skip-list`

## Scope and gate

Phase 17 covers `b_tree` (4 production Go files) and `skip_list` (7).
The proof routes are Dafny 4.11.0 with Z3 4.16.0, Gobra v26.09 with Z3
4.16.0, executable Dafny differential tests, deterministic real-Go
regressions, a mutation campaign, and the complete `make -C verification all`
gate. Production Go is unchanged.

## Measured results

- `verification/dafny/b_tree.dfy`: **33 verification units, 0 errors** over
  arbitrary finite B-tree values. It proves strict interleaved order, node
  occupancy, uniform leaf depth, split and root-promotion preservation, local
  sibling merge, and exact sorted-sequence insertion/deletion.
- `verification/dafny/skip_list.dfy`: **33 verification units, 0 errors**.
  It proves exact membership, rank/index, neighbors, closed ranges, range/rank
  deletion, and deterministic span-chain arithmetic.
- `verification/dafny/phase17_driver.dfy`: **12 verification units, 0 errors**
  and compiles as the executable specification.
- `TestPhase17BTreeDiff`: **80 seeded trials × 100 operations for every order
  3–8**, comparing complete contents, indexed forward/reverse traversal,
  extrema, and Search membership.
- `TestPhase17SkipListDiff`: **80 seeded trials × 100 operations**, comparing
  full contents, rank/index, Floor/Ceil/Lower/Higher, closed ranges, range
  counts, global range indexes, and range/rank deletion.
- `verification/gobra/b_tree/b_tree.gobra` and
  `verification/gobra/skip_list/skip_list.gobra`: **0 errors** each. B-tree
  proves executable pure sorted-node sequence insertion/removal/split/merge
  definitions; skip list proves bounded linked-chain ownership, exact length,
  positive spans, and a local span-removal update.
- `verification/phase17_regressions_test.go` passes custom-key replacement,
  B-tree order 3–8 bulk deletion traces, extrema deletion, skip-list positional
  navigation, closed forward/reverse ranges, and level/span repair.
- `python3 verification/phase17_mutations.py`: **16/16 one-at-a-time production
  mutants killed**. Covered split median/key/child handling, promotion links,
  length accounting, predecessor deletion, underflow repair, merge separators,
  root shrinking, skip-list insertion and splice spans, closed upper bounds,
  and rank-deletion clamping.
- Complete Phase 0–17 `make -C verification all`: passed in **1646.58 seconds
  real**, 3853.60 seconds user, and 954.26 seconds system.

## Proof scope and correspondence

Dafny verifies arbitrary finite functional B-tree values and sorted skip-list
sequences. The separately compiled driver is an executable specification, not
generated production Go; seeded differential traces establish behavioral
correspondence with the real APIs. Complete pointer-based B-tree rebalancing
and multi-level skip-list insertion/splicing are exercised by production
invariant tests and these traces. The formal development proves unbounded
value invariants and the local split/promotion/merge and span transformations,
rather than translation validation of every production branch.

Gobra v26.09 does not parse the production generics. Its B-tree route models
bounded sorted key sequences and leaves multiset and full tree-shape arguments
to Dafny. Its skip-list route is a bounded single-level ownership proof.
Random tower heights are independent of the proved positional and span
arithmetic. JSON, clone/equality, nil/zero-value behavior, range adapters, and
convenience methods are pinned by Go tests rather than all being modeled
formally. No randomized level-distribution, runtime, or allocation claim about
production Go is proved. No production defect was found.

# Phase 57 verification report

## Scope

B-tree split/join ordering, structural validity, and consuming ownership transitions.

## Dafny

`verification/dafny/b_tree_split_join.dfy` verifies **11 obligations with 0 errors**. The model proves lower-bound split partitions, ordered concatenation and join, split/join round trips, and equal-height tree join inorder/depth/root validity for `maximum >= 1`.

## TLA+

`verification/specs/b_tree_ownership.tla` models four-node split/join ownership conservation and active-tree disjointness. TLC completed with **33 generated states, 33 distinct states, and depth 3**, with no errors. Deadlock checking is disabled because completed transitions are terminal.

## Gobra

`verification/gobra/b_tree_split_join/b_tree_split_join.gobra` verifies with **0 errors**. Pure sequence functions establish ordered split partitions and joins, the split round trip, and consuming split/join postconditions.

## Real Go and mutation evidence

`go test -race -run Phase57 -count=1 .` passes. Tests perform 250 seeded split/join round trips with sizes 0–250, orders 3–12, missing and existing pivots, and descending comparators; they compare ordered contents and structural behavior with independent expectations.

`python3 phase57_mutations.py` kills **14/14** exact one-at-a-time source mutants. Mutations cover pivot transfer, split children, join height/spines, medians, attachment, sizes, input activity, and boundary/alias validation.

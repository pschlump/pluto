# Phase 14 — BST and splay tree

Date: 2026-12-12  
Branch: `verify/phase-14-bst-and-splay`

## Scope and gate

Phase 14 covers `binary_tree` (5 production Go files) and `splay_tree` (4).
The proof route is Gobra v26.09 with Z3 4.16.0, production differential tests,
regressions, and the complete `make -C verification all` gate. Production Go is
unchanged. The final gate exited 0 in **21 min 21 s**.

## Measured results

- `binary_tree.gobra`: **0 errors**. The bounded root/two-leaf model owns all
  nodes and proves strict order, bounded insertion, and exact DeleteMin
  inorder-suffix behavior.
- `splay_tree.gobra`: **0 errors**. The bounded two-node rotation proof owns
  the nodes and proves exact inorder preservation for left and right rotations.
- `TestGobraBinaryTreeDifferential`: 150 traces compare bounded model behavior,
  length, and inorder sequence against production.
- `TestGobraSplayTreeDifferential`: 150 traces compare the complete top-down
  splay algorithm against production after every operation, including full
  shape, root, length, and inorder sequence.
- `verification/phase14_regressions_test.go` passes all deletion child shapes,
  search/splay invariance, extreme deletion, clone/truncate, and zero-value
  boundaries.
- `python3 verification/phase14_mutations.py`: **12/12 one-at-a-time production
  mutants killed** by production or Phase 14 tests.

## Proof scope

Gobra v26.09 does not parse the production generics, so the ownership proofs use
bounded non-generic specializations: a root with two leaf children for BST and a
two-node core rotation for splay. The full top-down splay loop is covered by a
separate exact Go erasure in the differential suite, including full shape; it is
not claimed as a Gobra proof.

All remaining Insert/Delete, iterator, clone/equality, JSON, and nil/zero-value
contracts are covered by production and Phase 14 regression tests. Caller
comparators must implement a strict total order. No average-case, worst-case,
or amortized-complexity claim is proved.

The mutation campaign found several harness-only issues: a behaviorally
equivalent seeded case was replaced with a genuine length mutant, length/node
assertions were strengthened, and the shape reader was corrected to preserve
leading indentation. No production defect was found.

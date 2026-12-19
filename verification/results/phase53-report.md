# Phase 53 — selection, counting sort, and LCS verification

## Scope

- Production packages: `selection`, `counting_sort`, and `lcs_subsequence`.
- Dafny model: `verification/dafny/sequence_algorithms.dfy`.
- Executable/differential driver: `verification/dafny/phase53_driver.dfy` and `verification/dafny/phase53_diff_test.go`.
- Real-Go regressions: `verification/phase53_regression_test.go`.
- Exact-source mutations: `verification/phase53_mutations.py` (9 semantic mutants).
- Route: Dafny deductive proofs, concrete `int` production adapters translated and checked by `go2lean`, and real-Go differential tests. No Gobra route is claimed.

## Verified properties

- `SortedSeq` and `QuickSelect`/`BFPRT`/`Introselect` specify the kth element of the sorted input, preserving the full multiset, including duplicates and reverse-order inputs.
- `StableSort`/`CountingSort` establish key order, equal-key original-serial order, length, and multiset conservation. Prefix/rank behavior and negative keys are also checked against real Go.
- `LCSLength`, `LCSWitness`, and the Hirschberg wrappers establish optimal dynamic-programming length, common-subsequence witnesses, and witness length. `LCSWitnessCorrect` proves both membership and the exact optimum length.
- Dafny verifies 83 obligations in `sequence_algorithms.dfy` and the executable driver separately with pinned Z3.
- Three-way partition refinement establishes the partitioned-order, pivot-membership, and multiset laws used by selection. Median-group/BFPRT and introselect recurrences model their termination progress, and the Hirschberg recurrence bounds auxiliary storage by two rows.
- `verification/go2lean/selection_int`, `counting_sort_int`, and `lcs_subsequence_int` translate concrete production calls and check executable postconditions with `hunt -prove=false`. `SpecSortInt` limits its domain to keys in `[-8,8]`; out-of-range keys are outside that specification. These checks are not completed Lean theorems.

## Differential and mutation checks

- The driver fixes `select 1 1 2`, stable records `(-1,0),(-1,2),(0,3),(2,1)`, and LCS witness `[2,3]`.
- Regression tests run 150 randomized arrays across every rank and all three selection entry points, stable counting output against `sort.SliceStable`, and all 16,129 pairs of binary-mask-derived sequences up to length seven against an independent LCS DP.
- Production mutations cover partition comparison, pivot-element conservation, BFPRT's two-element rank, introselect fallback, counting prefix/stability, LCS diagonal growth, and Hirschberg score/tie selection.
- Final mutation result: 9/9 killed. Two initial pivot-choice mutations survived because any in-range pivot preserves quickselect correctness; they were replaced with semantic faults rather than counted as proof kills.

## Limitations

The selection proof is an order-statistic specification, not a proof of the concrete quickselect/BFPRT/introselect pivot strategies or their asymptotic bounds. The Hirschberg wrapper uses the proved LCS length/witness model; concrete split selection is checked by real-Go differential tests. External comparisons, context cancellation, and I/O are outside this phase.

## Baseline refresh

The cumulative manifest gate initially exposed Phase 8 drift in `b_tree/b_tree.go` and `b_tree/capabilities.go`. The existing Phase 17 Dafny and Gobra proofs were rerun, `go test -race -count=1 ./b_tree` passed, hashes were refreshed, and all 16 Phase 17 production mutants were killed. No split/join property is claimed by this baseline refresh; Phase 57 owns that work.

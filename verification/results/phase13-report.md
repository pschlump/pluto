# Phase 13 — Table and immutable collections

Date: 2026-12-12  
Branch: `verify/phase-13-table-and-immutable`

## Scope and gate

Phase 13 covers `table` with `internal/tableview`, and `immutable` across List,
Set, Map, SortedSet, SortedMap, Multiset, Multimap, BiMap, Table, RangeSet, and
RangeMap. The complete gate is `make -C verification all`. Production Go is
unchanged. The final gate exited 0 in **21 min 23 s**.

## Measured results

- Dafny 4.11.0 / Z3 4.16.0: `table.dfy` 26 conditions, `immutable.dfy` 13, and
  `phase13_driver.dfy` 15; **54 total, 0 errors**.
- Table differential testing passes 210 traces (70 per Hash/Tree/Array variant)
  with cell updates, deletion, transpose, clear, and out-of-universe rejection.
  Immutable differential testing passes 30 List bounds cases and 400 Map/BiMap
  duplicate/lookup cases.
- Gobra v26.09 / Z3 4.16.0: the bounded two-cell table proof and defensive-copy
  List proof both report **0 errors**. Their production differential tests pass.
- `verification/phase13_regressions_test.go` passes live views, transpose and
  freeze isolation, List/Set/SortedSet bounds, Map/SortedMap/BiMap isolation,
  Multiset counts, Multimap shared-group isolation, and RangeSet/RangeMap
  snapshots.
- go2lean v0.1.3 / Lean 4.35.0: **3/3 specs hold**, 9 properties, 0
  counterexamples, 0 out-of-fuel, 0 moot/stuck, all exhausted. Wrapper mutation
  results are 6/12 for Table and 0/2 for the immutable builder.
- `python3 verification/phase13_mutations.py`: **16/16 one-at-a-time production
  mutants killed** by production or Phase 13 tests.

## Proof scope and solver findings

The table Dafny model proves unique sparse coordinates, fixed-universe
membership, presence independent of values, Put/Delete atomicity, transpose, and
clear. Gobra proves ownership and write-through for a bounded two-cell table.

The immutable Dafny model uses value-semantic sequences to prove defensive-copy
and bounds properties for List, Map, and BiMap. Gobra proves List/Slice ownership,
fresh-copy content, exact SubList length, and its element-wise copy loop. All
other families have real-Go backing-store isolation regressions.

go2lean v0.1.3 produced index-out-of-range artefacts for dense/hash-index and
pointer-view wrappers, so those wrappers were removed rather than reported as
clean. The retained TreeTable, List, and builder searches have no counterexamples.
One transpose expectation was initially wrong for diagonal cells and was
corrected in the wrapper and regression. No production defect was found.

Concrete probing/AVL layouts, payload deep immutability, and complexity claims
are outside the models. Caller equality/hash agreements and strict comparator
ordering are assumed.

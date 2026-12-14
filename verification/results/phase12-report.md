# Phase 12 — Multimap

Date: 2026-12-12  
Branch: `verify/phase-12-multimap`

## Scope and gate

Phase 12 covers all five variants in `multimap` (10 production Go files). The
proof gate is `make -C verification all`, including all earlier phases and the
Phase 11 and Phase 12 production mutation checks. Production Go is unchanged.
The final gate exited 0 in **20 min 6 s**.

## Measured results

- Dafny 4.11.0 / Z3 4.16.0: `multimap.dfy` 22 conditions and
  `phase12_driver.dfy` 15, **37 total, 0 errors**.
- Go-vs-Dafny differential testing passes 300 traces (60 per variant, 70
  operations per trace) over List, Set, SortedSet, LinkedList, and LinkedHash.
  Canonical snapshots cover non-empty keys, duplicates, global/per-key order,
  deletion, replacement, and clearing.
- Gobra v26.09 / Z3 4.16.0: the bounded two-association parent/view proof
  reports **0 errors**. Its differential suite passes all five variants and
  exercises direct and view mutations.
- `verification/phase12_regressions_test.go` passes for all variants: live view
  coupling, snapshot isolation, empty-key removal, global order, representative
  replacement, nil boundaries, and Clear.
- go2lean v0.1.3 / Lean 4.35.0: **4/4 specs hold**, 12 properties, 0
  counterexamples, 0 out-of-fuel, 0 moot/stuck. Eight properties are exhausted
  and one is `exhausted_assuming`; wrapper mutations kill 10/11.
- `python3 verification/phase12_mutations.py`: **16/16 one-at-a-time production
  mutants killed** by production or Phase 12 tests.

## Proof scope and solver findings

Dafny models each multimap as an unbounded global association sequence. It
proves per-key uniqueness for set variants, list duplication, stable append
order, deletion, replacement, and failure atomicity when the mathematical
association count exceeds `MaxAssociations`.

Gobra's non-generic proof owns a bounded two-association parent and its live
ValuesView. It proves exact add/remove results and write-through ownership;
Dafny supplies the unbounded model.

Concrete open-addressing and AVL representations are not re-proved in this
phase. Near-overflow concrete rebuilds run in the production package tests.
Representative replacement, nil/zero behavior, and snapshot isolation are
pinned in the regression suite. Caller equality/hash agreements and strict
comparator ordering are assumed; complexity claims are not proved.

An initial go2lean counterexample came from the wrapper's `a-b` comparator,
which overflowed at `MaxInt`. The wrapper comparator was replaced with three-way
comparisons; the final run has no counterexamples. A missing Clear regression
was also added after its seeded mutant survived; the final mutation run kills
all 16 mutants. No production defect was found.

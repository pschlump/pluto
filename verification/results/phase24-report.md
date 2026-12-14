# Phase 24 Verification Report — Cuts, flow, matching, and assignment

Status: complete locally on December 13, 2026. Production source is unchanged.

## Evidence

- `dafny/optimization.dfy`: 28 Dafny-verified units, zero errors. The model proves lower bounds and optimality for exhaustive global cuts, source/sink cuts, matchings, and assignments; min-cut/max-flow equivalence supplies the flow oracle.
- `dafny/phase24_driver.dfy`: verified executable differential oracle.
- `dafny/phase24_diff_test.go`: 200 deterministic random cases per package. Global minimum cuts ignore self-loops and accept the full bipartition; flow is compared with source/sink minimum cut; both matching implementations are compared with exhaustive masks; assignment is compared with all permutations and an exhaustive certificate.
- `phase24_regression_test.go`: real-Go deterministic certificates for cuts, residual flow feasibility and conservation, both matching algorithms and vertex covers, assignment rows and duals, negative/parallel/self-loop inputs, errors, and short-circuit cases.
- Gobra bounded integer models for all four packages verify with zero errors. They cover disconnected/cut bounds, residual conservation, matching validity, and minimum-assignment selection.
- `phase24_mutations.py`: 20/20 one-at-a-time exact-source mutations killed. Two initially equivalent candidates (honoring an already-irrelevant self-loop branch and a uniform free-row offset) were replaced by adjacency subtraction and reversed minimum selection; both replacements were killed.

## Limits

Finite integer arithmetic is the checked model; Go tests cover IEEE floating-point behavior where applicable. Exhaustive optimality is deliberately bounded. General unbounded input-size termination, arbitrary-precision IEEE reasoning, and production-code verification beyond the documented Gobra models are outside this phase.

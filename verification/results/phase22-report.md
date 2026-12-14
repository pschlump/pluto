# Phase 22 report — generic graph storage and adapters

Date: 2026-12-13  
Branch: `verify/phase-22-generic-graph`  
Package: `generic_graph` (one package; Phases 0–22 now cover 77 packages)

## Result

Phase 22 is complete. Production Go source is unchanged. The phase combines an
unbounded Dafny semantic model, an executable differential oracle, deterministic
real-Go regressions, a bounded Gobra ownership model, SHA-256 source pinning, and
a 20-case exact-source mutation campaign.

## Dafny

`verification/dafny/generic_graph.dfy` imports the Phase 21 walk model and proves:

- active string entries have distinct values and stable IDs are not reused;
- endpoint-pair graphs have unique incidence entries;
- unique network edge identities remain recoverable despite inactive incidence;
- capped arena windows at disjoint offsets do not overlap;
- bounded linear lookup agrees with membership;
- nonzero-length cycles justify the `CycleSelfLoops` closure strategy and closure
  reachability is transitive.

The combined graph/generic-graph verification completed with **62 verified units
and 0 errors** using Dafny 4.11.0 and Z3 4.16.0. The executable driver verified
with 0 errors.

`phase22_driver.dfy` and `phase22_diff_test.go` compare production
`Graph.TransitiveClosure` with a separately specified bounded-path/cycle oracle
on 60 deterministic random digraphs (seed 2201, sizes 1–7), for both self-loop
strategies. The differential test passed.

## Real-Go regressions

`verification/phase22_regression_test.go` pins:

- insertion-order iteration, stable IDs, non-reuse, and contiguous temporary dense
  IDs after removal;
- the degree-16/17 index transition, duplicate rejection, edge removal, and stale
  index rebuilding;
- 150-node arena growth, capped copy windows, and snapshot/source independence;
- value storage and recycled slots;
- unique network identities and inactive incidence handling;
- BFS/DFS visitation order, deduplication, and zero-successor early exit;
- transpose, both closure self-loop strategies, directed and undirected Dijkstra
  adapters, and negative/NaN edge rejection.

The tests initially exposed two harness mistakes: dense IDs are assigned over
active nodes rather than stable internal IDs, and exiting after the first BFS
yield invokes no successor callback. The harness was corrected; no production
change was needed.

## Gobra

`verification/gobra/generic_graph/generic_graph.gobra` verifies bounded arena
append/growth ownership, independent returned windows, stable-ID removal,
open-addressed indexed lookup, and a shared undirected value slot. Verification
completed with **0 errors** using Gobra v26.09 and Z3 4.16.0. Append consumes the
old slice permission, so the proof states independence using the returned slices.
Arbitrary-size storage, snapshots, and adapters are covered by real-Go tests.

## Mutation campaign

`verification/phase22_mutations.py` applied 20 one-at-a-time source mutations:
**20/20 killed** by production package tests. Targets include ID reuse, inactive
flags, index probing/rebuilding, duplicate and reverse edges, edge counts, copy
and arena capacities, value slots, network identity, traversal deduplication,
transpose, closure cycles, snapshot aliasing, and directed Dijkstra validation.
A threshold-only mutation was behaviorally equivalent and was replaced by a
stale-index mutation; equivalent mutants are not counted as kills.

## Gate and scope

The manifest pins all nine production source files. `make manifests`,
Phase 22 regressions, Dafny verification, differential tests, and Gobra all pass.
The `all` gate includes `phase22-mutations`. Dafny verifies immutable semantic
snapshots and unbounded path properties; executable comparisons are bounded by
finite graph size. Gobra verifies fixed-size ownership scenarios, not an
arbitrary-size refinement of every generic Go method.

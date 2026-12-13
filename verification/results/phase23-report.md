# Phase 23 — Shortest paths and minimum spanning trees

Status: **Complete** — 2026-12-13

## Scope

Pinned by SHA-256: `dijkstra`, `bellman_ford` (including DAG shortest and longest
paths), `floyd_warshall`, and `mst` (lazy Prim, eager Prim, Kruskal, and Borůvka).
Production source was restored byte-for-byte after every mutation.

## Proof artifacts

- `dafny/weighted_graphs.dfy`: exact-integer edge relaxation, bounded path distances,
  exhaustive connected spanning-tree selection, and minimum-tree optimality lemmas.
  The model verifies 30 units with Dafny 4.11.0 and Z3 4.16.0.
- `dafny/phase23_driver.dfy` and `phase23_diff_test.go`: deterministic C# oracle driver
  and real-Go differential tests.
- `gobra/{dijkstra,bellman_ford,floyd_warshall,mst}/`: bounded executable relaxation,
  endpoint/crossing selection, and weight-accumulation models.
- `phase23_regression_test.go`: path and negative-cycle certificates, NaN/Inf
  rejection, non-reachability, disconnected forests, and independent exhaustive-Go MST checks.

## Evidence

- Differential tests: 45 nonnegative directed Dijkstra and Floyd-Warshall cases;
  45 signed DAG cases for Dijkstra-on-reversed-DAG/Bellman-Ford/Floyd-Warshall;
  45 signed undirected cases comparing all four MST/MSF algorithms with exhaustive trees.
- Regression tests compare additional disconnected minimum spanning forests with an
  exhaustive Go oracle and independently validate every reconstructed path and cycle.
- Gobra: all four package models verify with zero errors.
- Mutation testing: **20/20 killed**. Targets include queue membership, relaxation
  direction, negative-cycle checks, DAG topological order, Floyd-Warshall predecessor
  updates, Prim stale/crossing tests, Kruskal connectivity, and Borůvka cheapest edges.
  Three initial harness issues were corrected: duplicate Dijkstra replacements were
  made unique and the Bellman-Ford cycle-check deletion was checked with an explicit
  negative-cycle assertion. The surviving mutant was then killed; the final targeted
  rerun killed all three.
- Full production `go test ./...` passed during the Phase 23 work; production Go files
  remain unchanged by the verification deliverable.

## Claims and boundaries

The Dafny differential scope uses integer-valued weights, making Go `float64`
comparisons exact for the generated values. Directed shortest-path differential
cases without negative cycles use DAGs; general Bellman-Ford and Floyd-Warshall
negative-cycle behavior is covered by real-Go certificate regressions. Exhaustive
MST and optimization oracles are deliberately bounded to small graphs. No proof is
claimed for arbitrary floating-point rounding, unbounded resource usage, or behavior
outside the documented API preconditions.

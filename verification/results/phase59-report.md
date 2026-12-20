# Phase 59 verification report

## Scope

Optimal binary search trees, minimum-cost polygon triangulation, and exact/heuristic traveling-salesman tours.

## Dafny

`verification/dafny/optimal_search_geometry.dfy` verifies **35 obligations with 0 errors**. Nested dynamic-programming tables establish exact interval costs, lowest-root tie breaking, reconstructed BST shape, polygon triangulation cost/count, exhaustive TSP optimality, and the branch-and-bound pruning condition.

## TLA+

`verification/specs/tsp_search_protocol.tla` models exhaustive three-city candidate examination and incumbent improvement. TLC completed with **90 generated states, 64 distinct states, and depth 7**, with no errors. Complete tours are closed permutations, examined candidates are disjoint from pending candidates, and every incumbent respects the initial bound.

## Gobra

`verification/gobra/optimal_search_geometry/optimal_search_geometry.gobra` verifies with **0 errors**. The direct-source model proves defensive integer-slice copies, in-place segment reversal with unchanged exterior elements, cost/root tie ordering, and branch-bound pruning.

## Real Go and mutation evidence

`go test -race -run Phase59 -count=1 .` passes. Tests check optimal BSTs against independent interval dynamic programming, including traversal shape and access costs; polygon triangulation against an independent DP plus callback/diagonal/incidence checks; and TSP against exhaustive lexicographic tours, nearest-neighbor/2-opt local optimality, validation, and cancellation.

`python3 phase59_mutations.py` kills **13/13** exact one-at-a-time source mutants.

## Scope limits

The formal models use integer costs and bounded recursive definitions. TLC explores three-city tours; real-Go differential tests cover the production generic APIs directly.

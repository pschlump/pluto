# Phase 21 — Basic graphs

Date: 2026-12-13
Branch: `verify/phase-21-basic-graphs`
Packages: `graph`, `digraph`, `symbol_graph`, `internal/testgraphs`
Toolchain: Go 1.27.4, Dafny 4.11.0, Gobra v26.09 (`d2c5af5450540c502855e53f4a5af1ba7630c41f`), Z3 4.16.0.

## Evidence

### Dafny semantic model

`verification/dafny/graph.dfy`: **38 verified units, 0 errors**.

The finite adjacency model defines valid nonempty walks, existential path
reachability, strong connectivity, least walk distance, topological orders, and
proper two-colorings. It proves reachability transitivity and undirected
symmetry, bounded-oracle soundness and completeness, least-distance uniqueness
and optimality, SCC definition equivalence, exclusion of cycles by topological
orders, and exclusion of odd cycles by proper two-colorings.

`verification/dafny/phase21_driver.dfy`: **7 verified units, 0 errors**. The C#
driver emits all-pairs bounded reachability and minimum distances from explicit
adjacency input. `phase21_diff_test.go` compares it with real
`digraph.NewTransitiveClosure` and `NewBFSDirectedPaths` on 80 deterministic
random digraphs (seed 2101, sizes 1–6), including self-loops and parallel edges.

### Real-Go regressions

`verification/phase21_regression_test.go` passes. It checks:

- adjacency/reverse/indegree multiset behavior and DFS/BFS/component agreement;
- shortest-path distances and reconstructed path validity;
- directed/undirected cycle, bipartite-coloring, topological-order, and Eulerian
  walk certificates, including self-loops and parallel edges;
- Kosaraju, Tarjan, and Gabow SCC partition equivalence against mutual closure;
- deterministic `internal/testgraphs` bipartition, SCC-label, DAG, and Eulerian
  oracles;
- frozen symbol-graph first-appearance IDs, name/index bijection, blank lines,
  and directed/undirected edge construction.

### Gobra bounded models

All three models verify with **0 errors**:

- `gobra/graph/graph.gobra`: two-vertex flattened adjacency ownership, valid
  walks, and BFS-style distance;
- `gobra/digraph/digraph.gobra`: two-vertex adjacency/reverse/indegree ownership
  and directed reachability;
- `gobra/symbol_graph/symbol_graph.gobra`: three distinct frozen names and
  bijective name/index lookup with explicit permission ownership.

These are independent bounded models. Their exact limits are recorded in each
manifest; they do not claim whole-program translation validation.

### Mutation campaign

`phase21_mutations.py` injects 16 exact-source, one-at-a-time mutations into a
temporary copy and runs production tests, Phase 21 regressions, and differential
tests as needed. Final result: **16/16 killed**.

The campaign covers both-way adjacency insertion, BFS distance increments,
component IDs, self-loop cycles, tree-edge recoloring, Eulerian length checks,
indegree, reverse construction, closure mark clearing, Kosaraju traversal order,
Tarjan low-link updates, Gabow boundaries, topological cycle rejection, symbol
first-appearance IDs, first-neighbor construction, and strong-generator crossing
edges. One exploratory generator mutation merely reversed DAG crossing edges and
therefore preserved SCC equivalence; it was replaced with unrestricted crossing
edges, which production tests killed.

### Manifests and gates

New SHA-256-pinned manifests: `graph.json`, `digraph.json`, `symbol_graph.json`,
and `internal_testgraphs.json`. `go test ./manifests` passes with zero escape
hatches. Package README verification sections, the verification README,
roadmap, and cumulative Makefile gates are updated.

Production Go source is unchanged; only verification code, package verification
documentation, manifests, and the roadmap changed.

## Reproduction

```sh
cd verification
go test -count=1 ./manifests/
go test -run Phase21 -count=1 . ./dafny/
make dafny
make gobra
make phase21-mutations
cd .. && go test ./...
```

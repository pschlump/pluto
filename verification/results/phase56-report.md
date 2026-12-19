# Phase 56 verification report

## Scope

Biconnectivity and graph coloring in `graph`, immutable concurrent snapshots in `graph_ts`, and defensive result ownership.

## Dafny

`verification/dafny/graph_relations.dfy` verifies **25 obligations with 0 errors**. The model defines edge-indexed walks with a skipped vertex or edge and proves reflexivity, one-step reachability, transitivity, and symmetry. Component roots and counts support exact naive articulation-point and bridge predicates; removal monotonicity lemmas connect restricted and unrestricted reachability. Cycle classes and cycle-closed components model biconnected edge classes.

The coloring model proves that the bounded least-available search returns the first unused color, that greedy construction preserves partial properness, and that colors are nonnegative and bounded by the number of colored vertices. These are sequence/set models of the algorithms, not a direct proof of the Go implementation. The common-simple-cycle relation does not by itself model the two-vertex cycle formed by parallel edges; the real-Go multigraph oracle covers that case.

## TLA+

`verification/specs/graph_snapshot_protocol.tla` models two readers, a writer, lock-held snapshots, publication, and detached query results with at most three writes. TLC completed with **5,308 generated states, 1,415 distinct states, and depth 26**, with no errors. Checked invariants cover reader counts, mode consistency, writer exclusion, snapshot versions, published-result bounds, and the write bound. Write actions leave snapshots and results unchanged. This is a finite protocol model.

## Gobra

`verification/gobra/graph_snapshot/graph_snapshot.gobra` verifies with **0 errors**. Concrete integer models prove deep-copy ownership for two adjacency rows and for articulation, bridge, and flattened component result slices. Snapshot and publication return ownership of both inputs and distinct outputs; pure lemmas state snapshot ordering and writer exclusion. This bounded model does not verify the generic graph implementation or the biconnectivity traversal.

## Real Go and mutation evidence

`go test -race -run Phase56 -count=1 .` passes. Tests compare production results with independent naive removal/reachability oracles on every simple graph through five vertices and 250 seeded multigraphs, check all three coloring strategies against independent references on 300 seeded graphs, exercise invalid colorings and defensive copies, and run concurrent `graph_ts` snapshot readers with a writer.

`python3 phase56_mutations.py` kills **16/16** exact one-at-a-time source mutants. Mutations cover parent-arc identity, low-link updates, articulation and bridge boundaries, component splitting/popping, disconnected roots, defensive copies, snapshot locking, greedy timestamps, degree order, DSATUR ties, and color validation.

# Aho, Hopcroft, and Ullman: missing algorithms and data structures

Date: 2026-12-18  
Source: `note/Data-Structures-and-Algorithms-Book-By-Alfred-Aho.pdf`  
Book: Alfred V. Aho, John E. Hopcroft, and Jeffrey D. Ullman, *Data Structures and Algorithms*

## Goal and method

Identify useful public capabilities described by the book that Pluto does not currently provide, then schedule them by practical value rather than by chapter order.

The audit compared the book's contents with the repository's package directories and public APIs. Related code counted as coverage when it exposed the same capability; a different algorithm with a similar name did not. For example, `suffix_array.LCS` finds a longest common **substring**, while the book's longest common **subsequence** remains a gap.

Priority considers breadth of use, how much new capability the item adds, fit with a generic zero-dependency Go library, implementation and verification cost, and reuse by other packages. The order within each tier is the recommended implementation order. Effort estimates are S = 1–3 days, M = 4–8 days, L = 2–4 weeks.

## Recommended order

| #  | Capability                                     | Book section | Tier | Effort | Main practical use                               |
|---:|------------------------------------------------|--------------|------|--------|--------------------------------------------------|
| 1  | Articulation points and biconnected components | 7.4          | P0   | M      | Connectivity and single-point-failure analysis   |
| 2  | Quickselect and worst-case-linear selection    | 8.7          | P0   | M      | Medians, percentiles, top-k partitioning         |
| 3  | Longest common subsequence                     | 5.6, 10.2    | P0   | M      | Diff tools and sequence comparison               |
| 4  | Bounded-memory external merge sort             | 11.2         | P0   | L      | Sorting data larger than RAM                     |
| 5  | Stable bin/counting sort                       | 8.5          | P1   | S      | Fast sorting of bounded integer keys             |
| 6  | General ordered trees                          | 3.1–3.3      | P1   | M      | ASTs, document trees, hierarchies                |
| 7  | Greedy graph coloring                          | 1.1, 10.5    | P1   | M      | Scheduling and resource allocation               |
| 8  | Ordered-set split and join                     | 5.6          | P1   | L      | Range partitioning and persistent data pipelines |
| 9  | Minimax with alpha-beta pruning                | 10.5         | P2   | M      | Two-player game search                           |
| 10 | TSP construction and local search              | 10.4–10.6    | P2   | L      | Routing and tour optimization                    |
| 11 | Optimal static binary search trees             | 10.2         | P2   | M      | Skewed, known-frequency lookup workloads         |
| 12 | Minimum-cost convex-polygon triangulation      | 10.2         | P2   | M      | Geometry and mesh preprocessing                  |
| 13 | Round-robin tournament schedules               | 10.1         | P3   | S      | Sports and fixture scheduling                    |
| 14 | Explicit buddy/free-list allocation            | 12.2         | P3   | M      | Arenas, binary stores, predictable buffer pools  |

P0 fills broadly useful gaps in existing families. P1 adds useful new abstractions or operations. P2 is valuable but more domain-specific. P3 contains small educational or specialized systems items.

## Delivery model

Implement the 14 items sequentially, one phase at a time. A phase includes the public API, implementation, package documentation, examples, focused tests, and regression verification. Do not start the next phase until the current phase's exit gate passes and any design decisions discovered during implementation are recorded here.

| Phase | Deliverable | Primary package(s) | Exit gate |
|---:|---|---|---|
| 1 | Articulation points, bridges, and biconnected components | `graph`, `graph_ts` | Deterministic multigraph results, naive-oracle tests, concurrent snapshot test, and race-enabled package tests pass |
| 2 | Quickselect, BFPRT, and introselect | `selection` | Every-k and adversarial tests pass; selection benchmarks are recorded |
| 3 | Generic LCS length and linear-space reconstruction | `sequence` or `lcs_subsequence` | DP oracle tests pass; sparse Hunt–Szymanski integration is either complete or explicitly deferred |
| 4 | Bounded-memory external merge sort | `external_sort` | Multi-level merges, failure cleanup, stability, and measured bounded-memory tests pass |
| 5 | Stable bounded-key counting sort | `bin_sort` or `counting_sort` | Stability, invalid-range, and randomized oracle tests pass |
| 6 | General ordered trees and traversals | `ordered_tree` | Navigation/mutation invariants and traversal-order tests pass |
| 7 | Greedy largest-first and DSATUR coloring | `graph_coloring` | Result validation and small-graph reference tests pass |
| 8 | Logarithmic ordered-set split and join | `b_tree` | Boundary cases and randomized full-invariant tests pass |
| 9 | Minimax/negamax with alpha-beta pruning | `game_search` | Pruning equivalence and complete small-game tests pass |
| 10 | TSP construction, 2-opt, and small exact search | `tsp` | Tour validity, monotonic improvement, and exact small-instance tests pass |
| 11 | Optimal static binary search trees | `optimal_bst` | Expected-cost and exhaustive-reconstruction tests pass |
| 12 | Minimum-cost convex-polygon triangulation | `geometry` | Non-crossing reconstruction and exhaustive small-polygon tests pass |
| 13 | Round-robin schedules with byes | `round_robin` | Pair-count and one-match-per-round invariant tests pass |
| 14 | Offset-based buddy allocator | `arena` or `buddy_allocator` | Fragmentation, invalid-free, and randomized model tests pass |

Each phase starts with focused package tests and finishes with `git diff --check`, `make build test vet`, and relevant benchmarks. Phases touching thread-safe packages also run `make race`. A later optimization listed inside a phase may be deferred only when the baseline capability is useful on its own, the deferral is documented, and the public API will not need a breaking change.

## Continuation checkpoint — 2026-12-18

All 14 phases are complete. Phase 1 added biconnectivity to `graph` and `graph_ts` (commit `12b919f`); Phase 2 added quickselect, BFPRT, and introselect in `selection` (commit `6e5f80f`); Phase 3 added generic LCS length and Hirschberg reconstruction in `lcs_subsequence`; Phase 4 added stable bounded-memory external merge sort in `external_sort`; Phase 5 added stable counting sort in `counting_sort`; Phase 6 added general ordered trees in `ordered_tree`; Phase 7 added deterministic coloring heuristics in `graph_coloring` (commit `e2c1963`); Phase 8 added structural split/join to `b_tree`; Phase 9 added depth-limited negamax and alpha-beta pruning in `game_search`; Phase 10 added heuristic and exact symmetric TSP tours in `tsp`; Phase 11 added optimal static search trees in `optimal_bst`; Phase 12 added generic minimum-cost convex-polygon triangulation in `polygon_triangulation`; Phase 13 added deterministic circle-method scheduling in `round_robin`; Phase 14 added offset-based buddy allocation in `buddy_allocator`. Hunt–Szymanski remains an optional sparse-LCS optimization; replacement selection and polyphase merging remain deferred optional external-sort optimizations.

The roadmap implementation is complete. Revalidate all delivered packages and the repository with:

```sh
go test -race ./graph ./graph_ts ./selection ./lcs_subsequence ./external_sort ./counting_sort ./ordered_tree ./graph_coloring ./b_tree ./game_search ./tsp ./optimal_bst ./polygon_triangulation ./round_robin ./buddy_allocator
make build test vet
```

## P0: broadly useful missing capabilities

### 1. Articulation points and biconnected components

**Target:** `graph/graph.go`, then the corresponding `graph_ts` API.

**Why first:** These complete a basic graph-analysis operation alongside the existing connected components, cycle detection, topological sort, and strongly connected components. Articulation points identify vertices whose removal disconnects part of an undirected graph; biconnected components identify the maximal subgraphs without such a cut vertex. They apply to networks, dependency graphs, and single-point-failure analysis. [NetworkX exposes both operations](https://networkx.org/documentation/stable/reference/algorithms/generated/networkx.algorithms.components.articulation_points.html), and the underlying linear-time approach is the Hopcroft–Tarjan DFS method described by the book ([paper](https://doi.org/10.1145/362248.362272)).

**Status:** complete (2026-12-18).

**Public design:**

```go
type Edge struct {
    V, W int // canonical undirected endpoints: V <= W
}

type Biconnected struct { /* immutable snapshot results */ }

func NewBiconnected(g *Graph) *Biconnected
func (b *Biconnected) ArticulationPoints() []int
func (b *Biconnected) Bridges() []Edge
func (b *Biconnected) BiconnectedComponents() [][]Edge
```

The `graph_ts` package exposes the identical API. Constructors accept nil and zero-value graphs as empty graphs. Nil result receivers return nil slices. Accessors return fresh slices, including a deep copy of the component slices, so result objects remain immutable.

**Result semantics:**

- An articulation point is a vertex whose removal increases the number of connected components. DFS roots use the child-count rule; non-roots use the low-link rule.
- A bridge is a non-loop edge whose removal increases the number of connected components. Parallel edges are distinct: neither edge in a parallel pair is a bridge.
- Biconnected components are edge sets. Every edge between two distinct vertices occurs in exactly one component, and every bridge forms a one-edge component. Self-loops are excluded because they cannot affect vertex connectivity; isolated vertices have no edge-set representation.
- Articulation points are sorted by vertex. Edges are canonicalized as `V <= W` and sorted lexicographically. Components are sorted by their edge lists, making results independent of insertion and DFS adjacency order.

**Implementation design:**

- Add `graph/biconnected.go` and `graph_ts/biconnected.go`; existing verified graph sources remain untouched.
- Assign each physical edge an identity while converting adjacency entries to `(neighbor, edgeID)` arcs. Skip only the actual parent edge during DFS, not every edge leading to the parent, so parallel edges are handled correctly.
- Run one iterative DFS with discovery numbers, low links, parent edge IDs, and an edge stack. On completion of tree edge `p-v`, pop a component when `low[v] >= disc[p]`, report a bridge when `low[v] > disc[p]`, and apply the appropriate root/non-root articulation rule.
- The `graph_ts` constructor calls `snapshotAdj()` while holding the read lock, releases the lock, and runs the same lock-free traversal on the snapshot.
- Traversal uses O(V+E) auxiliary space and expected O(V+E) time for edge-identity construction and DFS. Canonical result sorting adds O(R log R), where R is the returned result size.

**Files and documentation:** Add focused `biconnected_test.go` files and executable examples; update both graph READMEs, the thread-safe snapshot/concurrency lists, and the thread-safe concurrent-reader regression.

**Verification and exit gate:**

1. Test known trees, cycles, complete graphs, disconnected graphs, DFS roots, isolated vertices, self-loops, and parallel edges.
2. Compare small deterministic pseudo-random multigraphs with a naive vertex/edge-removal oracle for articulation points and bridges; validate that components partition all non-loop edges and have the expected vertex-connectivity properties.
3. Test deep chains to exercise the iterative traversal, accessor copy isolation, nil behavior, deterministic ordering, and insertion-order independence.
4. Exercise `NewBiconnected` concurrently with `graph_ts.AddEdge` writers under the race detector.
5. Pass `go test -race ./graph ./graph_ts`, executable examples, `git diff --check`, and the repository-wide `make build test vet` gate.

**Completion record:** The API and semantics above are implemented in both graph packages. Hand-computed, randomized-oracle, insertion-order, deep-chain, nil, copy-isolation, and concurrent snapshot tests pass. `go test -race ./graph ./graph_ts`, `make build test vet`, and the full `make race` suite all passed on 2026-12-18.

### 2. Quickselect and worst-case-linear selection

**Target:** a new `selection` package; optionally reuse it later inside `stats` without changing the existing Type 7 quantile semantics.

**Status:** complete (2026-12-18).

**Implementation decisions:** Ordered and comparator-based APIs are `Select`/`SelectFunc`, `SelectBFPRT`/`SelectBFPRTFunc`, and `SelectIntro`/`SelectIntroFunc`. All use zero-based k, mutate in place, and return `ErrIndex` without mutation for invalid k. Introselect uses eight cheap-pivot partitions before BFPRT; a logarithmic partition budget could already perform O(n log n) work before fallback, so the constant budget is necessary for the advertised worst-case O(n) bound. Benchmarks are in `selection/bench_test.go` and recorded in `selection/README.adoc`.

**Why early:** Selecting the kth value without fully sorting is a standard building block for medians, percentiles, and partition-based analysis. C++ exposes this operation as [`std::nth_element`](https://en.cppreference.com/w/cpp/algorithm/nth_element.html), typically using introselect with average O(n) behavior. The book also gives the median-of-medians algorithm, which supplies worst-case O(n) selection ([Blum et al.](https://doi.org/10.1145/321850.321861)).

**Work:**

- Provide generic `Select` and `SelectFunc` operations with documented zero-based k, mutation, ordering, and invalid-k behavior.
- Implement quickselect first, reusing the partitioning conventions already established in `quick_sort`.
- Add median-of-medians/BFPRT as the guaranteed O(n) option, with small-array insertion-sort cutoffs.
- Consider an introselect entry point that begins with quickselect and switches strategy after a recursion/partition budget.
- Benchmark selection against full sorting for small, large, duplicate-heavy, sorted, reverse-sorted, and adversarial inputs.

**Verification:** Every k on small arrays, duplicates, all-equal inputs, invalid indices, comparator variants, and randomized comparison with a sorted oracle. Include BFPRT cases designed to defeat naive pivots.

**Completion record:** All three strategies, examples, package documentation, exhaustive and randomized tests, adversarial tests, and comparison benchmarks are implemented. `go test -race ./selection`, the selection benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. The existing `stats` quantile implementation remains independent, preserving its tested Type 7 behavior.

### 3. Longest common subsequence

**Target:** a new `sequence` or `lcs_subsequence` package. Keep the contiguous `suffix_array.LCS` API separate.

**Status:** complete (2026-12-18).

**Implementation decisions:** The `lcs_subsequence` package exposes `Length`/`LengthFunc` and `Subsequence`/`SubsequenceFunc`. Length uses two rows and O(min(m,n)) memory. Reconstruction uses Hirschberg's algorithm with three reusable row buffers, O(len(b)) working space, deterministic smallest-split/earliest-match ties, and result values drawn from the first input. Hunt-Szymanski is explicitly deferred until the ordered-set work in item 8; the generic O(mn) implementation handles dense inputs and arbitrary symmetric equality callbacks without requiring ordered keys.

**Why early:** LCS supports diff-like comparisons, sequence alignment, and reconciliation of ordered data. The book presents both dynamic programming and a sparse, set-based formulation. Modern implementations commonly pair the O(mn) DP with Hirschberg's linear-space reconstruction or use Hunt–Szymanski when matching positions are sparse ([Hunt–Szymanski](https://doi.org/10.1145/359581.359603); [Hirschberg](https://doi.org/10.1145/360796.360861)).

**Work:**

- Expose generic length-only and reconstructing operations for `[]T`, with equality callbacks where `comparable` is insufficient.
- Implement the O(mn)-time dynamic program, with O(min(m,n)) space for length-only queries.
- Add linear-space reconstruction using Hirschberg's divide-and-conquer method; define which valid LCS is returned when ties exist.
- Defer Hunt–Szymanski as a second-stage optimization for sparse match sets. Its ordered-set operations can reuse item 8 when available.
- Document the distinction between subsequences and contiguous substrings prominently.

**Verification:** Empty and disjoint inputs, repeated symbols, ties, Unicode strings converted to runes, generic non-string values, and randomized length/reconstruction checks against a full DP table.

**Completion record:** Both APIs, examples, package documentation, benchmarks, exhaustive binary-sequence checks through length five, 600 randomized cases, and concurrent independent-call tests are implemented. `go test -race ./lcs_subsequence`, `go vet ./lcs_subsequence`, `git diff --check`, the package benchmark matrix, and `make build test vet` passed on 2026-12-18. Benchmarks are recorded in `lcs_subsequence/README.adoc`.

### 4. Bounded-memory external merge sort

**Target:** a new `external_sort` package built on `os`, `bufio`, temporary files, and the existing `multiway_merge` concept.

**Status:** complete (2026-12-18).

**Implementation decisions:** `Sort` and `SortFunc` stream from a generic `Iterator` to an error-returning output callback. `Config` supplies a generic `Codec`, private-workspace parent, records-per-run limit, merge fan-in, and per-file buffer size; defaults are 65,536 records, fan-in 64, and 256 KiB. `SortFunc` uses an error-returning comparator. Initial runs use stable sorting, and heap ties use input-run order, preserving global input stability through every merge level. Iterative k-way passes bound open files; the last pass streams directly to the caller. A unique private temporary workspace is removed on success, error, and cancellation, and cleanup failures are joined with earlier errors. Record retention is O(run records + fan-in), with O(runs) path/count metadata. Replacement selection and polyphase merging remain deferred without affecting the public API.

**Why early:** This is the major missing storage algorithm in the book. It remains production infrastructure: SQLite's sorter explicitly performs an external merge sort when records exceed a memory threshold ([`vdbesort.c`](https://www.sqlite.org/src/doc/tip/src/vdbesort.c)).

**Work:**

- Define a record iterator plus encoder/decoder interface so callers control on-disk representation. Include temporary-directory, memory/record limit, merge fan-in, and cleanup options.
- Read bounded chunks, sort each run in memory, write runs to temporary files, then merge them with a min-heap while bounding open-file count and memory.
- Preserve stability with a run-sequence tiebreaker and propagate read, write, comparator, and cleanup errors.
- Ensure bounded memory for arbitrary input sizes and cleanup on success, error, and cancellation.
- Start with ordinary k-way file merging. Add replacement selection and historical polyphase merging only after benchmarks justify them; PostgreSQL's discussion notes that cheap temporary files make polyphase tape-oriented optimization much less attractive ([discussion](https://www.postgresql.org/message-id/420a0ec7-602c-d406-1e75-1ef7ddc58d83%40iki.fi)).

**Verification:** Inputs below and far above the run limit, multiple merge levels, low fan-in, duplicate stability, malformed records, injected I/O failures, temp-file cleanup, and tests large enough to demonstrate that peak memory does not grow with total input size.

**Completion record:** Generic streaming APIs, caller-controlled codecs, error-returning comparators, stable initial runs and multi-level heap merges, examples, package documentation, and benchmarks are implemented. Focused tests cover empty/single-run inputs, multi-level and minimum-fan-in merges, global duplicate stability, malformed records, injected input/encode/decode/compare/output failures, cancellation, cleanup failure joining, invalid configuration, and temporary-workspace removal. A sampled-heap test compares 2,048 and 32,768 generated records with fixed resource limits. `go test -race ./external_sort`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Benchmarks are recorded in `external_sort/README.adoc`.

## P1: useful structures and extensions

### 5. Stable bin/counting sort

**Status:** Complete (2026-12-18).

**Target:** the new `counting_sort` package.

**Why now:** Bounded integer keys permit O(n+k) sorting, where k is the key-range size. This is broadly useful for buckets, small integer codes, ages, bytes, and preprocessing for other algorithms. `string_sort` already implements byte-radix counting internally for strings, but Pluto has no generic stable key/value bin sort.

**Work:**

- Provide generic stable sorting with a caller-supplied integer key function and explicit key range.
- Offer either an allocating result or a clearly documented scratch-buffer API; stability requires preserving original order within each key.
- Return an error for invalid ranges and guard against an impractically large k rather than silently exhausting memory.
- Reuse the implementation for byte, rune, enumeration, and bounded integer examples.

**Completion record:** `Sort[T any](data []T, minKey, maxKey int, keyFn func(T) int) ([]T, error)` returns a new slice, leaves input unchanged, preserves equal-key order, and calls the key function exactly once per record. The inclusive range supports negative keys; `MaxKeyRange` rejects ranges above 4,194,304 keys before allocation. Tests cover empty and singleton inputs, all-equal keys, unstable-input traps, byte/rune/enumeration keys, out-of-range keys, invalid and extreme ranges, one key call per record, randomized stable comparison, concurrent independent use, and input preservation. `go test -race -count=1 ./counting_sort`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Measured benchmarks are in `counting_sort/README.adoc`.

**Next checkpoint:** Begin Phase 6, a general ordered tree with stable node handles, child navigation and mutation, explicit detachment semantics, and preorder, postorder, and level-order iterators.

**Verification:** Negative keys, empty ranges, all keys equal, unstable-input traps, invalid or huge ranges, and randomized comparison with `sort.SliceStable`.

### 6. General ordered trees

**Status:** Complete (2026-12-18).

**Target:** the new `ordered_tree` package, separate from the search-oriented `binary_tree`.

**Why now:** The book's tree ADT supports arbitrary ordered children and operations such as parent, leftmost child, and right sibling. Pluto's `binary_tree` is specifically a binary search tree. A general ordered tree is the natural representation for ASTs, file/document hierarchies, organization charts, and UI trees; the [DOM node model](https://dom.spec.whatwg.org/#interface-node) is a prominent example.

**Work:**

- Use a generic value type and stable node handles or a carefully documented node-pointer API.
- Support root/parent/label queries, leftmost-child and right-sibling navigation, child insertion/removal, and explicit empty-tree semantics.
- Add preorder, postorder, and level-order iterators. Go 1.23+ iterator conventions fit the module's existing `iter.Seq` usage.
- Define whether detaching a node detaches its whole subtree, and prevent cycles or multiple parents.
- Keep search-tree ordering and balancing out of this abstraction.

**Completion record:** Generic `Tree` and stable `Node` pointers provide labels, parent/child/sibling navigation, indexed child insertion, whole-subtree detachment, indexed attachment, root operations, and cross-tree moves. Ownership checks reject detached or foreign parents, multiple parents, and cycles. Preorder, postorder, and level-order `iter.Seq[T]` traversals use explicit stacks or queues. Tests verify navigation and links after mutation, empty/root/leaf behavior, deep and wide trees, subtree preservation and cross-tree ownership, invalid operations, randomized leaf moves against a slice model, concurrent independent trees, and traversal order against a reference representation. `go test -race -count=1 ./ordered_tree`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Benchmarks and API semantics are recorded in `ordered_tree/README.adoc`.

**Next checkpoint:** Begin Phase 7, deterministic greedy graph coloring on `graph.Graph`, followed by largest-degree-first and DSATUR heuristics with explicit assignment validation.

**Verification:** Navigation invariants, root and leaf edge cases, deep and wide trees, subtree moves, invalid parent operations, and traversal order against a simple reference representation.

### 7. Greedy graph coloring

**Status:** Complete (2026-12-18).

**Target:** a `graph_coloring` package operating on `graph.Graph`, with a thread-safe counterpart only after the base API is proven.

**Why now:** Coloring models scheduling, timetabling, frequency assignment, and register allocation. The book's introductory traffic-conflict example is a direct use case. Surveys document these application areas ([survey](https://arxiv.org/html/1903.07056v1)), and Chaitin's work established coloring as a register-allocation technique ([paper](https://doi.org/10.1016/0096-0551(81)90048-5)).

**Work:**

- Return a color per vertex, the number of colors, and an operation to validate an assignment.
- Implement deterministic greedy coloring with largest-degree-first ordering and the book's simple greedy strategy.
- Add DSATUR as a stronger heuristic after the basic API; it chooses the uncolored vertex adjacent to the most distinct colors.
- Make heuristic versus exact results explicit. Existing bipartite `TwoColor` already handles exact two-colorability.
- Consider exact backtracking only for small graphs and as a separate operation with strict input expectations.

**Verification:** Empty graphs, isolated vertices, paths, cycles, cliques, bipartite graphs, disconnected inputs, self-loop policy, and a validity check on every result. Compare small exact cases with brute force if exact coloring is added.

**Completion record:** `Greedy`, `LargestDegreeFirst`, and `DSATUR` return immutable assignment snapshots with defensive color-slice copies and per-vertex queries. Self-loops return `ErrSelfLoop`; parallel edges are supported. `Validate` checks assignment length, nonnegative labels, self-loops, and edge conflicts. Tests cover empty and isolated graphs, paths, even and odd cycles, cliques, complete bipartite and disconnected graphs, deterministic output, defensive copies, invalid assignments, and 250 randomized graphs across all three algorithms. `go test -race -count=1 ./graph_coloring`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. API semantics, complexity, heuristic limitations, and benchmarks are recorded in `graph_coloring/README.adoc`.

**Next checkpoint:** Begin Phase 8, ordered-set split and join for `b_tree`, with explicit pivot and ordering preconditions and structural rebalancing.

### 8. Ordered-set split and join

**Status:** Complete (2026-12-18).

**Target:** extend `b_tree`, whose order-3 form already supplies the book's 2–3-tree behavior; consider `avl_tree` afterward.

**Implementation decisions:** Consuming `(*BTree[T]).Split(pivot)` returns elements `< pivot` on the left and `>= pivot` on the right, retaining an equal pivot in the right result. `Join(left, right)` accepts empty operands and otherwise requires `left.Max < right.Min`, distinct initialized trees, equal orders, and consistent caller comparators. Success empties all consumed inputs; validation errors leave them unchanged. Recursive search-spine partitioning and height-aware three-way concatenation reuse untouched subtrees and split overflowing seam nodes. Private cached subtree sizes are maintained by insertion, deletion, cloning, split, and join so result lengths remain O(1). The public errors are `ErrUninitialized`, `ErrSameTree`, `ErrOrderMismatch`, and `ErrOverlappingKeys`.

**Why now:** Split and join enable efficient range partitioning and recombination without rebuilding a set. They also supply the ordered-set operations used by the book's sparse LCS formulation. This is a new operation, whereas a literal standalone 2–3 tree would duplicate existing B-tree functionality.

**Work:**

- Define exact boundary semantics for split, including whether the pivot is retained, returned separately, or discarded.
- Define join preconditions: disjoint ordered key ranges, compatible comparator, and any median/pivot requirement.
- Rebalance using node height and occupancy invariants, targeting O(log n) structural work rather than remove/reinsert loops.
- Preserve all existing search, range, and JSON behavior after each operation.
- Expose a concatenating join for ordered sets and a separate three-way split if that simplifies LCS and range workloads.

**Verification:** Empty and singleton trees, every possible split key, joins at unequal heights, duplicate and missing pivots, randomized model-based sequences, and full B-tree invariant checks after every mutation.

**Completion record:** Split/join APIs, examples, documentation, structural rebalancing, and cached subtree-size maintenance are implemented. Tests exhaust orders 3–7 with 0–31 ordered elements at every pivot from before the minimum through after the maximum, run 400 randomized split/join round trips, cover deep unequal-height joins, empty operands, validation and input preservation, reverse comparators, structural node reuse, search/JSON behavior, and concurrent independent trees. Full invariant checks include node occupancy, key ordering, child counts, leaf depth, cached sizes, lengths, and in-order values. `go test -race -count=1 ./b_tree`, the split/join benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18.

**Next checkpoint:** Begin Phase 9, minimax/negamax with alpha-beta pruning in `game_search`, including move ordering, depth limits, cancellation, and pruning-equivalence tests.

## P2: valuable domain-specific algorithms

### 9. Minimax with alpha-beta pruning

**Status:** Complete (2026-12-18).

**Target:** a new `game_search` package.

**Implementation decisions:** A generic `Game[M]` interface supplies legal moves, apply/undo, terminal detection, and current-player evaluation. `Minimax` and `AlphaBeta` return score, selected root move, and visited-node count. Depth zero evaluates without requesting moves; nonterminal positions without moves return `ErrNoMoves`. Alpha-beta stably orders descending caller priorities and checks cancellation at every position. Successful applies are always undone, including error paths. Transposition tables and iterative deepening remain deferred.

**Usefulness:** This is the standard decision procedure for deterministic two-player zero-sum games and a useful example of adversarial backtracking. Alpha-beta pruning preserves the minimax result while avoiding branches that cannot affect the decision ([Knuth–Moore analysis](https://doi.org/10.1016/0004-3702(75)90003-3); [historical survey](https://arxiv.org/html/1902.04522v5)).

**Work:** Define a small game-state interface for legal moves, applying/undoing moves, terminal tests, and evaluation. Add negamax-style minimax, alpha-beta, depth limits, move-ordering hooks, and cancellation. Leave transposition tables and iterative deepening for a second stage.

**Verification:** Small hand-computed game trees, pruning-equivalence tests against plain minimax, move-ordering invariance, depth cutoffs, and complete games such as tic-tac-toe.

**Completion record:** Added the public game API, examples, documentation, Makefile, cancellation/error tests, 300 randomized full-depth equivalence cases, every depth cutoff through five plies, and complete empty-board tic-tac-toe searches with both algorithms. `go test -race -count=1 ./game_search`, `go vet ./game_search`, the minimax/alpha-beta benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. On Apple M4 Max, the six-ply benchmark median was 692.258 µs for minimax and 9.911 µs for alpha-beta with favorable natural ordering.

**Next checkpoint:** Begin Phase 10 in `tsp`, including nearest-neighbor construction, repeatable deterministic 2-opt, and exact branch-and-bound for small symmetric instances.

### 10. TSP construction and local search

**Status:** Complete (2026-12-18).

**Target:** a new `tsp` package, with adapters for the repository's `g_lib.Point2D` geometry type.

**Implementation decisions:** `NewMatrix` validates and copies finite, nonnegative, exactly symmetric matrices. `NearestNeighbor` uses lowest-index ties; `TwoOpt` repeats deterministic best-improvement exchanges and ignores equal-cost moves; `Improve` composes them. `Exact` fixes vertex zero, seeds branch-and-bound with the heuristic incumbent, uses an admissible outgoing-edge lower bound, and returns the lexicographically smallest equal-cost optimum. Tours expose defensive route copies and closed-tour costs. Full Lin–Kernighan remains deferred.

**Usefulness:** The traveling salesman problem is a canonical routing model. The book covers construction, local improvement, and branch-and-bound. In practice, tour improvement is especially useful: 2-opt removes crossings and shortens tours, while Lin–Kernighan generalizes the exchange idea ([Lin–Kernighan](https://doi.org/10.1287/opre.21.2.498); [LKH implementation research](https://doi.org/10.1016/S0377-2217(99)00284-2)).

**Work:** Start with symmetric distances, nearest-neighbor insertion, repeatable 2-opt, and a best-tour result. Add don't-look bits or neighbor lists only after profiling. Add branch-and-bound for small exact instances as a separate operation; treat full Lin–Kernighan as a later project.

**Verification:** Empty/single/two-node inputs, known square and line tours, symmetric-distance validation, monotonic improvement, deterministic tie handling, and exact small-instance comparison for branch-and-bound. Heuristic tests must check validity and improvement, not an unsupported optimum guarantee.

**Completion record:** Added matrix and point adapters, nearest-neighbor construction, deterministic 2-opt, exact branch-and-bound, examples, documentation, Makefile, and benchmarks. Tests include 330 randomized 2-opt cases with exhaustive local-optimality checks and 280 exact-versus-brute-force cases through eight vertices, plus cancellation and concurrent independent searches. `go test -race -count=1 ./tsp`, `go vet ./tsp`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Apple M4 Max medians were 5.597 µs for n=32 improvement, 248.379 µs for n=128 improvement, and 53.411 µs for exact n=9 Euclidean search.

**Next checkpoint:** Begin Phase 11 in `optimal_bst`, including successful/unsuccessful weights, expected-cost dynamic programming, root choices, reconstruction, and exhaustive small-tree comparison.

### 11. Optimal static binary search trees

**Status:** Complete (2026-12-18).

**Target:** a new `optimal_bst` package with an adapter that can materialize a `binary_tree` shape.

**Implementation decisions:** `Build` and `BuildOrdered` use interval dynamic programming with successful and unsuccessful weights. Equal-cost roots choose the lowest key index. Results expose the minimum cost, reconstructed immutable nodes, and root choices for half-open key intervals. `BinaryTree` materializes the exact shape through preorder insertion. Knuth's optimization remains deferred.

**Usefulness:** When keys and access frequencies are known and the tree is static, dynamic programming minimizes expected search cost. It is useful for immutable dictionaries, compressed representations, and teaching optimal substructure, but less general than self-adjusting or balanced trees.

**Work:** Accept ordered keys plus successful and optionally unsuccessful search weights. Return expected cost, root choices, and reconstruct the tree. Begin with O(n³) time and O(n²) space; add the Knuth monotonicity optimization to reach O(n²) only with tests proving its preconditions.

**Verification:** Empty and singleton inputs, equal and highly skewed weights, unsuccessful-search probabilities, reconstruction validity, and randomized comparison with exhaustive tree enumeration for small n.

**Completion record:** Added generic and naturally ordered constructors, immutable reconstructed nodes, interval root queries, and exact-shape `binary_tree` materialization. Tests cover successful-only and unsuccessful-only weights, deterministic ties, invalid inputs, defensive key ownership, adapter shape, concurrent independent builds, and 180 randomized cases through six keys checked against exhaustive tree-shape enumeration. `go test -race -count=1 ./optimal_bst`, `go vet ./optimal_bst`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Apple M4 Max medians were 6.783 µs for n=32 and 400.591 µs for n=128.

**Next checkpoint:** Begin Phase 12 in `polygon_triangulation`, including clockwise/counterclockwise vertices, generic triangle costs, deterministic minimum-cost reconstruction, and exhaustive small-polygon comparison.

### 12. Minimum-cost convex-polygon triangulation

**Status:** Complete (2026-12-18).

**Target:** a `geometry` operation or a focused `polygon_triangulation` package.

**Implementation decisions:** `Triangulate` accepts generic vertices in clockwise or counterclockwise cyclic order and any deterministic finite triangle-cost callback. `MinPerimeter` supplies a `g_lib.Point2D` adapter. Interval dynamic programming chooses the lowest intermediate index on ties and reconstructs sorted internal diagonals plus triangles. Inputs with fewer than three vertices return an empty zero-cost result.

**Usefulness:** Triangulation is a basic geometry preprocessing step, and the weighted version demonstrates interval dynamic programming. A generic cost callback also supports minimum perimeter, maximum-edge, or application-specific triangle costs.

**Work:** Accept vertices in convex cyclic order and a triangle-cost function. Compute the optimum in O(n³) time and O(n²) space, then reconstruct non-crossing diagonals. Document orientation and index conventions.

**Verification:** Triangles and quads, collinear consecutive vertices, clockwise/counterclockwise input, deterministic ties, reconstruction without crossings, and exhaustive comparison for small polygons.

**Completion record:** Added generic minimum-cost triangulation, Euclidean perimeter costs, immutable results with defensive triangle/diagonal copies, examples, documentation, Makefile, and benchmarks. Tests include 140 randomized regular polygons through seven vertices compared with exhaustive triangulation enumeration under perimeter and maximum-edge costs, plus orientation, collinearity, negative costs, invalid callbacks, crossing checks, and concurrent independent calls. `go test -race -count=1 ./polygon_triangulation`, `go vet ./polygon_triangulation`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Apple M4 Max medians were 7.261 µs for n=16 and 375.036 µs for n=64.

**Next checkpoint:** Begin Phase 13 in `round_robin`, implementing the circle method with deterministic generic pairings and explicit byes for odd participant counts.

## P3: specialized or educational additions

### 13. Round-robin tournament schedules

**Status:** Complete (2026-12-18).

**Target:** a small `round_robin` package.

**Implementation decisions:** Generic `Schedule` uses the circle method with positional indexes, so equal labels remain distinguishable. Even n produces n-1 rounds; odd n greater than one produces n rounds with explicit bye values and indexes. Zero and one participant produce no rounds. Pairing order is deterministic and does not assert home/away venues.

**Usefulness:** Produces each-pair-once fixtures with at most one match per participant per round. It is directly useful for leagues and small scheduling tools but has less algorithmic reuse than the items above.

**Work:** Implement the circle method for any participant count, inserting a bye for odd counts rather than limiting input to powers of two. Return rounds of pairs with deterministic ordering and optional generic participant labels.

**Verification:** Counts from zero through moderate sizes, odd byes, every unordered pair exactly once, and no participant twice in one round.

**Completion record:** Added generic positional schedules, explicit byes, examples, documentation, Makefile, and benchmarks. Exhaustive tests cover every count from zero through 64, all unordered pairs, per-round participation, bye distribution, deterministic ordering, equal labels, input preservation, and concurrent independent calls. `go test -race -count=1 ./round_robin`, `go vet ./round_robin`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Apple M4 Max medians were 648.1 ns for n=16 and 35.816 µs for n=128.

**Next checkpoint:** Begin Phase 14 in `buddy_allocator`, managing caller-owned storage offsets with power-of-two splitting, recursive coalescing, checked allocation/free, and a randomized model.

### 14. Explicit buddy/free-list allocation

**Status:** Complete (2026-12-18).

**Target:** a new `arena` or `buddy_allocator` package managing offsets into caller-owned byte storage.

**Implementation decisions:** `New` requires power-of-two storage capacity and minimum block size. Allocation uses the lowest offset in the smallest suitable size class; free recursively coalesces buddies. Offsets identify caller-owned storage and are aligned to their rounded block sizes. Metadata tracks live blocks and historical frees to distinguish invalid and duplicate frees. The package manages offsets only and does not access storage bytes.

**Usefulness:** Explicit allocation remains relevant to binary file formats, fixed arenas, simulators, and predictable buffer pools. Buddy allocation is still used for contiguous page allocation in operating-system memory management ([Linux memory-management notes](https://github.com/fspv/linux-memory-book/blob/master/06-buddy-allocator.md)). Its narrower audience and Go's managed runtime place it last.

**Work:** Manage offsets rather than Go pointers; support power-of-two block splitting/coalescing, allocation alignment, free, and full double-free/out-of-range checks. A first-fit/best-fit free list can be a comparison backend. Keep this separate from garbage collection.

**Verification:** Split/coalesce sequences, fragmentation, exhaustion, alignment, invalid frees, randomized model-based allocation, and benchmarks against simple slice-backed pools.

**Completion record:** Added caller-owned offset allocation, deterministic splitting, recursive coalescing, allocation statistics, checked frees, examples, documentation, Makefile, and comparison benchmarks. Tests cover configuration and request validation, alignment, fragmentation, exhaustion, invalid/interior/duplicate frees, storage preservation, concurrent independent allocators, and 150 seeded randomized trials of 500 operations against an occupancy model. `go test -race -count=1 ./buddy_allocator`, `go vet ./buddy_allocator`, the benchmark matrix, `git diff --check`, and `make build test vet` passed on 2026-12-18. Apple M4 Max medians for 32 allocate/free pairs were 2.063 µs at capacity 4,096 and 2.079 µs at capacity 65,536; the warmed exact-size slice pool took 374.2 ns and 372.2 ns respectively.

**Roadmap completion:** All 14 phases have been delivered. The final repository gate and commit complete the roadmap; Hunt–Szymanski, replacement selection, polyphase merging, and full Lin–Kernighan remain documented optional optimizations.

## Coverage audit by chapter

| Chapter                | Already represented in Pluto                                                 | Missing material and disposition                                                          |
|------------------------|------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------|
| 1. Design and analysis | Complexity conventions throughout; graph ADTs                                | Traffic-conflict graph coloring: item 7                                                   |
| 2. Basic ADTs          | Lists, stacks, queues, maps, recursion examples                              | Cursor/shared-cell implementations are representation exercises, not new public packages  |
| 3. Trees               | Binary search, AVL, red-black, splay, B-trees, traversals                    | General ordered n-ary trees: item 6                                                       |
| 4. Sets                | Bit vectors, hash tables, dictionaries, priority queues, maps                | Multilists and dual structures are covered by existing container combinations             |
| 5. Advanced sets       | Tries, union-find, configurable B-trees                                      | Split/join: item 8; LCS: item 3                                                           |
| 6. Directed graphs     | Adjacency structures, DFS/BFS, Dijkstra, Floyd–Warshall, DAG algorithms, SCC | No material core gap found                                                                |
| 7. Undirected graphs   | MSTs, traversals, connected components, bipartite matching                   | Articulation points/biconnectivity: item 1                                                |
| 8. Sorting             | Quick, heap, merge, shell, string/radix helpers                              | Selection: item 2; generic bin sort: item 5; elementary sorts listed below                |
| 9. Recurrences         | Recurrence-based implementations and benchmarks                              | A general recurrence solver is a computer-algebra project, not a core container algorithm |
| 10. Design techniques  | Closest pair, Huffman coding, greedy algorithms, dynamic programming         | Items 3 and 9–13; Karatsuba and small teaching examples listed below                      |
| 11. External storage   | B-trees, disk B+ tree, hashing/indexing, buffered I/O                        | External sorting: item 4                                                                  |
| 12. Memory management  | Go runtime supplies managed memory                                           | Explicit allocator: item 14; garbage collectors listed below                              |

## Material deliberately left out of the implementation roadmap

These topics are absent as standalone Pluto APIs, but adding them would provide little reusable capability or would conflict with the platform:

- **Bubble sort and standalone selection/insertion sort:** educationally useful, but existing general-purpose sorts are better defaults and insertion sort already appears as an internal small-partition optimization. Add examples only if a teaching package is desired.
- **A literal 2–3-tree package:** `b_tree.NewBTree` accepts order 3 and provides the same balanced search-tree model. Item 8 adds the actually missing operations.
- **Karatsuba multiplication:** Go's [`math/big`](https://pkg.go.dev/math/big) already supplies arbitrary-precision integers with optimized multiplication. A small example is reasonable; a new numeric stack is not.
- **Towers of Hanoi, change making, best-of-series probability, and minimum linear arrangement:** retain as focused examples or exercises unless a concrete library use case appears.
- **Generic backtracking, dynamic-programming, greedy, or divide-and-conquer frameworks:** their callbacks and state transitions differ too much for one useful abstraction. Implement concrete algorithms such as coloring, LCS, TSP, and optimal BSTs instead.
- **Polyphase tape merging:** benchmark-driven optional work within item 4, after practical file-based external sorting.
- **Reference counting, mark-and-sweep, copying collection, and compaction:** these belong to language runtimes and require object-graph/root access that a normal Go data-structure library does not own.

## Cross-cutting implementation and verification

- Follow each package's existing generic, comparator, iterator, error, and documentation conventions; add no external dependencies.
- Add thread-safe twins only where this repository already has a corresponding family and the base implementation is stable.
- Include examples, complexity documentation, randomized model tests, edge cases, and meaningful benchmarks for every new package.
- Run `go test ./...`, the package race tests where twins are added, and `make build test vet` before considering an item complete.
- Revisit the ranking after P0: measured user demand or a concrete dependent package can justify promoting a P1/P2 item.

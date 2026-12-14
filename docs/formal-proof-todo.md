# Formal proof of correctness: research and implementation plan

Status: Phases 0–7 complete (`verification/results/phase7-report.md`,
`verification/manifests/*.json`, `.github/workflows/verification.yml`); 33 core
packages (`shell_sort`, `union_find`, `heap`, `merge_sort`, `sll`, `stack`,
`queue`, `bag`, `evicting_queue`, `queue_dll`, `dqueue`, `dll`, `quicklist`,
`stream`, `quick_sort`, `heap_sort`, `multiway_merge`, `string_sort`,
`ordering`, `priority_queue`, `multiway_pq`, `stable_pq`, `min_max_pq`,
`index_pq`, `binomial_queue`, `fib_heap`, `binary_search_st`, `ranges`,
`range_set`, `range_map`, `fenwick_tree`, `segment_tree`, `sparse_vector`) carry
machine-readable proof manifests verified with zero escape hatches. Four go2lean
model limitations (`multiway_merge` stability via unmodeled `index_pq.compare`
closure; `min_max_pq` `trickleDown` via unmodeled `bestDescendant`
mutating-local closure; `sparse_vector` `Clone` and `Plus` via unmodeled
`maps.Copy`) are recorded as shown-spurious model artefacts, never counted as
passes — see `verification/manifests/multiway_merge.json`,
`verification/manifests/min_max_pq.json` and
`verification/manifests/sparse_vector.json`. Phase 6 was developed on
`wip/glm-phase-06-mergeable-heaps` and Phase 7 on
`verify/phase-07-arrays-ranges-and-fenwick`. The P0–P2 feature releases add 17
packages requiring proof work; they are appended as Phases 43–52 below and
remain unverified until they independently pass the phase gate.

Date: 2026-12-10 (revised from 2026-12-07, 2026-12-05, 2026-12-04 and 2026-11-22)

## 1. Executive summary

Formal verification is feasible for a substantial part of Pluto, but there is
no drop-in Go equivalent of Rust's Kani that can consume this entire module.
The practical route is a combination of:

1. **go2lean** for an initial Go/SSA-to-Lean pilot and bounded counterexample
   search on generic, slice-based code;
2. **Gobra** for annotated, heap-manipulating Go and eventually selected
   concurrent code, after a spike confirms support for the required Go subset;
3. **Dafny** models for difficult mathematical algorithms, with differential
   tests connecting the verified model to the Go implementation;
4. **Goose plus Perennial/Rocq** only for the small number of concurrent or
   crash-safe components whose assurance requirements justify an interactive
   proof; and
5. **TLA+/PlusCal** for lock, cache, and disk protocols where a state-machine
   model is more valuable than a direct proof of every Go statement.

A useful first milestone is a **12–16 person-week pilot**, not a repository-wide
annotation exercise. It should verify a small slice sort, union-find, a binary
heap, and one pointer-based container, while establishing a repeatable CI and
proof-maintenance workflow.

A high-value sequential core—linear containers, union-find, heaps, sorting,
ordered arrays, checked integer math, ranges, Fenwick/segment trees, substring
search, and the basic graph traversals—is approximately **24–48 person-months**
with one experienced verification engineer and a library maintainer available
for specification questions. Verifying essentially the whole repository,
including the `_ts` variants, the lock-free sharded `cache`, the
`srcpos`/`regex_ast`/`nfa`/`dfa` automata pipeline, the Guava-style collection,
math, and statistics packages, codecs, numerical error bounds, probabilistic
structures, and disk formats, is more plausibly **190–500 person-months**.
These are planning ranges, not quotations; the pilot is intended to replace
them with measurements.

The strongest existing assets are the model-based randomized tests, structural
invariant checkers, independent oracles (including pinned Guava differential
traces, `math/big` exact-arithmetic oracles, preserved pre-optimization
reference implementations, and NFA-vs-DFA differential checks), and
optimality/correctness certificates. They should become the specifications and
proof lemmas rather than being replaced by a parallel, less precise contract
language.

## 2. What “formally validated” must mean

A successful proof is always relative to a specification, a semantics, and a
trusted computing base. “This package is correct” is not a sufficiently precise
claim. Each verification record should state all of the following:

- **Implementation coverage:** the exact Go revision, files, exported methods,
  generic instantiations, and dependencies covered.
- **Safety:** absence of out-of-bounds access, nil dereference, unexpected panic,
  integer overflow where relevant, data races, and invalid pointer ownership.
- **Functional correctness:** refinement of an abstract model, such as a
  sequence, finite map, multiset, graph relation, or mathematical vector.
- **Termination:** partial correctness alone does not rule out an infinite loop.
  Total correctness requires a decreasing measure or another termination proof.
- **Bounds:** whether a result is exhaustive for all inputs or only for bounded
  sizes, bounded loop unrolling, bounded schedules, or bounded arithmetic.
- **Assumptions:** comparator laws, hash-function behavior, no caller mutation,
  random-source properties, IEEE-754 behavior, allocator behavior, and operating
  system or disk models.
- **Trusted base:** the verifier, SMT solver or proof kernel, Go-to-model
  translator, standard-library models, Go compiler, and runtime.

The following claims should remain separate:

- A **bounded model-checking pass** is not an unbounded proof.
- A **Dafny or TLA+ model** is not a proof of the Go code unless a checked
  refinement or a well-tested equivalence argument connects them.
- **Race-detector and fuzzing success** is evidence, not a proof.
- **Round-trip testing a codec** does not by itself prove compatibility with its
  external format or bounded behavior on hostile input.
- **An asymptotic complexity statement** needs a cost model and its own proof;
  functional correctness does not establish it.
- **Probabilistic accuracy** for Bloom filters or HyperLogLog needs a
  probabilistic argument, not merely deterministic functional verification.

## 3. Repository baseline

At the time of this revision the repository contains approximately:

- **173** top-level package directories with Go files (**111** non-`_ts`
  packages, **55** paired `_ts` twins, and **7** standalone `_ts` packages:
  `b_tree_disk_ts`, `cuckoo_grow15_ts`, `database_disk_ts`,
  `hash_index_disk_ts`, `lru_disk_ts`, `sharded_hash_ts`, and `stack_sll_ts`),
  plus **5** `internal/` packages (`guava_compare`, `lzmacore`, `murmur3`,
  `tableview`, and `testgraphs`) and the `examples/grep` demo suite;
- **130,000** production Go lines across top-level packages (~133,400 including
  `internal/`, ~134,700 including `examples/`); and
- **224,000** test Go lines across top-level packages (~224,500 including
  `internal/`).

The module remains on Go 1.27.0 with zero external dependencies (stdlib only,
including tests); Phase 0 and Phase 1 proof artifacts live in the isolated
nested `verification/` module so Pluto's root `go.mod` carries no verifier
dependencies. The tests already provide several useful specification patterns:

- sequence and map models for lists, queues, hash tables, linked maps,
  multisets, multimaps, bimaps, tables, immutable snapshots, and tries;
- sorted-slice models and permutation checks for heaps, `min_max_pq`,
  `ordering`, and sorting;
- structural checks for AVL, red-black, B-tree, interval, skip-list,
  open-addressing backward-shift table, and disjoint-range invariants;
- independent brute-force oracles for suffix arrays, geometry, matching,
  graph algorithms, and `cache` expiration queues;
- pinned Guava differential traces and committed goldens
  (`internal/guava_compare`, pinned to Guava commit
  `36e3995499d6c3b74b1207d362fa9e19915d2589`) covering `multiset`, `multimap`,
  `bimap`, `table`, `evicting_queue`, `min_max_pq`, `immutable`, `ranges`,
  `range_set`, `range_map`, `cache`, `hashing`, `bloom_filter`,
  `generic_graph`, `ordering`, `math_util`, `stats`, `intern`, and
  `linked_hash_map`;
- `math/big` exact-arithmetic oracles and threshold sweeps for `math_util`,
  plus preserved pre-optimization reference implementations for `range_set`,
  `range_map`, `stats` (introselect), `bloom_filter`, and `generic_graph`;
- NFA-vs-DFA differential testing (`examples/grep`'s `TestEnginesAgree`) across
  `srcpos`, `regex_ast`, `nfa`, and `dfa`;
- mutation-tested concurrency guards for `cache`'s lock-free reads, lossless
  buffered LRU, and expiration queues;
- LP-duality certificates for `assignment_problem`;
- capacity, conservation, and min-cut certificates for `maxflow`; and
- solution and infeasibility certificates for `gauss`.

A certificate checked at run time is not yet a static correctness proof: a
buggy implementation could compute an invalid answer and reject it, or the
certificate checker could be wrong. It is nevertheless an excellent basis for
a theorem and an independently testable specification.

## 4. Why Kani does not transfer directly

[Kani](https://model-checking.github.io/kani/) is a Rust model checker that
uses proof harnesses and CBMC to check safety and correctness properties. Its
architecture consumes Rust compiler MIR and tracks nightly Rust compiler
interfaces. It is therefore not a Go verification frontend. The issue is not
simply that someone “modified the Rust compiler”; it is that Kani's analysis is
built around Rust's compiler intermediate representation and Rust semantics.

Go's exported AST, type checker, and SSA packages make a separate frontend
possible without forking the Go compiler, but one still has to model slices,
interfaces, maps, defer, goroutines, allocation, overflow, and the memory model.
That frontend and its semantics become part of the trusted base.

## 5. Candidate systems and recommended roles

### 5.1 go2lean: first direct-source pilot, with strict proof gates

[go2lean](https://github.com/fooexec/go2lean) translates Go through `go/ssa`
into an executable Lean 4 model. It supports generic functions instantiated at
concrete types, ordinary Go postconditions, bounded search, replay of candidate
counterexamples as real Go tests, and a `prove` workflow for loop invariants.

This makes it a strong candidate for `shell_sort`, `merge_sort`, `union_find`,
and other slice-oriented pilots. Its bounded search is also useful before
investing in a proof.

Its own [limitations](https://github.com/fooexec/go2lean/blob/main/docs/limitations.md)
are material: search exhaustion is not a proof; termination is not covered by
its functional theorems; spare slice capacity is outside the proof model; and
proof support for structs, pointers, maps, and methods is limited. Model gaps
and under-approximations must be reviewed. Therefore:

- use it first for concrete generic instantiations and simple data types;
- record every `assume`, fuel, slice bound, and unmodeled dependency;
- require Lean kernel-checked certificates, not only a successful search;
- add a separate termination argument where total correctness is required; and
- do not select it as the pointer/concurrency proof engine without another
  capability spike.

Estimated initial setup and pilot: **2–4 weeks**, overlapping the general
specification work below.

### 5.2 Gobra: primary candidate for heap ownership and concurrency

[Gobra](https://github.com/viperproject/gobra) is an automated modular verifier
for annotated Go, built on Viper and SMT backends. Its
[tutorial](https://github.com/viperproject/gobra/blob/master/docs/tutorial.md)
documents pre/postconditions, loop invariants, termination measures, recursive
predicates, mathematical sequences/sets/multisets, slice permissions, mutexes,
channels, and goroutines. It can check memory safety, crash safety, data-race
freedom, and functional contracts.

This is the best conceptual fit for linked lists, trees, graph objects, and
selected `_ts` wrappers. Recursive separation-logic predicates can describe a
tree or list while abstracting it as a sequence or map.

Risks:

- annotated `.gobra` source is not identical to ordinary `.go` source, so a
  generated or synchronized proof copy creates a maintenance obligation;
- Go 1.27 language and standard-library coverage cannot be assumed;
- generic type parameters, `cmp.Ordered`, range-over-func iterators, and
  function-valued comparators need a concrete support spike; and
- SMT quantifiers and recursive predicates can require substantial proof
  guidance and may become brittle across verifier releases.

If generics are unsupported for a target, verify a mechanically generated
non-generic specialization such as `int` and keep the generated file, template,
hash, and differential tests under version control. That proves the specialized
code, not every possible instantiation of the generic source.

Estimated setup and capability spike: **3–6 weeks**. A pointer-based pilot is
likely to take another **4–8 weeks**.

### 5.3 Dafny: executable reference models and difficult proofs

[Dafny](https://dafny.org/latest/DafnyRef/DafnyRef) provides contracts,
inductive datatypes, sets, sequences, multisets, termination proofs, and
automated verification. It is appropriate for proving the algorithm first:
quicksort partitioning, red-black rotations, KMP construction, shortest paths,
matching, or a codec's bitstream relation.

For Pluto, a Dafny proof alone establishes the correctness of the model. The
connection to Go must include:

- translation or code-generation rules that are reviewed and pinned;
- differential tests over the existing fixed-seed and adversarial corpora;
- explicit checks for integer width, overflow, float rounding, aliasing, and
  mutation differences; and
- trace-level comparisons at important loop boundaries where practical.

This route is lower risk for a hard algorithm but weaker as a direct claim
about the shipped Go source. Budget **1–3 weeks** to establish the model/test
workflow, then the algorithm-specific proof cost.

### 5.4 Goose and Perennial/Rocq: high-assurance concurrent and storage cores

[Goose](https://github.com/goose-lang/goose) translates a carefully selected Go
subset to a Rocq/Coq model for verification with Perennial and Iris. It is
particularly relevant to concurrent and crash-safe storage.

It is not a low-cost whole-module solution. Goose intentionally supports only a
subset of Go, including restrictions on ordinary assignment, and the translator
and semantics are trusted. Generic Pluto containers would need adaptation or a
specialized implementation. Use this route only when an interactive proof is
justified—for example, a crash-atomic on-disk B-tree protocol or a concurrency
core that cannot be handled by Gobra.

Expect **2–3 months** to build expertise and prove a small component; realistic
storage proofs are multi-person-month projects.

### 5.5 TLA+/PlusCal: designs and protocols, not Go statement verification

TLA+/PlusCal with TLC is suitable for:

- lock acquisition and `Nl*` calling protocols;
- snapshot-iterator semantics and live write-through view isolation;
- multi-lock operations, lock ordering, and double-checked canonicalization
  (`intern`);
- LRU/LFU/TinyLFU admission and eviction state machines, plus `cache`'s
  lock-free read path, lossless MPSC read buffer, single-flight load coalescing,
  detached refresh, and per-shard expiration queues;
- sharded-table resizing, cuckoo background resizing, and migration; and
- disk write, free-list, recovery, and crash protocols.

TLC normally explores finite configurations. A passing finite model is bounded
verification; TLAPS or an inductive invariant is needed for a general theorem.
A refinement map and model-based test traces are needed to connect the model to
Go.

Budget **1–3 weeks per small protocol**, and **1–3 months** for a disk/recovery
protocol, excluding implementation-level refinement.

### 5.6 Other tools

VeGo is an interesting recent comment-annotation/SSA approach, but its published
concurrency support is a roadmap item and it does not yet provide the mature
heap and concurrency ecosystem needed here. It is reasonable to monitor, not to
make the foundation of this plan.

`go vet`, Staticcheck, fuzzing, property tests, and the race detector remain
valuable pre-proof quality gates, but are not counted as formal proof systems.

## 6. Verification targets and effort by family

The ranges below assume an engineer already familiar with the selected tool.
They cover the core sequential algorithm and its internal representation. They
exclude JSON, examples, rendering, convenience methods, and `_ts` wrappers
unless explicitly named. Shared abstract libraries and proofs should reduce the
cost of later packages; difficult specifications or tool gaps can increase it.

| Packages or family | Properties to prove | Preferred route | Typical effort |
|---|---|---|---|
| `stack`, `stack_sll_ts`, `queue`, `bag`, `dqueue`, `queue_dll`, `evicting_queue` | Sequence abstraction, order, capacity/index safety, ring-buffer wraparound/eviction, no lost elements | go2lean for slices/rings; Gobra for linked forms | 2–5 weeks each |
| `sll`, `dll`, `quicklist`, `stream` | Ownership, acyclic list shape, links, sequence/map abstraction, mutation safety | Gobra | 4–10 weeks each |
| `union_find` | Parent forest, representative consistency, partition preservation, rank bounds, termination of path halving | go2lean or Dafny, then Gobra if needed | 4–8 weeks |
| `heap`, `priority_queue`, `multiway_pq`, `stable_pq`, `min_max_pq` | Heap/min-max alternating-level order, multiset preservation, min/max result, bounded eviction, index maps, stable tie order | go2lean/Dafny | 4–10 weeks each |
| `index_pq`, `fib_heap`, `binomial_queue` | Heap order plus inverse index map, linking/cutting, degrees/marks, amortized state | Gobra plus Dafny model | 8–24 weeks each; Fibonacci heap may take longer |
| `shell_sort`, `heap_sort`, `merge_sort`, `quick_sort` | Sortedness, permutation preservation, stability where promised, termination, index safety | go2lean/Dafny | 4–10 weeks each; quicksort 8–14 |
| `multiway_merge`, `string_sort`, `ordering` | Sorted output, input multiset, stream stability, radix invariants, comparator composition laws, bounded-heap top-k (`LeastOf`/`GreatestOf`), termination | Dafny or go2lean | 3–12 weeks each |
| `hash_tab`, `hash_tab_bt`, `hash_tab_dll`, `hash_grow`, `cuckoo`, `cuckoo_grow15_ts`, `sharded_hash_ts` | Finite-map/set refinement under eq/hash agreement, backward-shift deletion reachability, single-probe `Upsert`/`UpsertFunc` panic-atomicity, cuckoo kick-chain rollback, background resize & `Scan` cursor coverage | Gobra plus TLA+ for resize/stripe protocols | 6–18 weeks each; cuckoo/sharded longer |
| `binary_search_st`, `tree_set`, `hash_set` | Finite-map/set abstraction, ordering/rank laws, duplicate replacement, batch operations | go2lean for arrays; Gobra for composed structures | 5–12 weeks each |
| `linked_hash_map`, `bimap`, `intern` | First-insertion list/index agreement, dual native-map vs probing-table parity, coupled forward/inverse bijection and conflict rollback, non-detaching JSON replace, double-checked concurrent first-representative canonicalization | Gobra; TLA+ for `intern` concurrency | 5–14 weeks each |
| `multiset`, `multimap`, `table` (and `internal/tableview`) | Positive-count/non-empty-key invariants, signed-`int` count overflow safety, AVL `TreeMultiset`/`TreeTable` invariants, intrusive-linked order, dense `ArrayTable` fixed universe & `present` bitmap, transpose/live-view consistency | Gobra plus Dafny for private tables/bulk merges | 8–20 weeks each |
| `immutable` | Defensive copy isolation across 11 collection families, read-only index publication safety, duplicate rejection vs first-occurrence collapse, shared backing-slice/group non-exposure, subview bounds | Gobra for ownership/immutability; go2lean for sorted slices | 6–14 weeks |
| `ranges`, `range_set`, `range_map` | Endpoint order/bound algebra, discrete-domain `Canonical` & overflow-checked `ContiguousSet`, sorted pairwise-disjoint/non-empty invariant enabling binary-searched `connectedWindow` splices, exact split/coalesce/complement | go2lean or Dafny | 5–12 weeks each |
| `set_view`, `set_util`, `map_util`, `iter_util` | Algebraic set-view membership/dedup without auxiliary sets, write-through `MutableView` predicate enforcement, odometer Cartesian / binary PowerSet early stop, `UniqueIndex`/4-way map diff, `iter.Seq`/`Seq2` composition and `iter.Pull` cleanup | go2lean/Dafny for pure logic; Gobra for live views | 2–6 weeks each |
| `fenwick_tree`, `segment_tree`, `sparse_vector` | Indexed map abstraction, prefix/range combination, canonical nonzero representation | go2lean/Dafny | 4–8 weeks each |
| `bitmap`, `crc`, `hashing` (and `internal/murmur3`) | Bit-vector semantics, index rules, polynomial/table equivalence, endian-explicit `HashCode`, chunk-independent Murmur3/SipHash/FarmHash/Fingerprint2011, `ConsistentHash` jump LCG bounds, plus rendezvous length framing, stable assignment, minimal remapping, and tie rules | go2lean or Dafny with bit vectors | 3–10 weeks each |
| `math_util` | Checked/saturating signed & unsigned arithmetic and conversions, exact `RoundingMode` divide/log2/log10/sqrt (threshold tables, no irrational ties), 128-bit `Binomial` overflow soundness, Montgomery-multiplication deterministic Miller–Rabin `IsPrime` over all `uint64` | go2lean/Dafny (bit-vector/SMT) plus Rocq/Lean for primality witness completeness | 6–14 weeks |
| `binary_tree`, `splay_tree` | BST order, parent/child ownership, node multiset, rotations and deletion | Gobra | 8–18 weeks each |
| `avl_tree`, `rb_tree`, `interval_tree` | BST plus cached height/color/max endpoint, rotations, deletion, rank where present | Gobra with Dafny support | 10–24 weeks each |
| `b_tree` | Node occupancy, sorted keys/children, recursive ownership, split/merge/rebalancing | Gobra/Dafny | 16–32 weeks |
| `skip_list` | Ordered level lists, spans/ranks, tower bounds, probabilistic-height assumptions | Gobra | 12–24 weeks |
| `trie`, `tst`, `patricia_trie` | String-keyed finite-map abstraction, path compression, pruning, prefix queries | Gobra/Dafny | 8–18 weeks each |
| `substring` | Leftmost-match semantics, DFA/skip-table invariants, rolling-hash verification | Dafny or go2lean | KMP 5–9; Rabin–Karp 3–6; Boyer–Moore 8–16 weeks |
| `suffix_array` | Suffix permutation/order, Kasai LCP, separator correctness for LCS | Dafny | 10–20 weeks |
| `srcpos`, `regex_ast`, `nfa`, `dfa` | Newline-aware source-position mapping; regex parse soundness and error location; Thompson NFA `^`/`$` boundary semantics and zero-alloc simulation; subset construction, byte-class compression, minimization preserving `Start`/`StartBOL` and lowest-rule tie-breaking, `MaxStates` guard, NFA≡DFA language equivalence | Dafny or Lean/Rocq for automata equivalence; Gobra/go2lean for parser/simulator | 12–28 weeks for the pipeline |
| `graph`, `digraph`, `symbol_graph` | Adjacency multiset, reachability, shortest BFS paths, components, cycles, SCC, Euler certificates | Gobra for containers; Dafny for algorithms | 2–8 weeks per query after the container proof |
| `generic_graph` | Directed/undirected `Graph`/`ValueGraph`/`Network` refinement, stable non-reused node/edge IDs, capped arena windows, per-node degree-threshold open-addressing index, lazy BFS/DFS, transitive closure, immutable snapshots, dense/Dijkstra adapters | Gobra for storage/arena ownership; Dafny for traversals/closure | 10–24 weeks |
| `dijkstra`, `bellman_ford`, `floyd_warshall` | Path validity and minimality, relaxation invariants, negative-cycle meaning | Dafny plus verified dependencies | 8–18 weeks per algorithm family |
| `mst`, `global_mincut`, `bipartite` | Spanning/cut/matching certificates, minimality/maximality, component changes | Dafny | 10–24 weeks each |
| `maxflow`, `assignment_problem` | Conservation/capacity/min-cut or primal-dual certificates and construction correctness | Dafny; Gobra for the implementation | 16–36 weeks each |
| `lzw`, `huffman`, `run_length`, `compress_z` | Bitstream grammar, encoder/decoder relation, table lockstep, malformed-input bounds | Dafny model plus direct safety proof | 8–20 weeks each |
| `deflate`, `gzip`, `zlib`, `bzip2`, `lz4`, `xz`, `lzma` (and `internal/lzmacore`), `zstd`, `ppmd`, `ppmd8` | Format conformance, bit/Huffman/BWT/state-machine correctness, hostile-input bounds | Layered Dafny models and implementation proofs | 3–12 months per substantial codec |
| `fft`, `gauss`, `geometry`, `g_lib`, `kd_tree`, `geo` | Exact arithmetic relation, then a separate IEEE-754 rounding/error and termination analysis | Dafny/Rocq plus a floating-point framework | 2–6 months each for basic bounds; robust float proofs 6–18 months |
| `stats` | Introselect order-statistics correctness and Hoare/`partition3` termination, Type-7 quantile interpolation, Welford online/paired merge algebra, `minFloat`/`maxFloat` NaN/±Inf parity with `math.Min`/`math.Max`, then separate IEEE-754 rounding bounds | go2lean/Dafny for selection/algebra; floating-point framework for Welford error bounds | 4–10 weeks selection/algebra; 2–6 months float bounds |
| `bloom`, `bloom_filter`, `hyperloglog` | Deterministic state transitions, pooled `probeSink` equivalence to `hashing`, PBF1/Guava wire codecs, and no false negatives for Bloom; probabilistic error bounds separately | Gobra/Dafny plus probability theory | 4–10 weeks deterministic; 3–12 months probabilistic |
| `lru`, `lfu`, `tiny_lfu`, `cache` | Map contents plus recency/frequency/expiration policy, admission/eviction, capacity/weight conservation; for `cache`, lock-free open-addressing reads, entry-state release/acquire, lossless MPSC read buffer, single-flight coalescing, recursive-load detection, detached refresh, and O(expired) time-ordered queues | TLA+ then Gobra/Goose | 2–6 months per family; `cache` 4–12 months |
| `b_tree_disk_ts`, `database_disk_ts`, `hash_index_disk_ts`, `lru_disk_ts` | In-memory correctness, encoding, free lists, isolation, crash atomicity and recovery | TLA+ and Goose/Perennial | 6–18 months each |
| `_ts` twins (55 paired twins, incl. `bimap_ts`, `bloom_filter_ts`, `evicting_queue_ts`, `linked_hash_map_ts`, `min_max_pq_ts`, `multimap_ts`, `multiset_ts`, `range_map_ts`, `range_set_ts`, `table_ts`) | Underlying invariant, lock ownership, race freedom, linearizability, iterator/view snapshot semantics, absence of deadlock (single-lock discipline across two-operand ops, shared forward/inverse lock in `bimap_ts`) | Gobra; TLA+ for protocols; Goose for exceptional cases | Add 50–150% to each sequential proof |

The rows are not additive estimates: proving common comparator, multiset, list,
tree, graph, and iterator libraries once creates substantial reuse. Conversely,
proving all convenience APIs and every generic instantiation would add work not
represented here.

### Special cases

- **Comparator-based generic code:** require antisymmetry, totality, and
  transitivity, and require equality under the comparator to agree with the
  abstract key relation. A comparison function that subtracts integers can
  overflow; it cannot silently be assumed to implement a lawful order. This
  applies equally to `ordering`, `ranges`, `range_set`, `range_map`,
  `min_max_pq`, `multiset.TreeMultiset`, `table.TreeTable`, and
  `immutable.SortedSet`/`SortedMap`.
- **Hash tables and dual native/Func indexes:** prove map refinement
  independently of hash quality. Treat the hash function as deterministic for
  equal keys and bounded in cost. Prove the actual Cuckoo displacement/rebuild
  termination only under explicit cycle or fallback assumptions. Several newer
  packages (`multiset`, `multimap`, `table`, `linked_hash_map`, `intern`,
  `immutable`, and `generic_graph`) maintain private linear-probing tables with
  backward-shift deletion and Fibonacci home slots, and pair a closure-wrapped
  native Go `map` path for natural constructors with a Func table path for
  custom equality/hash; proofs must establish semantic parity between both
  backings (including NaN and `±0` behavior under `==`) and verify single-probe
  panic-atomicity (e.g., `hash_grow.UpsertFunc`).
- **Integer overflow, checked arithmetic, and discrete domains:** prove exact
  width-parametric bounds for `math_util`'s checked/saturating operations,
  128-bit `Binomial` early-overflow cutoff, and Montgomery residue reduction in
  `IsPrime`; similarly prove signed-`int` total-count overflow checks in
  `multiset` and `multimap`, and `2^64`-size overflow reporting in
  `ranges.ContiguousSet`.
- **Randomized skip lists and Bloom/HyperLogLog:** separate the deterministic
  transition theorem from distributional and expected-complexity claims. For
  `bloom_filter`, also prove that the pooled allocation-free `probeSink`
  encodes every primitive identically to `hashing.Hasher` and that Guava/PBF1
  serialization round-trips safely on malformed streams.
- **Float algorithms and statistics:** proving equality over mathematical reals
  is not a proof about `float64`. NaN, infinities, signed zero, overflow, FMA
  contraction, and rounding must be explicit. The documented geometry failures
  and `stats`'s explicit `minFloat`/`maxFloat` NaN/±Inf handling and NaN
  pre-scan before `QuantilesInPlace` selection show why this matters.
- **Iterators, live views, and JSON:** verify them as separate layers.
  Range-over-func, `iter.Pull` cleanup (`iter_util.NewPeeking`), live
  write-through views (`set_view`, `multimap`, `table`, `internal/tableview`),
  non-detaching in-place JSON replacement (`bimap`), reflection, generic
  unmarshalling, and live-versus-snapshot behavior add substantial language and
  specification complexity.
- **Regex and automata compilation (`srcpos`, `regex_ast`, `nfa`, `dfa`):**
  separate language-equivalence proofs (AST → Thompson NFA → subset DFA →
  minimized DFA, including `^`/`$` boundary semantics and lowest-rule
  tie-breaking) from informational `LiveRules`/`LivePos` metadata (excluded
  from minimization equivalence) and resource bounds (`MaxStates` blow-up guard
  and `{m,n}` AST cloning).
- **Concurrent wrappers, lock-free reads, and immutable snapshots:** proving
  that a mutex is present is not enough. Specify atomicity for compound
  methods, the lock caller owns during `Nl*` calls, callback reentrancy,
  two-object lock ordering (or operand-snapshot single-lock discipline),
  shared forward/inverse locks (`bimap_ts`), double-checked read/write locking
  (`intern`), and snapshot consistency. For `cache`, verify the release/acquire
  entry-state protocol (`state == entryLive`), lossless MPSC read-buffer
  draining, single-flight coalescing/cancellation, and timestamp monotonicity
  for O(expired) queue draining. For `immutable`, `ranges`, `generic_graph`
  snapshots, and `nfa`/`dfa` automata, verify post-construction immutability
  (no exposed mutable backing slices) so lock-free concurrent reads follow from
  data-race freedom.

## 7. Phases, branches, and acceptance criteria

### 7.1 How the work is chunked

Phase 0 and Phase 1 each took one working session. Every later phase is sized
to roughly **twice** that: about two such sessions, or a day or two of an
engineer's time per phase, with the codecs and disk stores as deliberate
exceptions because each single package there is larger than a whole normal
phase.

Each phase is one branch, one pull request, and one annotated tag, so work can
be stopped at a phase boundary and resumed later without leaving a half-proved
tree behind:

- **One branch per phase**, named `verify/phase-NN-<slug>` (for example
  `verify/phase-02-linear-sequences`), cut from `main` when the previous phase
  has merged. Unfinished work stays on its branch across as many 5-hour token
  windows or days as needed, and `main` only ever carries complete phases.
- **Start of every phase:** re-run `make -C verification manifests` before any
  new work. It fails if a production file changed since its proof was recorded,
  which means an earlier proof needs refreshing before the new phase builds on
  it.
- **End of every phase:** the Phase 1 gate, repeated (see 7.2): all proofs
  pass, the manifests are updated, each newly proven package's `README.adoc`
  gains a *Formal Verification* section, and `docs/formal-proof-todo.md`
  records the result.
- **A phase that runs long** is finished on its own branch across as many
  sessions as it needs. Nothing is merged part-way; a phase is either complete
  or it waits on its branch.
- **If a phase proves larger than estimated**, split the remainder into a
  continuation branch (`verify/phase-NN-b`) rather than weakening a contract
  or dropping a property to fit.

Phases are ordered by dependency: a package is proven after the packages it is
built on. Twin verification (Phase 37 onward) is grouped by family, not by
phase of the underlying package, so each twin family is one self-contained
piece of work.

### 7.2 Phase gate (applies to every phase)

A phase merges only when all of the following hold:

1. Every proof in the phase verifies with zero errors under the pinned tools
   (`verification/tools.versions`), with no `assume`, `trust`, `decreases _`,
   `sorry`, or `axiom`.
2. `make -C verification all` passes locally and CI is green on the branch.
3. Each newly proven package has a manifest in `verification/manifests/` with
   the SHA-256 of its production files, its covered symbols, properties,
   routes, bounds, and assumptions.
4. Each newly proven package's `README.adoc` has a *Formal Verification*
   section stating what was proven, by which route, and under what
   assumptions.
5. Any counterexample found becomes a regression test in
   `verification/regressions_test.go`, and any defect it exposes is fixed in
   production code on the same branch. A counterexample that does **not**
   reproduce on the real Go code is recorded in the package manifest under
   `known_spurious_counterexamples` with its evidence, the regression test still
   pins its inputs, and that property is reported as *uninformative* — never as
   a pass.
6. The phase checklist below is ticked and this document records measured
   timings and anything learned about the tools.

### 7.3 Phase 0: specification and tool spike — complete (2026-12-03, tag `v0.1.24`)

- [x] Pin tool versions and create an isolated `verification/` hierarchy; do not
      add verifier runtime dependencies to Pluto's production `go.mod`.
      (`verification/tools.versions`, `verification/go.mod`, `verification/Makefile`:
      Go `1.27.4`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` / Lake
      `5.0.0-src+eb6cafb`, Dafny `4.11.0` + Z3 `5.4.1` + .NET `8.0.134`, Gobra
      `v26.09` [`d2c5af54`] + Z3 `4.16.0` + OpenJDK `11.0.28` + `sbt 2.1.2`)
- [x] Define reusable comparators, sequences, multisets, finite maps, and panic
      conventions. (`verification/specs/README.md`, `common.dfy`, `common.gobra`)
- [x] Run go2lean on concrete `int` instantiations of `shell_sort` and `heap`.
      (`verification/go2lean/shell_sort_int/`, `verification/go2lean/heap_int/`)
- [x] Run Gobra on a small linked-list package and on a generic/comparator spike.
      (`verification/gobra/sll/sll.gobra`, `verification/gobra/generics_spike/`)
- [x] Write one Dafny model and differential-test it against Go.
      (`verification/dafny/shell_sort.dfy`, `heap.dfy`, `driver.dfy`, `diff_test.go`)
- [x] Record verification time, annotation lines, proof lines, unsupported
      constructs, trusted dependencies, and maintenance friction.
      (`verification/results/phase0-report.md`)

**Gate (passed):** select no more than two direct-source routes (`go2lean` for
concrete slice/array instantiations with Linux CI `bwrap` for `prove`/replay,
and `Gobra` on non-generic specializations for pointer/heap containers) plus
`Dafny` + Go differential testing for algorithmic reference models. See
`verification/results/phase0-report.md` for all measured timings and tool gaps.

### 7.4 Phase 1: first useful proofs — complete (2026-12-03, tag `v0.1.24`)

- [x] `shell_sort`: sortedness, permutation, termination, and bounds.
      (`verification/dafny/shell_sort.dfy`, `verification/go2lean/shell_sort_int/`,
      `verification/manifests/shell_sort.json`)
- [x] `union_find`: partition refinement, representative consistency, and
      termination of `Find`. (`verification/dafny/union_find.dfy`,
      `verification/go2lean/union_find_int/`, `verification/manifests/union_find.json`)
- [x] `heap`: multiset refinement and heap order for push/pop/fix/delete.
      (`verification/dafny/heap.dfy`, `verification/go2lean/heap_int/`,
      `verification/manifests/heap.json`)
- [x] `merge_sort`: sortedness, permutation, stability, and termination (plus
      exact `Inversions`). (`verification/dafny/merge_sort.dfy`,
      `verification/go2lean/merge_sort_int/`, `verification/manifests/merge_sort.json`)
- [x] One pointer container (`sll` via Gobra: `NewSll`, `IsEmpty`, `Len`, `Peek`,
      `InsertBeforeHead`, `Push`, `InsertAfterTail`, `Pop`, `Truncate`, `Search`,
      `Reverse`, `Delete`, `Equal`, `Clone`, plus Go differential test).
      (`verification/gobra/sll/sll.gobra`, `verification/gobra/sll/diff_test.go`,
      `verification/manifests/sll.json`)

**Gate (passed):** CI reruns all proofs on the exact source revision
(`.github/workflows/verification.yml`); counterexamples and edge witnesses
live in `verification/regressions_test.go`; each package has a machine-readable
proof manifest (`verification/manifests/*.json`) checked for live SHA-256
fidelity and zero escape hatches by `verification/manifests/manifest_test.go`.
See `verification/results/phase1-report.md` for timings and tool versions
(unified Z3 `4.16.0` for both Dafny `4.11.0` and Gobra `v26.09`, plus `go2lean v0.1.3`).

### 7.5 Remaining phases (Phases 2–51)

The original 168 remaining top-level packages (plus internal helpers
`internal/murmur3`, `internal/tableview`, `internal/lzmacore`,
`internal/testgraphs`) are partitioned across Phases 2–42 in six tracks. The
P0–P2 additions append 17 packages in Phases 43–51 under Track G. Every phase is
sized to roughly **2× Phase 0 + Phase 1** (typically 1,500–3,500 production
LOC or 2–7 packages of matching proof difficulty, except single substantial
codecs, disk stores, and graph/vector indexes that warrant their own phase).

---

#### Track A — Core sequential containers, sorting, math, hashing & Guava-style collections (Phases 2–13)

- [x] **Phase 2 (`verify/phase-02-linear-sequences`, complete 2026-12-03)** —
  6 packages (~2,450 LOC): `stack`, `queue`, `bag`, `evicting_queue`,
  `queue_dll`, `dqueue`.
  - *Routes:* Dafny `4.11.0` (Z3 `4.16.0`) + `go2lean v0.1.3` for `stack`,
    `queue`, `evicting_queue`; Gobra `v26.09` (Z3 `4.16.0`) for `bag` (+
    `go2lean`), `queue_dll`, `dqueue`.
  - *Results:* `stack.dfy` 19/19 (0.86s), `queue.dfy` 18/18 (0.67s),
    `evicting_queue.dfy` 29/29 (0.93s), `linear_driver.dfy` 7/7, all 4
    `go2lean` packages 100% `complete` (15/15 properties, 0 counterexamples),
    Gobra `bag.gobra` (6.58s), `queue_dll.gobra` (7.47s), and `dqueue.gobra`
    (7.54s) all 0 errors with bidirectional `Dseg` + `lemmaDsegSplitLast`;
    6 Go differential tests + manifests + README sections + regressions pass.
    See `verification/results/phase2-report.md`.

- [x] **Phase 3 (`verify/phase-03-linked-and-streams`, complete 2026-12-03)** —
  3 packages (~3,230 LOC): `dll`, `quicklist`, `stream`.
  - *Routes:* Gobra `v26.09` (Z3 `4.16.0`) for `dll`; Dafny `4.11.0` (Z3
    `4.16.0`) for `quicklist` (+ `go2lean v0.1.3`) and `stream`.
  - *Results:* `dll.gobra` 0 errors across 22 methods (10.7s, bidirectional
    `Dseg` + `Delete`/`Trim`/`TrimTail`/`Reverse`/`Concat`/`Equal`/`Clone`),
    `quicklist.dfy` 59/59 (2.06s, `1 <= |s| <= segCap` + cascading `MaybeMerge`
    + `DeleteRange`/`Trim`/`MoveHeadToTail`), `quicklist_int` 6/6 (7.1s),
    `stream.dfy` 51/51 (4.40s, ID total order + `AutoSeq` + consumer-group PEL
    state machine), `phase3_driver.dfy` 8/8; all 3 differential tests,
    manifests, README sections, and regressions pass. See
    `verification/results/phase3-report.md`.

- [x] **Phase 4 (`verify/phase-04-sorting-and-ordering`, complete 2026-12-03)** —
  5 packages (~1,000 LOC): `quick_sort`, `heap_sort`, `multiway_merge`,
  `string_sort`, `ordering`.
  - *Routes:* Dafny `4.11.0` (Z3 `4.16.0`) + `go2lean v0.1.3`.
  - *Results:* Dafny 0 errors for all five — `quick_sort.dfy` 170/170 (15.9s),
    `heap_sort.dfy` 22/22 (1.0s), `multiway_merge.dfy` 105/105 (1.9s),
    `string_sort.dfy` 867/867 (49.4s), `ordering.dfy` 32/32 (1.9s),
    `phase4_driver.dfy` 11/11; 5 Go differential tests pass. go2lean holds for
    `quick_sort` (3/3), `heap_sort` (4/4), `string_sort` (6/6), `ordering`
    (3/3), and `multiway_merge.MergeKEmpty`; `multiway_merge.MergeTwoSorted`
    reports 1 counterexample that is a **model artefact** (`index_pq.compare`
    unmodeled): all three witnesses pass on real Go, 65,536 exhaustive pairs
    pass, and the Dafny model proves stability. It is recorded as spurious with
    evidence, and that go2lean property is not counted as a pass. See
    `verification/results/phase4-report.md`.

- [x] **Phase 5 (`verify/phase-05-priority-queues`, complete 2026-12-04)** —
  5 packages (~2,600 LOC): `priority_queue`, `multiway_pq`, `stable_pq`,
  `min_max_pq`, `index_pq`.
  - *Routes:* Dafny `4.11.0` (Z3 `4.16.0`) + `go2lean v0.1.3`.
  - *Results:* Dafny 0 errors for all five — `specs/bheap.dfy` 37/37 (5.52s),
    `priority_queue.dfy` 20/20 (0.91s), `multiway_pq.dfy` 44/44 (1.23s, all
    `d >= 2` including `AppendHeap`+`Heapify`), `stable_pq.dfy` 25/25 (1.07s,
    FIFO stability surviving `Truncate`), `min_max_pq.dfy` 1,526/1,526 (6.59s,
    full alternating-level invariant + `BitLen` parity + bounded eviction),
    `index_pq.dfy` 45/45 (3.44s, `pq`/`qp` bijection + map refinement),
    `phase5_driver.dfy` 9/9 (1.54s); 5 Go differential tests pass bit-for-bit.
    go2lean holds exhaustively for `priority_queue` (6/6), `multiway_pq` (6/6),
    `stable_pq` (7/7), `index_pq` (5/5), and `min_max_pq.PushPeekMinMax` (3/3,
    52,060 inputs, 19/21 mutation kills); `min_max_pq` properties invoking
    `trickleDown` report 6 counterexamples that are **model artefacts**
    (`bestDescendant` mutating-local closure unmodeled): all six witnesses pass
    on real Go (`TestMinMaxPQGo2leanWitnesses`) and Dafny proves them
    unconditionally; recorded as spurious/uninformative, never counted as
    passes. See `verification/results/phase5-report.md`.

- [x] **Phase 6 (`verify/phase-06-mergeable-heaps`, complete 2026-12-07;
  developed on `wip/glm-phase-06-mergeable-heaps`)** — 2 packages (~1,390 LOC):
  `binomial_queue`, `fib_heap`.
  - *Routes:* Dafny `4.11.0` (Z3 `4.16.0`) algorithmic models; Gobra `v26.09`
    pointer ownership for `binomial_queue`; `go2lean v0.1.3`.
  - *Results:* Dafny 0 errors for both — `binomial_queue.dfy` 267/267 (4.3s:
    true binomial trees, 2^k nodes per degree-k tree, `Length` as the binary
    counter, merge as binary addition with carry), `fib_heap.dfy` 2,075/2,075
    (31s: heap order and index distinctness, cut + cascading cuts, consolidate,
    extract, exact index→value refinement), `phase6_driver.dfy` 8/8; 2 Go
    differential tests pass bit-for-bit, including which index wins a tie.
    Gobra `binomial_queue.gobra` 0 errors for `link`/`newNode`/`minRoot` and
    the distinctness lemmas — quantified ownership through the children slice
    (13 of 15 mutants killed; the 2 survivors are explained, not passes).
    go2lean holds for both wrappers (9/9 each, 0 counterexamples); the one
    counterexample it found mid-phase was real for the wrapper's own wrong
    assumption, not for the library. The first full run exposed fragile proof
    obligations in `shell_sort.dfy` and `fib_heap.dfy`; both were fixed at the
    root (§3.9–3.10 of the report). `string_sort.dfy` and `quick_sort.dfy`
    remain within 6s of the time limit (§7.6). See
    `verification/results/phase6-report.md`.

- [x] **Phase 7 (`verify/phase-07-arrays-ranges-and-fenwick`, complete 2026-12-10;
  developed on that branch, in the worktree Phase 6 was)** — 7 packages (~2,930 LOC):
  `binary_search_st`, `ranges`, `range_set`, `range_map`, `fenwick_tree`,
  `segment_tree`, `sparse_vector`.
  - *Routes:* Dafny `4.11.0` (Z3 `4.16.0`) functional models with Go
    differential tests; `go2lean v0.1.3`. No Gobra proof — none is needed for
    slices, maps and values, and each package is proved whole by its model.
  - *Properties:* sorted-array ST rank/floor/ceil (`binary_search_st`);
    endpoint algebra, discrete-domain `Canonical`, `2^64` overflow reporting
    (`ranges`); sorted pairwise-disjoint non-empty invariant enabling
    binary-searched `connectedWindow` splices (`range_set`, `range_map`);
    prefix/range combine (`fenwick_tree`, `segment_tree`); canonical nonzero
    representation & self-alias `Axpy` (`sparse_vector`). All proved, for every
    operation of each package, with total termination.
  - *Results:* Dafny 0 errors for all — `ranges.dfy` 602/602, `range_set.dfy`
    2,558/2,558, `range_map.dfy` 1,571/1,571, `binary_search_st.dfy` 168/168,
    `fenwick_tree.dfy` 387/387, `segment_tree.dfy` 1,154/1,154,
    `sparse_vector.dfy` 94/94, `phase7_driver.dfy` 327/327 (6,882 conditions
    with the shared specs; slowest 7.0s). The 7 Go differential tests pass, and
    a seeded-bug check kills 11 of 12 mutants of the packages (the survivor is
    equivalent, by the lemma that no fragment's lower bound equals the
    operand's). `range_map` reuses `range_set`'s lemmas under a `strict` flag
    rather than duplicating them. go2lean holds for 45 of the 47 wrapper specs;
    the 2 reports are `maps.Copy` model gaps, recorded as spurious. Every
    wrapper's spec oracles are checked against the library before go2lean runs
    (`TestSpecsHold`), and no wrapper function shares a helper with its oracle.
    No production Go source changed. Not modelled: the discrete-domain
    configurations of `range_set` and `range_map`. See
    `verification/results/phase7-report.md`.

- [x] **Phase 8 (`verify/phase-08-math-bits-and-hashing`, complete 2026-12-11;
  developed on that branch, in the worktree Phase 7 was)** — 4 packages +
  `internal/murmur3` (2,998 LOC): `math_util`, `bitmap`, `crc`, `hashing`
  (and `internal/murmur3`).
  - *Routes:* Dafny `4.11.0` (Z3 `4.16.0`) models — bit-vectors for bytes and
    words, unbounded integers for Go's integer types — with Go differential
    tests, exhaustive over every two-byte buffer where Go's word loops are not
    proved; `go2lean v0.1.3` for `crc`, `hashing` and `bitmap`. No Gobra proof.
    The Lean/Rocq check of Miller–Rabin witness completeness was not
    attempted: `IsPrime` is outside the model.
  - *Properties, proved:* checked/saturating add, subtract, multiply and the
    conversions for every integer width at once, with Go's own overflow tests
    shown right; `Modulo`; `GCD` as the greatest common divisor (`math_util`);
    Redis bit indexing, `SetBit`, `BitCount`, `BitPos` and the bit operations
    against their bit- and byte-wise definitions (`bitmap`); a CRC table as the
    shift register, the table update as the bit-by-bit CRC, and updates
    appending (`crc`); endian-explicit `HashCode` accessors and combiners,
    chunk-independent hashing, and `Rendezvous`'s framing, order independence
    for distinct weights, lowest-index ties and minimal remapping (`hashing`);
    termination and bounds of the five hash primitives and of `Sum128`.
  - *Results:* Dafny 0 errors for all — `math_util.dfy` 799/799,
    `bitmap.dfy` 802/802, `crc.dfy` 762/762, `hashing.dfy` 1,165/1,165,
    `phase8_driver.dfy` 41/41 (3,569 conditions; slowest 1.1s). The 15 Go
    differential tests pass, and a seeded-bug check kills 24 of
    25 mutants of the packages; the one survivor is the same program, by the lemma that the signed overflow test is symmetric in its factors. go2lean holds for all
    36 specs of the three wrappers, with no report. Every wrapper's spec
    oracles are checked against the library before go2lean runs
    (`TestSpecsHold`), and no wrapper function shares a helper with its
    oracle. No production Go source changed.
  - *Not modelled:* `ConsistentHash`; the values of the hash primitives
    (termination and bounds only); Go's word loops in `bitmap` and
    `ExecuteFieldOps`; and, in `math_util`, `IsPowerOfTwo`, `Mean`,
    `CheckedPow`, `SaturatingPow`, `Factorial`, `Binomial`, the rounding modes
    of `Divide`, `Log2`, `Log10`, `Sqrt`, and `IsPrime` with its Montgomery
    arithmetic — the plan's rounding-mode, `Binomial` and `IsPrime` goals for
    this phase were not reached, and are carried below as Phase 8's open
    remainder. go2lean cannot search `math_util`: `unsafe.Sizeof`, from which
    every bound of its checked functions comes, is an arbitrary value to it.
    See `verification/results/phase8-report.md`.

- [x] **Phase 9 (`verify/phase-09-chained-and-probing-hashes`)** — **complete
  (2026-12-12, committed locally on worktree branch)** — 4 packages
  (3,347 non-test LOC): `hash_tab` (723), `hash_tab_dll` (751), `hash_tab_bt`
  (716), `hash_grow` (1,157).
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (shared `hash_specs.dfy` + four
    models + verified driver + Go differential suite), Gobra `v26.09` + Z3
    `4.16.0` (separation-logic pointer-ownership proof `gobra/hash_tab/hash_tab.gobra`
    + Go differential test), and `go2lean v0.1.3` + Lean `4.35.0` (four
    direct-source wrappers with `TestSpecsHold` and `TestWrapperOraclesAreSeparate`).
  - *Properties:* generic finite-set/representative refinement under any
    equivalence relation `eq` and agreeing `hash` (strict weak order `cmp` for
    `hash_tab_bt`); `hash_tab` chain layout, in-place replacement, head prepend,
    batch ops, `Equal`, `Clone`, `Walk`/`All`/`Values`, plus Gobra acyclic
    `bucketNode` chain and disjoint table/clone heap ownership; `hash_tab_dll`
    live element handles surviving `Insert` replacement and O(1) `DeleteFound`
    (with `pluto/dll` pointer ownership proved in Phase 3's `dll.gobra`);
    `hash_tab_bt` algebraic BST per bucket with strictly sorted in-order walk
    and two-children in-order successor deletion; `hash_grow` hash-0 → 1 remap,
    power-of-two `home()` mask equivalence, contiguous `NoHole` linear probing,
    backward-shift `DeleteAt` termination even on a 100%-full table via
    lexicographic `(TotalDist, Rem)`, full-table forced growth, single-probe
    `Upsert`/`GetOrInsert`/`Remove`/`UpsertFunc` plus `UpsertFunc`
    panic-atomicity, and generation-stamped `Scan` cursor/restart/quiescent
    full-coverage laws.
  - *Results:* Dafny 0 errors, 0 warnings across all 6 files — `hash_specs.dfy`
    394/394, `hash_tab.dfy` 159/159, `hash_tab_dll.dfy` 479/479,
    `hash_tab_bt.dfy` 478/478, `hash_grow.dfy` 931/931, `phase9_driver.dfy`
    24/24 (2,465 conditions; slowest single condition 0.8 s). Gobra
    `gobra/hash_tab/hash_tab.gobra` 0 errors (10.3 s) + differential test pass.
    All 4 Go-vs-Dafny differential test suites pass, and a 25-mutant seeded-bug
    check across all four Go packages kills **25 of 25** mutants (after closing
    three test blind spots the mutation pass exposed: `Clone` bucket-order
    snapshot, same-length non-equal `Equal`, and wrapped `gap > hf && home == gap`
    backward-shift deletion). `go2lean` holds for all 38 specs (156 properties:
    86 `no_panic`, 32 `no_hang`, 38 `postcondition`; 93/156 exhausted; 167/212
    wrapper mutants killed) with 0 counterexamples, 0 out-of-fuel, 0 moot/stuck.
    42 panic/boundary witnesses pinned in `verification/phase9_regressions_test.go`.
    No production Go source changed.
  - *Not modelled / caveats:* `NewHashTab`'s random-seeded `hash/maphash` values;
    nil and zero-value read-only tables and documented panics (pinned in
    regressions); `String`/`StringFunc`, `Dump`, and JSON (`json.go`);
    `pluto/binary_tree` heap pointer ownership for `hash_tab_bt` (deferred to
    Phase 14); IEEE-754 `float64` rounding/NaN for `hash_grow`'s saturation
    threshold (modelled as positive rational in Dafny, havoc in `go2lean`, pinned
    in regressions); signed-`int` overflow in `hash_grow/scan.go:102`
    (`pos + count` when `pos > 0` and `count` is near `math.MaxInt`, noted in
    the report without changing production Go). See
    `verification/results/phase9-report.md`.

- [x] **Phase 10 (`verify/phase-10-cuckoo-sets-and-views`)** — **complete
  (2026-12-12, committed locally on worktree branch)** — 7 packages
  (3,292 non-test LOC): `cuckoo` (1,212), `hash_set` (797), `set_view` (203),
  `set_util` (80), `map_util` (88), `iter_util` (367), `g_lib` (545).
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (7 models + verified driver + Go
    differential tests), Gobra `v26.09` + Z3 `4.16.0` (separation-logic proofs
    for `cuckoo` kick-chain rollback and live `set_view.MutableView` + Go
    differential tests), and `go2lean v0.1.3` + Lean `4.35.0` (7 direct-source
    wrappers with `TestSpecsHold` and `TestWrapperOraclesAreSeparate`).
  - *Properties:* 4-position nibble-shifted cuckoo placement, hysteresis
    clamping (`2 * shrinkAt <= growAt`), xorshift64 kick-chain preservation and
    exact first-write rollback on kick-limit failure, `TryRebuild`, `Scan`
    (`cuckoo`); finite-set algebra, receiver-aliasing safety, zero-value
    operand adoption, functional constructors, and 5 set relations
    (`hash_set`); lazy auxiliary-set-free algebraic deduplication and
    predicate-enforced write-through `MutableView` (`set_view`); odometer
    `Cartesian` mixed-radix rank & strict lexicographic order and LSB-first
    binary `PowerSet` with early stop (`set_util`); atomic `UniqueIndex` and
    4-way disjoint `Difference`/`DifferenceFunc` partition (`map_util`);
    iterator combinators, pull-count bounds (`Take(0)`, `Only` ≤ 2, `At(-1)`),
    and `Peeking` cursor state machine (`iter_util`); generic slice/math
    utilities and exact real-number `Point2D`/`RectHV` planar predicates and
    minimum squared-distance optimality (`g_lib`).
  - *Results:* Dafny 0 errors, 0 warnings across all 8 files — `cuckoo.dfy`
    905/905, `hash_set.dfy` 973/973, `set_view.dfy` 439/439, `set_util.dfy`
    265/265, `map_util.dfy` 100/100, `iter_util.dfy` 51/51, `g_lib.dfy` 35/35,
    `phase10_driver.dfy` 43/43 (2,811 conditions; slowest 2.5 s). Gobra
    `gobra/cuckoo/cuckoo.gobra` (0 errors, 26 s) and `gobra/set_view/set_view.gobra`
    (0 errors, 4.3 s) + both differential tests pass. All 7 Go-vs-Dafny
    differential suites pass, and a 28-mutant seeded-bug check kills **28/28**
    mutants (after closing 3 blind spots: mid-delete hysteresis check in
    `cuckoo`, 2-element/pull-count `Only` check in `iter_util`, and `xmax`
    closed-boundary check in `g_lib`). `go2lean` holds for all 40 specs
    (140 properties, 0 counterexamples, 0 moot/stuck, 75/140 exhausted,
    148/200 wrapper mutants killed; `map_util.UniqueIndex` omitted from
    `go2lean` due to opaque `immutable` bound method values, with both probe
    witnesses pinned on real Go in `phase10_regressions_test.go`). No
    production Go source changed.
  - *Not modelled / caveats:* `hash/maphash` values; nil/zero-value reads and
    documented panics (pinned in `phase10_regressions_test.go`); `String`/
    `Dump`/`json.go`; IEEE-754 `float64` rounding, NaN/±Inf, and `math.FMA`
    contraction guard (scheduled for Phase 27); `cuckoo/scan.go` `pos + count`
    signed-`int` overflow for `count` near `math.MaxInt`; `iter.Pull` runtime
    internals; `g_lib.Remove` (`reflect.DeepEqual`), `Abs(MinInt)`/`Pow`
    overflow, and `DistanceTo` (`math.Sqrt`). See
    `verification/results/phase10-report.md`.

- [x] **Phase 11 (`verify/phase-11-guava-maps-and-multisets`)** — **complete
  (2026-12-12, committed locally on worktree branch)** — 3 packages:
  `bimap`, `linked_hash_map`, `multiset`.
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (3 models + verified driver + Go
    differential tests), Gobra `v26.09` + Z3 `4.16.0` (3 bounded ownership
    models + Go differential tests), and `go2lean v0.1.3` + Lean `4.35.0`
    (3 direct-source wrappers with `TestSpecsHold` and oracle separation).
  - *Properties:* coupled forward/inverse bijection, conflict rollback, and
    non-detaching JSON replace (`bimap`); native-map vs backward-shift probing
    parity and first-insertion order (`linked_hash_map`); positive counts,
    checked signed-`int` overflow, linked order, exact tree ranges, and
    inorder-preserving AVL rotation (`multiset`).
  - *Results:* Dafny 0 errors across all 4 files (72 verification conditions),
    Gobra 0 errors across all 3 proofs, all Go differential suites pass, and
    the one-at-a-time production mutation check kills **24/24** mutants.
    `go2lean` holds for all 6 specs (20 properties, 0 counterexamples,
    0 moot/stuck, 18/20 exhausted, 14/17 wrapper mutants killed). No
    production Go source changed.
  - *Not modelled / caveats:* Gobra uses bounded one-association bimap,
    two-entry ordered-map, and single-value multiset specializations; Dafny
    supplies the unbounded abstract maps/sequences. Random `hash/maphash`
    values, native Go map internals, nil/zero-value behavior, malformed JSON,
    full AVL cached heights/balance factors, and complexity claims are outside
    the proofs and pinned where applicable by regressions. See
    `verification/results/phase11-report.md`.

- [x] **Phase 12 (`verify/phase-12-multimap`)** — **complete (2026-12-12,
  committed locally on worktree branch)** — 1 multi-variant package:
  `multimap`.
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (unbounded model + driver + Go
    differential tests), Gobra `v26.09` + Z3 `4.16.0` (bounded parent/view
    ownership + Go differential tests), and `go2lean v0.1.3` + Lean `4.35.0`
    (concrete wrapper with `TestSpecsHold` and oracle separation).
  - *Properties:* non-empty-collection key invariant across all 5 variants,
    global vs per-key order, overflow-safe `PutAll`/`ReplaceValues`,
    representative semantics, and live `ValuesView`/`MapView` consistency.
  - *Results:* Dafny 0 errors (37 conditions), Gobra 0 errors, 300 differential
    traces pass, and the seeded production check kills **16/16** mutants.
    `go2lean` holds for all 4 specs (12 properties, 0 counterexamples,
    0 moot/stuck, 8 exhausted + 1 `exhausted_assuming`, 10/11 wrapper mutants
    killed). No production Go source changed.
  - *Not modelled / caveats:* Gobra is bounded to two associations. Concrete
    open-addressing/AVL representations, near-overflow allocation paths, and
    complexity claims are outside the models; representative and snapshot
    boundaries are pinned by regressions. See
    `verification/results/phase12-report.md`.

- [x] **Phase 13 (`verify/phase-13-table-and-immutable`)** — **complete
  (2026-12-12, committed locally on worktree branch)** — `table` (with
  `internal/tableview`) and `immutable`.
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (2 models + driver + differential
    tests), Gobra `v26.09` + Z3 `4.16.0` (bounded table ownership and immutable
    List defensive-copy proofs), and `go2lean v0.1.3` + Lean `4.35.0` (3
    concrete specs with `TestSpecsHold` and oracle separation).
  - *Properties:* sparse/dense cell-map invariants, fixed universe and presence,
    transpose and live views (`table`); defensive copies, subview bounds,
    read-only indexes, and shared backing/group non-exposure across all 11
    collection families (`immutable`).
  - *Results:* Dafny 0 errors (54 conditions), both Gobra proofs 0 errors,
    210 table + 430 immutable differential cases pass, and **16/16** production
    mutants die. `go2lean` holds for all 3 specs (9 properties, all exhausted,
    0 counterexamples, 6/14 wrapper mutants killed). No production Go changed.
  - *Not modelled / caveats:* Gobra uses bounded two-cell and List-specialized
    models. Dense/hash-index and pointer-view wrappers were omitted after
    go2lean index-out-of-range artefacts; real-Go differential and regression
    tests cover them. Concrete probing/AVL layouts, payload deep immutability,
    and complexity claims are outside the models. See
    `verification/results/phase13-report.md`.

---

#### Track B — Search trees, skip lists, tries & automata (Phases 14–20)

- [x] **Phase 14 (`verify/phase-14-bst-and-splay`)** — **complete (2026-12-12,
  committed locally on worktree branch)** — `binary_tree`, `splay_tree`.
  - *Routes:* Gobra `v26.09` + Z3 `4.16.0` (bounded ownership/rotation proofs),
  exact Go differential models, and deterministic regressions.
  - *Properties:* root/child ownership, BST order and node-set refinement,
    DeleteMin inorder suffix, exact left/right rotation invariance, and full
    top-down splay shape/inorder preservation in differential tests.
  - *Results:* both Gobra proofs report 0 errors, 150 bounded-BST traces and
    150 full-shape splay traces pass, and **12/12** production mutants die.
    No production Go source changed.
  - *Not modelled / caveats:* Gobra uses bounded three-node BST and two-node
    splay specializations. The complete top-down splay loop is covered by exact
    full-shape differential tests rather than a Gobra loop proof. Iterators,
    clone/equality, JSON, and complexity claims are outside the proof models.
    See `verification/results/phase14-report.md`.

- [x] **Phase 15 (`verify/phase-15-avl-and-tree-set`)** — **complete (2026-12-13,
  committed locally on worktree branch)** — `avl_tree`, `tree_set`.
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (unbounded functional proofs and
    executable differential driver), Gobra `v26.09` (bounded ownership proof),
    and deterministic real-Go regressions.
  - *Properties:* BST order + cached height + `|balance| <= 1` across rotations,
    single-descent `Upsert`/`Remove`, linear-merge set ops, balanced midpoint
    build, `tree_set` algebra and `Floor`/`Ceil`/`Index`/`Range` riders.
  - *Results:* Dafny verifies 39 proof units, Gobra reports 0 errors, 80 seeded
    90-operation traces for each real Go tree type and 160 algebra trials pass,
    and **12/12** production mutants die. No production Go source changed.
  - *Not modelled / caveats:* Dafny is a separately compiled functional model,
    not generated Go; the Gobra model is bounded to three nodes. Iterators,
    clone/equality, JSON, nil/zero-value behavior, and complexity claims are
    outside the formal models and pinned by production/regression tests. See
    `verification/results/phase15-report.md`.

- [x] **Phase 16 (`verify/phase-16-rb-and-interval`)** — **complete (2026-12-13,
  committed locally on worktree branch)** — `rb_tree`, `interval_tree`.
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (unbounded functional models and
    executable differential driver), Gobra `v26.09` (bounded ownership and
    rotation proofs), and deterministic real-Go regressions.
  - *Properties:* sorted red-black contents, equal black height, no red-red
    edges, root color and recolored rotations; exact closed-interval overlap
    and stabbing semantics plus `maxHi`-preserving rotations.
  - *Results:* Dafny verifies 29 red-black and 18 interval proof units, both
    Gobra models report 0 errors, 80 100-operation red-black traces and 80
    90-operation interval traces pass, and **14/14** production mutants die.
    No production Go source changed.
  - *Not modelled / caveats:* full CLRS insertion/deletion fixup branches are
    covered by production invariant and differential tests, with local formal
    rotation proofs rather than full translation validation. Gobra models are
    bounded to three nodes and two one-child rotation shapes. See
    `verification/results/phase16-report.md`.

- [x] **Phase 17 (`verify/phase-17-btree-and-skip-list`)** — **complete (2026-12-13,
  committed locally on worktree branch)** — `b_tree`, `skip_list`.
  - *Routes:* Dafny `4.11.0` + Z3 `4.16.0` (unbounded functional models and
    executable differential driver), Gobra `v26.09` (bounded sorted-sequence
    and linked-chain proofs), and deterministic real-Go regressions.
  - *Measured evidence:* B-tree 33 and skip-list 33 Dafny verification units,
    0 errors; driver 12 units, 0 errors; both Gobra models 0 errors. Differential
    testing covers 80 × 100 operations for every B-tree order 3–8 and 80 × 100
    mixed skip-list operations. All 16 targeted production mutants were killed.
  - *Scope:* B-tree order, occupancy, uniform leaf depth, split/promotion/local
    merge, and exact sorted updates; skip-list rank/index, neighbors, closed
    ranges, range/rank deletion, and span arithmetic. Complete production
    pointer rebalancing and multi-level splice operations are differentially
    tested rather than translation-validated. Random tower heights, iterators,
    JSON, convenience methods, and complexity claims are outside the proof
    models. See `verification/results/phase17-report.md`.

- [x] **Phase 18 (`verify/phase-18-trie-tst-patricia`)** — 3 packages (~2,220 LOC):
  `trie`, `tst`, `patricia_trie`.
  - *Routes:* Dafny 4.11.0 + Z3 4.16.0: 51 model verification units and 17
    executable-driver units; Gobra v26.09 + Z3 4.16.0: all three bounded
    pointer models verify with zero errors.
  - *Properties:* raw-byte finite maps, empty-key handling, exact prefix/dot
    queries, recursive trie and ternary updates, Patricia critical bits and
    exact-leaf descent, Redis globs and the intentional empty-key C quirk.
  - *Evidence:* 80 seeded 80-operation traces per real-Go package; deterministic
    binary-key and glob regressions; 20/20 production mutants killed. Complete
    SHA-256 manifests record the unbounded functional versus bounded pointer
    scopes. Arbitrary production pointer recursion, all other-key TST update
    preservation, runtime, and allocation claims are established by differential
    and production tests rather than translation validation. See
    `verification/results/phase18-report.md`.

- [x] **Phase 19 (`verify/phase-19-strings-and-suffix-array`)** — 2 packages
  (~615 LOC): `substring`, `suffix_array`.
  - *Routes:* Dafny 4.11.0 + Z3 4.16.0: 59 model verification units and 13
    executable-driver units; Gobra v26.09 + Z3 4.16.0: both bounded memory and
    arithmetic models verify with zero errors.
  - *Properties:* KMP borders and transitions, Boyer–Moore rightmost skips,
    Rabin–Karp rolling hashes and exact verification; complete sorted suffix
    permutations, adjacent LCP and inverse rank, first-sorted repeated-substring
    ties, and separator-based cross-half LCS.
  - *Evidence:* 80 seeded 100-operation traces per all three searchers, 400
    suffix-array texts, 1,600 LCS pairs, and exhaustive small-input regressions;
    19/19 production mutants killed. SHA-256 manifests distinguish the unbounded
    functional specifications from bounded Gobra contracts. Prefix doubling,
    Kasai construction, production pointer/table loops, runtime, and allocation
    behavior are differentially and exhaustively tested rather than claimed as
    translation-validated. See `verification/results/phase19-report.md`.

- [x] **Phase 20 (`verify/phase-20-regex-and-automata`)** — 4 packages +
  `examples/grep` oracle (~1,780 LOC): `srcpos`, `regex_ast`, `nfa`, `dfa`.
  - *Routes:* Dafny / Lean for automata language equivalence; `go2lean` / Gobra
    for parser & simulator safety.
  - *Properties:* newline-aware `Pos.Within` mapping (`srcpos`); regex AST
    parse soundness & located errors (`regex_ast`); Thompson NFA `^`/`$`
    boundary semantics and zero-alloc simulator (`nfa`); subset construction,
    byte-class compression, Hopcroft-style minimization preserving `Start`/`StartBOL`
    and lowest-rule tie-breaking (excluding informational `LiveRules`/`LivePos`),
    `MaxStates` guard, and NFA≡DFA language equivalence (`dfa`).
  - *Evidence:* 70 Dafny verification units across source positions, regex
    semantics/parser, finite automata and the executable driver; bounded Gobra
    models for source positions, class/escape handling, sparse sets and DFA steps.
    Eight thousand randomized parser traces, 3,200 NFA/DFA/minimized-DFA matches
    and 4,000 source-position cases compare real Go with the models. Direct
    regressions cover malformed patterns, cloning/repetition, BOL/EOF, multiple
    rules and `MaxStates`; 20/20 production mutants killed. SHA-256 manifests
    distinguish the unbounded functional/quotient models from bounded memory
    proofs. Production parser, Thompson construction and refinement are
    differentially tested rather than claimed translation-validated. See
    `verification/results/phase20-report.md`.

---

#### Track C — Graph algorithms & network optimization (Phases 21–24)

- [x] **Phase 21 (`verify/phase-21-basic-graphs`)** — 3 packages +
  `internal/testgraphs` (~2,630 LOC): `graph`, `digraph`, `symbol_graph`.
  - *Routes:* Gobra for graph containers; Dafny for graph queries.
  - *Properties:* adjacency multiset, DFS/BFS reachability & shortest-edge BFS
    paths, connected components, cycle & bipartiteness certificates, topological
    order, Kosaraju/Tarjan/Gabow SCC partition equivalence, transitive closure,
    Eulerian cycle/path certificates, frozen name↔index bijection.

- [x] **Phase 22 (`verify/phase-22-generic-graph`)** — 1 multi-type package
  (~2,260 LOC): `generic_graph`.
  - *Routes:* Gobra for storage/arena ownership; Dafny for traversals/closure.
  - *Properties:* directed/undirected `Graph`, `ValueGraph`, and unique-edge
    `Network` refinement; stable non-reused IDs, capped 3-index arena windows
    (no cross-window overwrite), degree-threshold open-addressing index, lazy
    BFS/DFS, transitive closure, immutable snapshot safety, dense/Dijkstra
    adapter soundness.

- [x] **Phase 23 (`verify/phase-23-shortest-paths-and-mst`)** — 4 packages
  (~1,910 LOC): `dijkstra`, `bellman_ford`, `floyd_warshall`, `mst`.
  - *Routes:* Dafny.
  - *Properties:* non-negative weight validation & shortest-path optimality
    (`dijkstra`); negative-cycle detection & AcyclicSP/LP (`bellman_ford`);
    all-pairs DP & whole-graph negative-cycle stamped walk (`floyd_warshall`);
    spanning-tree cut/cycle optimality across lazy Prim, eager Prim, Kruskal,
    and Borůvka (`mst`).

- [x] **Phase 24 (`verify/phase-24-cuts-matching-and-flow`)** — 4 packages
  (~1,440 LOC): `global_mincut`, `bipartite`, `maxflow`, `assignment_problem`.
  - *Routes:* Dafny + Gobra.
  - *Properties:* Stoer–Wagner phase contraction & cut minimality
    (`global_mincut`); Hopcroft–Karp / Kuhn augmenting paths + König minimum
    vertex cover certificate (`bipartite`); Edmonds–Karp conservation, capacity,
    and max-flow/min-cut certificate (`maxflow`); successive-shortest-paths
    primal-dual LP optimality certificate on caller weights (`assignment_problem`).

---

#### Track D — Numerical, geometric, statistics & probabilistic structures (Phases 25–28)

- [x] **Phase 25 (`verify/phase-25-stats-and-quantiles`)** — 1 package (~750 LOC):
  `stats` (algebraic & selection layer).
  - *Routes:* Dafny + `go2lean`.
  - *Properties:* deterministic introselect order-statistics correctness and
    Hoare/`partition3` termination, Type-7 quantile interpolation, algebraic
    Welford online/paired merge laws, `minFloat`/`maxFloat` NaN/±Inf parity with
    `math.Min`/`math.Max`, NaN pre-scan invariant.

- [x] **Phase 26 (`verify/phase-26-exact-numerical-and-geometry`)** — 5 packages
  (~2,400 LOC): `fft`, `gauss`, `geometry`, `kd_tree`, `geo` (exact/structural
  layer).
  - *Routes:* Dafny / Rocq.
  - *Properties:* radix-2 DFT/IFFT & padded/trimmed `Convolve` identities
    (`fft`); Gauss/Jordan elimination & Farkas `Dual` infeasibility certificate
    (`gauss`); integer-exact GrahamScan (with base-vertex guard), ClosestPair,
    and FarthestPair (`geometry`); 2-d k-d tree rectangle pruning & nearest/range
    completeness vs `PointSet` (`kd_tree`); geohash bit-interleaving &
    conservative range completeness (`geo`).

- [x] **Phase 27 (`verify/phase-27-ieee754-error-bounds`)** — floating-point
  assurance layer over Phases 25–26 (`stats`, `fft`, `gauss`, `geometry`,
  `g_lib`, `kd_tree`, `geo`).
  - *Routes:* Rocq/Flocq or Lean/Dafny IEEE-754 framework.
  - *Properties:* explicit NaN/±Inf/signed-zero propagation, unfused
    `math.FMA(x, y, 0)` planar predicate exactness (`g_lib`), Welford/FFT/Gauss
    rounding error bounds.

- [x] **Phase 28 (`verify/phase-28-probabilistic-structures`)** — 3 packages
  (~1,760 LOC): `bloom`, `bloom_filter`, `hyperloglog`.
  - *Routes:* Dafny / Gobra for deterministic layer; Lean/Rocq probability
    arguments for error bounds.
  - *Properties:* deterministic state transitions, Kirsch–Mitzenmacher
    no-false-negatives theorem, pooled `probeSink` byte-equivalence to `hashing`,
    PBF1 & Guava wire codec safety, HLL register-max merge monotonicity and
    partition bit-identity; separate probabilistic FPP and Ertl cardinality
    error-bound proofs.

---

#### Track E — Compression codecs (Phases 29–34)

- [x] **Phase 29 (`verify/phase-29-classic-codecs`)** — 4 packages (~1,490 LOC):
  `run_length`, `huffman`, `lzw`, `compress_z`.
  - *Routes:* Dafny + `go2lean`.
  - *Properties:* bitstream grammar, encoder/decoder round-trip, 511-node
    `readTrie` cap (`huffman`), widening-code & CLEAR lockstep (`lzw`,
    `compress_z`), bounded non-panicking behavior on hostile/truncated input.

- [x] **Phase 30 (`verify/phase-30-deflate-gzip-zlib`)** — 3 packages (~2,560 LOC):
  `deflate`, `gzip`, `zlib`.
  - *Routes:* Layered Dafny models + direct safety proofs.
  - *Properties:* RFC 1951 canonical Huffman & LZ77 decode/encode relation,
    stored/fixed/dynamic block bounds, RFC 1952 multi-member header/FHCRC/CRC-32
    framing (`gzip`), RFC 1950 FCHECK/FDICT/Adler-32 framing (`zlib`),
    hostile-input bounds.

- [x] **Phase 31 (`verify/phase-31-lz4-and-bzip2`)** — 2 packages (~2,320 LOC):
  `lz4`, `bzip2`.
  - *Routes:* Layered Dafny models + direct safety proofs.
  - *Properties:* LZ4 v1.6.5 header/block/content checksums, sequence offset
    framing, overlap-copy RLE safety (`lz4`); bzip2 BWT inverse bijection,
    MTF/RLE1/RUNA/RUNB and multi-table Huffman decoding (`bzip2`), hostile-input
    bounds.

- [x] **Phase 32 (`verify/phase-32-lzma-and-xz`)** — 2 packages +
  `internal/lzmacore` (~2,570 LOC): `lzma`, `xz`, `internal/lzmacore`.
  - *Routes:* Layered Dafny models + direct safety proofs.
  - *Properties:* range-coder probability normalization, LZMA/LZMA2 chunk
    framing, end-marker/size termination, concatenated streams & check
    verification, hostile-input bounds.

- [x] **Phase 33 (`verify/phase-33-zstd`)** — 1 substantial codec (~3,150 LOC):
  `zstd`.
  - *Routes:* Layered Dafny models + direct safety proofs.
  - *Properties:* RFC 8878 frame/skippable/checksum parsing, FSE/Huffman
    literal & sequence decoding (all modes incl. repeat/RLE/treeless),
    optimal-parse encoder output validity, hostile-input bounds.

- [x] **Phase 34 (`verify/phase-34-ppmd`)** — 2 substantial codecs (~3,330 LOC):
  `ppmd`, `ppmd8`.
  - *Routes:* Layered Dafny models + direct safety proofs.
  - *Properties:* Subbotin carryless range coder, context-tree byte-arena
    memory safety, SEE escapes, restart and cut-off model rebuild soundness,
    hostile-input bounds.

---

#### Track F — Concurrent caches, `_ts` twins & crash-safe disk storage (Phases 35–42)

- [x] **Phase 35 (`verify/phase-35-sequential-caches`)** — 3 packages (~1,800 LOC):
  `lru`, `lfu`, `tiny_lfu`.
  - *Routes:* Dafny + Gobra.
  - *Properties:* map contents + recency/eviction policy and veto soft cap
    (`lru`); exact Redis `LFULogIncr`/`LFUTimeElapsed` math incl. 65535-minute
    wrap (`lfu`); W-TinyLFU 4-bit Count-Min aging, strict frequency admission,
    1% window + SLRU weighted-size conservation (`tiny_lfu`).

- [x] **Phase 36 (`verify/phase-36-concurrent-cache-and-intern`)** — 2 inherently
  concurrent packages (~1,720 LOC): `cache`, `intern`.
  - *Routes:* TLA+/PlusCal protocol models + Gobra / Goose.
  - *Properties:* `cache` lock-free open-addressing reads, `entryLive`
    release/acquire visibility, lossless 64-slot MPSC read-buffer draining,
    single-flight coalescing & `ErrRecursiveLoad`, detached refresh, per-shard
    O(expired) queue monotonicity; `intern` read-lock/write-lock double-checked
    first-representative canonicalization.

- [x] **Phase 37 (`verify/phase-37-ts-linear-heaps-and-arrays`)** — 17 `_ts`
  packages: `stack_ts`, `stack_sll_ts`, `queue_ts`, `bag_ts`, `dqueue_ts`,
  `evicting_queue_ts`, `sll_ts`, `dll_ts`, `quicklist_ts`, `stream_ts`,
  `union_find_ts`, `heap_ts`, `heap_sort_ts`, `priority_queue_ts`,
  `multiway_pq_ts`, `min_max_pq_ts`, `index_pq_ts`.
  - *Routes:* TLA+ lock/snapshot protocols + Gobra `sync.RWMutex` wrapper proofs.
  - *Properties:* race freedom, linearizability, snapshot-iterator safety,
    write-lock discipline on mutating reads (`union_find_ts.Find`,
    `quicklist_ts`), `Lock`+`Nl*` compound contracts, absence of two-lock
    deadlocks.

- [x] **Phase 38 (`verify/phase-38-ts-trees-tries-and-ranges`)** — 15 `_ts`
  packages: `binary_tree_ts`, `avl_tree_ts`, `rb_tree_ts`, `interval_tree_ts`,
  `skip_list_ts`, `tree_set_ts`, `binary_search_st_ts`, `range_set_ts`,
  `range_map_ts`, `fenwick_tree_ts`, `segment_tree_ts`, `sparse_vector_ts`,
  `trie_ts`, `tst_ts`, `patricia_trie_ts`.
  - *Routes:* TLA+ + Gobra.
  - *Properties:* RWMutex ownership, `Lock`+`Nl*`, operand-snapshot single-lock
    discipline (no nested locks in `avl_tree_ts` set ops, `sparse_vector_ts`,
    `range_set_ts`), snapshot iterators.

- [x] **Phase 39 (`verify/phase-39-ts-hashes-guava-and-graphs`)** — 20 `_ts`
  packages (split into `verify/phase-39-b` if needed): `hash_tab_ts`,
  `hash_tab_bt_ts`, `hash_tab_dll_ts`, `hash_grow_ts`, `hash_set_ts`,
  `cuckoo_ts`, `cuckoo_grow15_ts`, `sharded_hash_ts`, `bimap_ts`,
  `linked_hash_map_ts`, `multiset_ts`, `multimap_ts`, `table_ts`, `graph_ts`,
  `digraph_ts`, `dijkstra_ts`, `mst_ts`, `bellman_ford_ts`,
  `floyd_warshall_ts`, `kd_tree_ts`.
  - *Routes:* TLA+ for `cuckoo_ts`/`cuckoo_grow15_ts` background resizer and
    `sharded_hash_ts` multi-key `LockKey` ordering + reverse-binary `SCAN`;
    Gobra for shared forward/inverse lock (`bimap_ts`), snapshot-then-traverse
    graphs, and single-lock live views.

- [x] **Phase 40 (`verify/phase-40-ts-caches-and-probabilistic`)** — 6 `_ts`
  packages: `lru_ts`, `lfu_ts`, `tiny_lfu_ts`, `bloom_ts`, `bloom_filter_ts`,
  `hyperloglog_ts`.
  - *Routes:* TLA+ + Gobra / Goose.
  - *Properties:* `lru_ts` write-lock on `Get`, `tiny_lfu_ts` striped bounded
    MPSC rings + generation-checked stale-event suppression, `bloom_filter_ts`
    single-lock merge snapshots, `hyperloglog_ts` atomic count cache.

- [x] **Phase 41 (`verify/phase-41-disk-indexes`)** — 3 disk-backed stores
  (~4,860 LOC; one sub-branch per store if needed): `lru_disk_ts`,
  `b_tree_disk_ts`, `hash_index_disk_ts`.
  - *Routes:* TLA+/PlusCal crash/recovery models + Goose/Perennial.
  - *Properties:* two-tier disk LRU demotion/eviction (`lru_disk_ts`); 4K-block
    B+ tree superblock, free list, WAL+CRC crash recovery, and clean-unpinned
    block discipline (`b_tree_disk_ts`); extendible hash directory doubling,
    overflow chains, and split `collect` deadlock freedom (`hash_index_disk_ts`).

- [x] **Phase 42 (`verify/phase-42-disk-database`)** — 1 composite crash-safe
  store (~960 LOC): `database_disk_ts`.
  - *Routes:* TLA+/PlusCal + Goose/Perennial.
  - *Properties:* multi-file `.rec` + `.eq` + `.ord` composition, fsync
    ordering (`.rec` before index stores; delete frees slot last), self-describing
    record-slot read repair, and cross-index crash recovery.

---

#### Track G — P0–P2 search, similarity, sketches, spatial & vector indexes (Phases 43–51)

These phases cover the feature releases tagged `v0.1.29` through `v0.1.31`.
They deliberately follow the original roadmap so completed phase numbering and
saved branches remain stable. Each package still needs its own proof manifest,
README *Formal Verification* section, differential connection to real Go, and
full phase gate before any box below is checked.

- [x] **Phase 43 (`verify/phase-43-lexical-string-and-ranking`)** — 4 packages:
  `aho_corasick`, `bm25`, `edit_distance`, `rank_fusion`.
  - *Routes:* Dafny + `go2lean` for pure algorithms; Gobra for immutable
    publication and slice ownership; reuse the existing substring specs.
  - *Properties:* Aho–Corasick trie/failure/terminal-link invariants, exact
    half-open offsets, all overlapping/nested/duplicate matches, deterministic
    output order, early termination, and chunk-stream equivalence to whole-text
    search (`aho_corasick`); BM25 posting frequencies, document lengths,
    collection statistics, exact formula evaluation, OR candidate completeness,
    stable bounded top-k, and per-term explanation sum (`bm25`); Levenshtein DP
    recurrence and rune/byte distinction (`edit_distance`); best-rank-only
    duplicate handling, weighted RRF arithmetic, and stable first-appearance
    ties (`rank_fusion`). Custom analyzer lawfulness and floating-point score
    rounding are explicit assumptions/layers.

- [x] **Phase 44 (`verify/phase-44-astar-and-exact-vector`)** — 2 packages:
  `astar`, `vector_search`.
  - *Routes:* Dafny for graph search and exact k-NN; Rocq/Flocq or an equivalent
    IEEE-754 layer for distances and `g+h` rounding/overflow claims.
  - *Properties:* nonnegative finite-edge validation, frontier order by `g+h`,
    stale-entry elimination, cheaper-route reopening, path reconstruction and
    exact path-cost relation, termination on finite reachable graphs, and
    optimality under admissible heuristics without assuming consistency
    (`astar`); dimension/error checks, exhaustive candidate scoring, stable
    distance ordering, and top-k completeness (`vector_search`). Prove Euclidean
    and cosine formulas separately, including zero-vector cosine rejection.
    Product quantization additionally covers configuration/dimension checks,
    deterministic first-centroid tie-breaking, one-byte cluster bounds, decoded
    shape/ownership, Lloyd means and empty-cluster replacement, and asymmetric
    distance equivalence to distance against the decoded vector.

- [x] **Phase 45 (`verify/phase-45-roaring`)** — 1 package: `roaring`.
  - *Routes:* Dafny bit-vector/set model plus Gobra for slice ownership.
  - *Properties:* strictly ordered high-16-bit chunks; sorted unique arrays;
    1,024-word bitsets; array/bitset conversion at 4,096; cached cardinality;
    inclusive rank and zero-based select; ordered iteration; exact intersection,
    union, difference, and xor; deep clone/freeze/thaw non-aliasing; nil/zero
    behavior. Run containers and the portable wire codec are not implemented and
    are not part of this phase's claim.

- [x] **Phase 46 (`verify/phase-46-metric-and-minhash-indexes`)** — 2 packages:
  `bk_tree`, `minhash`.
  - *Routes:* Gobra + Dafny for tree ownership/pruning and signature/LSH state;
    Lean/Rocq probability models for estimator and candidate-recall claims.
  - *Properties:* metric-law assumptions, distance-zero duplicate behavior,
    triangle-inequality pruning completeness, and distance/insertion result order
    (`bk_tree`); deterministic seeded minima, signature compatibility and
    immutability, defensive copies, explicit empty-set similarity, band hashing,
    add/replace/remove consistency, and stable candidate order (`minhash`).
    Separate deterministic band-membership correctness from probabilistic
    Jaccard accuracy, false-candidate, and false-negative bounds.

- [x] **Phase 47 (`verify/phase-47-cuckoo-filter`)** — 1 package:
  `cuckoo_filter`.
  - *Routes:* Dafny + Gobra; probabilistic FPP proof separately in Lean/Rocq.
  - *Properties:* two-candidate location relation, alternate-index involution,
    nonzero fingerprints, no false negatives after legal operation sequences,
    eight-duplicate bound, bounded 500-kick termination, and exact fingerprint
    multiset preservation when failed insertion rolls back every swap. Deletion
    of absent colliding keys is outside the legal-use theorem. FPP and occupancy
    guarantees require explicit hash-distribution assumptions.

- [x] **Phase 48 (`verify/phase-48-streaming-sketches`)** — 2 packages:
  `count_min`, `ddsketch`.
  - *Routes:* Dafny + `go2lean` for deterministic counters and maps; probability
    and IEEE-754 frameworks for statistical/error guarantees.
  - *Properties:* Count–Min row/column placement, min-estimator refinement,
    no-underestimate invariant, exact total, atomic cell/total overflow errors,
    compatible merge, and separate epsilon/delta error bound (`count_min`);
    logarithmic gamma mapping, positive/negative ordering, exact zero bucket,
    nearest-rank selection, bucket representative bounds, and atomic compatible
    merge (`ddsketch`). State the nonzero relative-error theorem separately from
    interpolated quantiles and ranks immediately around zero.

- [x] **Phase 49 (`verify/phase-49-r-tree`)** — 1 package: `r_tree`.
  - *Routes:* Gobra for recursive ownership + Dafny for geometry/split/query
    models; IEEE-754 analysis for coordinate arithmetic.
  - *Properties:* common leaf depth, non-root occupancy 6..16, root condensation,
    parent/child bounds agreement, quadratic split partition and entry
    preservation, exact-entry deletion, underflow-reinsertion entry/count/order
    preservation, and overlap-query completeness against a linear model.
    Touching-boundary semantics, invalid geometry, duplicate entries, custom
    equality, and potential O(n) queries/deletion are explicit contract parts.

- [x] **Phase 50 (`verify/phase-50-hnsw`)** — 1 package: `hnsw`.
  - *Routes:* Dafny for layered graph/search models; Gobra for mutable graph
    ownership; IEEE-754 and probability/recall evaluation as separate layers.
  - *Properties:* live node/ID bijection, vector copying, level/link slice bounds,
    M/2M degree caps, deterministic seeded level assignment, greedy-descent
    progress, visited-set membership and generation wrap, bounded best-first
    candidate retention, diversified neighbor selection, exact/filter result
    semantics, stable result order, compact-vector finiteness, atomic memory
    rejection, tombstone deletion/restart, and deep validated snapshot ownership.
    No exact approximate-search theorem is claimed: recall@k remains an empirical
    distribution/parameter property. Custom distances must be deterministic,
    total, nonnegative, and finite for valid vectors.

- [x] **Phase 51 (`verify/phase-51-new-ts-twins`)** — 3 `_ts` packages:
  `roaring_ts`, `cuckoo_filter_ts`, `r_tree_ts`.
  - *Routes:* TLA+ lock/snapshot protocols + Gobra `sync.RWMutex` wrappers.
  - *Properties:* underlying sequential invariants, race freedom,
    linearizability, snapshot-iterator isolation, `Lock`+`Nl*` ownership,
    write-lock mutation discipline, nil/zero behavior, and deadlock freedom.
    For `roaring_ts`, prove operand-at-a-time algebra snapshots avoid two-lock
    cycles and document that operands can represent different instants.

- [x] **Phase 52 (`verify/phase-52-analysis-search`)** — 2 packages: `analysis`,
  `search`, added after the Lucene M6 merge.
  - *Routes:* Dafny and Gobra for token arithmetic, Boolean/stable ordering,
    recovery and frame bounds; real-Go differential and race-detector tests for
    concrete pipelines, immutable snapshots, filtered vectors and durable files.
  - *Properties:* UTF-8 offsets and accumulated position gaps, shingle/ngram and
    synonym adjacency, defensive filter/vector copies, pure-negative Boolean
    rejection, exact phrase positions, stable score/ID ties, stale offset/key
    cursor rejection, committed-only WAL replay, checksum and truncated-frame
    handling, and exact filtered-vector results. Concrete filesystem atomicity,
    CRC32, UTF-8 tokenization, BM25/HNSW execution and Go runtime behavior remain
    in the real-Go trusted base.

### 7.6 Ongoing maintenance

Reserve **15–30% of the original proof effort per year** while the verified
code is actively changing. Any code change must rerun its proofs (enforced by
SHA-256 checks in `verification/manifests/manifest_test.go`). A failed proof
cannot be resolved by weakening the contract without reviewer approval. Pin
verifier releases in `verification/tools.versions` and schedule explicit upgrade
windows; do not mix proof migration with feature work.

**Verification cost is part of the gate.** A proof that is correct but needs
29s of solver time against a 30s limit fails whenever the host is busy, and
the failure looks like a broken proof. The Phase 6 gate run hit this twice and
both obligations were fixed at the root (§3.9–3.10 of
`verification/results/phase6-report.md`). Two obligations in Phase 4 files are
still close to the limit and are the next maintenance item:
`string_sort.dfy` (`MSDBucketsLoop` 24.2s, `MSDSortRange` 21.8s) and
`quick_sort.dfy` (`Sort3Way` 14.6s); every other file's slowest check is at
most 7.9s (the Phase 7 files at most 7.0s, and their heaviest — `Range` in
`binary_search_st.dfy` at 11s — was split during the phase). When a proof
times out, measure before touching the limit:
`dafny verify --solver-path <z3> --verification-time-limit 120 --log-format csv <file>`
and take the maximum `TestResult.Duration`. The fixes that worked were
structural — state loop invariants as single equalities rather than equations
over unions, split a long method where its own postconditions are proved, and
give a heavy tail its own small method. Adding hints inside a large context
made things slower. A deterministic `--resource-limit` in place of the
wall-clock limit is worth evaluating so that host load stops mattering.

**Bit-vectors need their own discipline** (Phase 8 report, §3.1). Under Dafny
`4.11.0` and Z3 `4.16.0` a *merge* — equating a function's result with a bit
expression — is the unit of cost, about 0.1s, and three merged at once are
exponential: make every bit-vector-valued function `{:opaque}`, bring facts
in only through lemmas, split the combining lemmas on every assertion with one
merge each, and do not split the lemmas that state a definition. Unroll a
bounded loop instead of inducting on its step count. Keep shift amounts
constant on 64-bit words (a variable amount ran to the limit where the same
law with a constant took 0.01s), carry values that are only compared as
naturals rather than bit-vectors, and remember that Dafny's `&`, `|`, `^`
bind *tighter* than `*`, `+` and shifts — the reverse of Go — so a Go
expression such as `y*k2^z*k0` must be parenthesised when copied. A verified
transliteration can still be the wrong one: write its differential test
first (Phase 8 report, §3.2).

**A go2lean wrapper is checked before it is searched.** A wrapper's spec is an
oracle written by hand, and a wrong oracle reports the library. From Phase 7
on, each new wrapper package carries a `TestSpecsHold` that compares each
oracle with the library on a small, exhaustive window before `make go2lean`
runs — the seven Phase 7 wrappers and the three Phase 8 wrappers do; the
twenty-one earlier ones do not (in Phase 7 it rejected four wrong oracles — a
span includes the gap; `Range.IsEmpty` is endpoint equality, not "holds no
integer"; `Equal` compares only the bounds present; and fragments are decided
by bounds, where closed beats open; in Phase 8 a `Modulo` oracle that compared
residues with Go's truncated `%`, and a harness that handed `SetBit` a buffer
it had already modified in place). And no wrapper function may share a helper with its spec
oracle: go2lean's mutation pass mutates the wrapper package, and a mutant of a
shared helper changes the function and its oracle alike, invisibly.

**Phase 8's open remainder.** The phase closed its gate with these left
outside the models; each is a candidate for a follow-up phase and none is
claimed:

- `bitmap`: the eight-byte word steps of `bitop.go`, `popcount`'s 64-bit
  words and `bitpos.go`'s word skipping (today tied to the byte- and bit-wise
  definitions by exhaustive differential tests), `ExecuteFieldOps` with its
  WRAP, SAT and FAIL policies, and the JSON code.
- `hashing`: `ConsistentHash` (it needs IEEE-754 division in the verifier),
  and the values of the five hash primitives, of which only termination and
  bounds are proved.
- `math_util`: `CheckedPow` and `SaturatingPow` (on the proved multiply),
  `Factorial` and `Binomial`, the rounding modes of `Divide`, `Log2`, `Log10`
  and `Sqrt`, `IsPowerOfTwo` and `Mean` (bitwise operators on integers, which
  Dafny `4.11.0` gives no laws for — a bit-vector model per width would), and
  `IsPrime` with the Miller–Rabin witness completeness check the plan names.
- go2lean: a model of `unsafe.Sizeof`, without which no generic function
  that computes its own bounds (`math_util` throughout) can be searched.

## 8. Sedgewick/algs4 audit found in this repository

The audit below distinguishes an actual defect or inconsistent documentation
from a narrower contract, robustness improvement, or performance rewrite. It
uses the repository's source/tests and the current upstream
[algs4 source](https://algs4.cs.princeton.edu/code/). The upstream code can
change, so links and access dates matter.

### 8.1 Confirmed defects or broken edge cases

| Package | Finding and Pluto behavior | Classification |
|---|---|---|
| `maxflow` | Upstream `FlowNetwork.edges()` retains an adjacency entry only when `e.to() != v`. A self-loop is stored twice in its own adjacency list and both copies fail that filter, so enumeration omits it. Pluto's result `Edges()` includes every edge. See [FlowNetwork.java](https://algs4.cs.princeton.edu/64maxflow/FlowNetwork.java.html) and `maxflow/README.adoc`. | Confirmed upstream enumeration defect; does not change the maximum-flow value because self-loops cannot augment an s–t flow. |
| `substring` | Upstream KMP allocates `dfa[R][0]` for an empty pattern and then indexes `pat.charAt(0)`. Pluto defines the empty pattern to match at zero. See [KMP.java](https://algs4.cs.princeton.edu/53substring/KMP.java.html). | Confirmed empty-input crash; empty-pattern semantics are a deliberate Pluto extension. |
| `substring` | Upstream `RabinKarp(char[], int)` unconditionally throws `UnsupportedOperationException`. Pluto exposes only the string/byte-oriented constructor. See [RabinKarp.java](https://algs4.cs.princeton.edu/53substring/RabinKarp.java.html). | Confirmed unimplemented upstream overload, not a defect in the string algorithm. |
| `lzw` | Upstream `expand()` indexes `st[codeword]` and dereferences `s.charAt(0)` without validating hostile or out-of-range codewords. Pluto reports malformed input as `nil`. See [LZW.java](https://algs4.cs.princeton.edu/55compression/LZW.java.html). | Confirmed malformed-input crash; valid-stream round trips are a separate property. |
| `huffman` | Upstream empty compression builds an empty `MinPQ` and then calls `delMin()`. Pluto maps empty input to empty output. Upstream recursive `readTrie()` also trusts the input shape; Pluto caps a byte alphabet's tree at 511 nodes. See [Huffman.java](https://algs4.cs.princeton.edu/55compression/Huffman.java.html). | Confirmed empty-input failure and malformed-input robustness gap. |
| `geometry` | Upstream Graham scan's inner loop calls `hull.peek()` without a base-vertex guard. Nearly collinear floating-point input can pop below the base and throw. Pluto stops at the base and documents that its result may then be approximate. See [GrahamScan.java](https://raw.githubusercontent.com/kevin-wayne/algs4/master/src/main/java/edu/princeton/cs/algs4/GrahamScan.java). | Confirmed robustness gap by code inspection; the local test pins no panic, not mathematical hull correctness for noisy floats. |

### 8.2 Documentation mismatch and deliberate contract changes

These should not be reported as algorithmic correctness bugs:

- **`assignment_problem`:** the current upstream Javadoc says edge weights are
  non-negative, while the implementation shifts by `minWeight` and therefore
  supports negative finite weights. Pluto supports and tests negative weights.
  This is an upstream documentation inconsistency. Pluto also replaces the
  per-round residual graph and general graph Dijkstra with a dense matrix scan;
  the local benchmark reports 2.6–2.9× less time and about 1300× less memory at
  `n=200` for that Go comparison. See
  [AssignmentProblem.java](https://algs4.cs.princeton.edu/65reductions/AssignmentProblem.java.html).
- **`fft`:** upstream linear convolution requires equal power-of-two input
  lengths and returns a padded result. Pluto accepts arbitrary lengths, chooses
  sufficient padding, and trims to `len(x)+len(y)-1`. This is a generalized
  contract, not evidence that upstream convolution is wrong for its documented
  inputs.
- **`quick_sort`:** Pluto replaces the reference's public pre-shuffle with
  median-of-three, insertion cutoff, and recurse-smaller/iterate-larger. These
  are deterministic robustness changes. The repository explicitly found no
  correctness bug in `Quick3way` partitioning.
- **`merge_sort` and `shell_sort`:** changes are established `MergeX`
  optimizations, allocation/copy choices, and equivalent loop forms, not defect
  fixes.
- **`multiway_merge`:** Pluto uses `Change` rather than delete-plus-insert and
  adds stream ID as a tie-break for stability. Upstream `Multiway.java` still
  produces sorted output; stability and constant-factor work are the changes.
- **`string_sort`:** byte-wise ordering covers arbitrary Go strings, with
  deterministic pivot/stack improvements. These are representation and
  robustness differences.
- **`bag`:** insertion-order iteration differs from `LinkedBag`'s prepend order
  but agrees with the bag abstraction and `ResizingArrayBag`.
- **`trie`/`tst` and `patricia_trie`:** deletion/pruning, nil/zero behavior,
  byte strings, generic values, and iterators are Pluto API extensions.
- **`kd_tree`:** arbitrary coordinates, derived rectangles, and `NearestK` are
  extensions or representation changes; no reference defect was established.
- **`geometry.FarthestPair`:** Pluto checks additional parallel-edge tie pairs
  and tests against brute force. The present evidence justifies calling this a
  robustness difference. It should not be promoted to a confirmed upstream
  defect without a saved Java counterexample.

### 8.3 A correction to an older local Rabin–Karp note

The older local note described upstream Rabin–Karp as unverified Monte Carlo.
The current booksite and GitHub source call `check(txt, offset)` on every hash
hit and identify the implementation as Las Vegas. The current upstream code and
Pluto therefore both prevent a hash collision from becoming a false positive.
The remaining differences are Pluto's fixed `2^31-1` prime, deterministic
output, raw-byte strings, `-1` miss result, and empty-pattern handling.

### 8.4 Guava reference harness and documented contract differences

The newer Guava-inspired packages are checked by `internal/guava_compare`, an
opt-in differential and benchmark harness pinned to Guava commit
`36e3995499d6c3b74b1207d362fa9e19915d2589` (`make guava-bench`; normal
`go test ./...` reads only committed golden files). As with algs4, deliberate
contract differences are separated from defects and documented in
`docs/packages/*.md` and `internal/guava_compare/README.md`:

- **`table.ArrayTable`:** Pluto supports cell removal via a parallel `present`
  bitmap, whereas Guava's `ArrayTable` does not support removal (`set(null)`
  is used in matched traces).
- **`math_util.Log10`:** Pluto's `halfPowersOf10[18]` differs by 1 from Guava's
  table entry because Pluto compares `value > T(f)` directly instead of Guava's
  comparison convention; both are checked against `math/big` exact arithmetic.
- **`stats` quantiles:** Pluto uses deterministic introselect with a
  median-of-five fallback (sub-quadratic worst case, not linear BFPRT) and
  bit-identical NaN/±Inf handling pinned against both Guava goldens and the
  pre-optimization reference implementation.
- **`cache`:** Pluto uses lock-free open-addressing reads and a lossless
  64-slot MPSC read buffer per shard, while matching Guava's shard sizing
  (`shards*20`), per-shard LRU/weight bounds, and expiration/eviction counter
  semantics.
- **`srcpos`/`regex_ast`/`nfa`/`dfa`:** extracted from `github.com/pschlump/lexie`
  rather than algs4 or Guava; cross-checked by NFA-vs-DFA differential tests in
  `examples/grep`.

## 9. Boxing, interface dispatch, and performance evidence

### 9.1 Direct repository evidence

Git commit **`4b0e608` (“Move away from interfaces”)** added a now-removed
`bench_compare` module specifically to measure interface boxing/unboxing on a
binary tree. It compared three implementations on identical deterministic
workloads:

1. the old interface-based tree, whose struct element was converted to a
   `Comparable` interface and recovered with a type assertion;
2. the same struct shape with a plain typed comparison function; and
3. plain string keys using built-in ordering.

The benchmark covered build/insert, successful search, delete-all, and full
iteration at 1,000 and 10,000 elements. Its design explains why the ordering
workloads are the interesting ones: interface conversion and dispatch occur per
comparison, while iteration is a control with no comparisons. The struct with a
string field was selected because its interface conversion requires storage
beyond a single interface data word and can allocate per comparison.

The benchmark was deleted in commit `1c892cd` when stale “sibling library”
references were removed. **No benchmark result file from that binary-tree
experiment is present in Git history**, so this document records the verified
experimental design without inventing a speedup or allocation count. Rebuild a
current standalone benchmark before publishing numerical claims for that
historical comparison.

For the newer Guava-inspired packages, however, matched Go (`testing.B`) and
Java (JMH) benchmark suites **are** committed under `docs/benchmarks/` (driven
by `internal/guava_compare` at pinned Guava commit
`36e3995499d6c3b74b1207d362fa9e19915d2589`), alongside `docs/nfa-vs-dfa.md`
for the automata pipeline.

The current generic design is documented in the root README: ordered structures
use built-in `<`/`>` for `cmp.Ordered` or a typed `func(a, b T) int`; elements
are stored and returned by value. Several newer packages (`linked_hash_map`,
`intern`, `immutable`, `generic_graph`, and `table.ArrayTable`) also wrap a
built-in Go `map[K]...` inside typed closures for natural constructors so
comparable keys get native map performance without boxing. One documented
exception exists for API compatibility: `evicting_queue.Queue.Equal` currently
compares elements via `any(x) != any(y)` (which boxes elements and panics on
non-comparable dynamic types; see `docs/packages/evicting_queue.md`). The most
directly affected operations remain comparison-heavy tree
insertion/search/deletion, heap sifts, priority queues, and sorting; iteration
alone does not exercise comparator boxing.

### 9.2 Java/algs4 cases where the same issue arises

- `Quick3way.sort(Comparable[])` and the other object-based sorting APIs compare
  through `Comparable`. Primitive values must first be represented by wrapper
  objects such as `Integer[]`; they cannot be stored directly in that array.
- `BinarySearchST<Key extends Comparable<Key>, Value>` stores `Comparable[]` and
  `Object[]`. Primitive numeric keys/values require wrappers and interface
  dispatch; Pluto stores typed key/value slices.
- `LZW` uses `TST<Integer>`, so codeword values are wrapper objects in Java;
  Pluto uses `Tst[int]`.
- `SymbolGraph` uses `ST<String,Integer>` for vertex indices; Java's index
  values are boxed. Pluto uses its native map/index representation.
- Heaps and indexed priority queues similarly compare object references through
  `Comparable`, while Pluto's ordered constructors use typed operators or a
  typed comparator.

These observations establish the mechanism and the affected operations, not a
universal claim that every Go implementation is faster. JIT optimizations,
escape analysis, wrapper caches, element size, comparator cost, allocations for
nodes, and workload shape matter. Go generic values can also allocate when
captured or converted elsewhere. Performance claims require matched benchmarks;
they are not properties that a correctness proof establishes.

## 10. Per-package reference-difference documentation

The package READMEs and the committed per-package implementation notes under
`docs/packages/` are the canonical locations for these details. Existing README
sections already cover `quick_sort`, `merge_sort`, `shell_sort`,
`multiway_merge`, `string_sort`, `substring`, `lzw`, `huffman`, `fft`,
`geometry`, `maxflow`, `kd_tree`, and `interval_tree`; `docs/packages/*.md`
documents invariants, test oracles, lock discipline (`docs/packages/twins.md`),
and reference differences for every package, including the Guava-inspired
families (`internal/guava_compare` and `docs/benchmarks/`) and the
`srcpos`/`regex_ast`/`nfa`/`dfa` pipeline (`docs/packages/nfa_dfa.md`). This
audit adds or corrects the binary-tree boxing history, Rabin–Karp's current
upstream status, the assignment-problem summary, the binary-search symbol-table
comparison, and the Guava-harness contract summary.

Future ports should use a consistent README section named **“Deviations from
the algs4 reference”** (or **“Deviations from the Guava reference”** where
applicable) and label each item as one of:

- confirmed reference defect;
- malformed-input hardening;
- API/semantic extension;
- representation or performance change; or
- numerical robustness change.

Every claimed defect should link the exact upstream file and a local regression
test or saved counterexample. If upstream later fixes the issue, retain the
historical note with versions/dates instead of silently rewriting history.

## 11. Sources and further reading

- [Kani documentation](https://model-checking.github.io/kani/)
- [go2lean repository and proof/search distinction](https://github.com/fooexec/go2lean)
- [go2lean limitations](https://github.com/fooexec/go2lean/blob/main/docs/limitations.md)
- [Gobra repository](https://github.com/viperproject/gobra)
- [Gobra tutorial](https://github.com/viperproject/gobra/blob/master/docs/tutorial.md)
- [Gobra paper](https://arxiv.org/abs/2105.13840)
- [Goose repository](https://github.com/goose-lang/goose)
- [Perennial](https://www.chajed.io/perennial/)
- [Dafny reference manual](https://dafny.org/latest/DafnyRef/DafnyRef)
- [algs4 source index](https://algs4.cs.princeton.edu/code/)
- Local per-package notes and lock discipline: `docs/packages/README.md`,
  `docs/packages/twins.md`, `docs/packages/nfa_dfa.md`, and `docs/nfa-vs-dfa.md`.
- Local Guava differential/benchmark harness: `internal/guava_compare/README.md`
  and `docs/benchmarks/`.
- Local historical benchmark: `git show 4b0e608:bench_compare/README.adoc` and
  `git show 4b0e608:bench_compare/bench_test.go`.

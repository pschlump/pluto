# AGENTS.md

This file provides guidance to coding agents working in this repository. It incorporates the project guidance in `CLAUDE.md` and defines the required formal-verification workflow.

## Project

pluto is a pure Go library of classic data structures that use type parameters throughout and avoid interface-based constraints, so element data is never boxed into an interface and never unboxed with a type assertion. 

No binaries or servers — except the demo programs under `examples/` (e.g. `examples/grep`, built on `regex_ast`/`nfa`/`dfa`) — every structure lives in its own subdirectory as its own package (e.g. `binary_tree/`). Module `github.com/pschlump/pluto`, go 1.27.0, **zero external dependencies** (stdlib only, including tests). Run `go mod tidy` after edits; a go.sum should not appear at the root.

## Commands

From the repo root:

- `make build` — `go build ./...`
- `make test` — `go test ./... -count=1`
- `make vet` / `make race` / `make cover` / `make bench` (bench uses `-run='^$' -bench=. -benchmem`)
- `make lint` — golangci-lint
- Single test: `go test ./binary_tree/ -run '^TestTreeDeleteChildShapes$' -count=1`
- `gofmt -l .` must print nothing

Each package also has a trivial `Makefile` (`all` → `go build`, `test` → `go test`) for use from inside the package directory.

## Design contract — applies to every package

This is the reason the project exists; keep it intact when adding packages:

- **Ordering never goes through an interface method.** Ordered structures get two constructors: `NewX[T cmp.Ordered]()` (ordering by the key type's built-in `<`/`>` operators, via the exported `Compare[T]` helper) and `NewXFunc[T any](fx func(a, b T) int)` for arbitrary types ordered by a caller-supplied function. The struct stores that one comparison function. **Equality-based structures** (dll, sll, …) work the same way: `NewX[T comparable]()` (equality by the builtin `==` operator) and `NewXFunc[T any](fx func(a, b T) bool)`.
- **Elements are stored and returned by value** (`T`, not `*T`). Find-style operations return `(T, bool)` instead of nil-able pointers.
- **Walk callbacks take no `interface{}` userData** — callers capture state in a closure (Go methods cannot add type parameters, so closures are the fully generic replacement; see `ApplyFunction`).
- **Constraint-free containers** (`queue`, `queue_dll`, `bag`, `stack`, `stack_ts`, `stack_sll_ts`, `dqueue`, `dqueue_ts`, and any structure with no ordering and no equality) need no constructors at all: their zero values are fully usable including Push. Their panic surface is just the nil-receiver write (e.g. `Push`/`Enqueue` on a nil `*Queue`). The string-keyed tries (`trie`, `trie_ts`, `tst`, `tst_ts`) are likewise constructor-free — ordering is inherent in the key bytes, so there is no comparison function to store — and `stream`/`stream_ts` are constructor-free the same way: the entry ordering is inherent in the ID type (`CompareID`). `hyperloglog`/`hyperloglog_ts` are constructor-free too — the element hash is a fixed internal xxHash64, so there is no comparison, equality or hash function to store.
- **A nil container and the zero value behave as an empty container** for every operation that has a sane answer (searches return not-found, deletes return false, walks and iterators visit nothing). **Panic only where no sane answer exists** — for `binary_tree` that is exactly: `NewBinaryTreeFunc(nil)` (caught at construction), and `Insert` on a nil tree or on a zero-value tree (no comparison function). Each panic message names the method and the fix. These are documented and tested contracts — preserve them, including the panic-message checks in `TestTreeNilPanics` and the tolerant-semantics checks in `TestTreeNilTolerated`/`TestZeroValueTree`.
- `binary_tree` is unbalanced; `avl_tree` and `rb_tree` are the self-balancing variants; `splay_tree` is the self-adjusting (amortized) variant; `b_tree` is the multiway variant; `skip_list` is the probabilistic ordered alternative; `heap` is the min-heap (max-heap via a reversed comparator); `binomial_queue` is the mergeable priority queue; `fib_heap` is the indexed Fibonacci priority queue with amortized O(1) decrease-key (no `_ts` twin — the binomial_queue precedent; see docs/packages/fib_heap.md); `multiway_pq` is the d-ary heap — `heap`'s exact API with the branching factor d fixed at construction (no `_ts` twin yet; see docs/packages/multiway_pq.md). None are safe for concurrent use (see the `_ts` twins); say so in package docs.
- **Thread-safe `_ts` twins**: most single-threaded packages have a `_ts` twin with the identical public API behind a `sync.RWMutex` — when you change one package, change its twin. Run `make race` after touching any `_ts` package. The full twin mapping, the lock-discipline rules (snapshot iterators vs live walks, the real `Lock`/`Unlock` + `Nl*` surface in the hash-family twins, lock-free internals), and every documented no-twin exception live in docs/packages/twins.md.

When adding a package or changing an API contract, update that package's `README.adoc` (complexity table, usage, panics, and concurrency sections), the root `README.adoc` package table, and `docs/packages/<name>.md` (create it for a new package — see *Package notes* below).

## Package notes

The detailed per-package implementation notes — structure, invariants, panic contracts, algorithm-specific traps, test-oracle expectations, benchmark reality — live in `docs/packages/<name>.md`, one file per package (a file often covers the package and its `_ts` twin together). They are committed project documentation with the same authority as this file. **Read a package's notes file before changing the package, and update the file in the same change** — these are the successor of this file's former inline notes sections. `docs/packages/twins.md` holds the full `_ts` twin mapping and lock-discipline rules; `docs/packages/README.md` the one-paragraph convention.

Index — the hook is the thing most likely to bite; the file has the rest:

- **binary_tree** — unbalanced BST; panic contract exactly 2 (`NewBinaryTreeFunc(nil)`, `Insert` on nil/zero-value); iterators are a slice stack in `iter.go`.
- **avl_tree** — height-cached AVL (`Depth` O(1)); `Insert` returns bool; set ops snapshot operands and adopt an operand's comparator; `validateAVLNode` after structural changes.
- **interval_tree** — closed-interval RB tree with the `maxHi` augmentation (the `fixMax` protocol is the delicate part); real `Lock`/`Unlock` + `Nl*` for check-overlap-then-book; 4 panics including `Hi < Lo`.
- **rb_tree** — CLRS fixups with parent pointers; O(1)-space successor iterators; `checkInvariants` = all five red-black properties.
- **splay_tree** — top-down splay, every access mutates; sorted-input depth-n chain is LEGAL (don't "fix"); no twin.
- **b_tree** — bottom-up split (odd orders need it), order ≥ 3; `checkBTreeInvariants` after structural changes.
- **b_tree_disk_ts** — disk B+ store: superblock, free list, journal + CRC recovery, LRU soft cap, flusher goroutine; never reference a clean unpinned block across a child `cacheGet`.
- **hash_index_disk_ts** — disk equality index: extendible hash (frozen xxHash64, NO Compare/Hash — injective EncodeKey is the whole contract); `p` before doubling, eviction re-fetch-by-number, allSame/maxDepth overflow chains, high-water directory; `collect` is split lock/noLock (`UnmarshalJSON` holds the lock — calling `collect` under it self-deadlocks).
- **database_disk_ts** — record DB composing both disk stores (.rec slots + .eq hash + .ord tree); slots are self-describing (both key encodings → O(1) cross-index deletes, read repair); no cross-file commit — Sync = recs fsync BEFORE index stores, deletes free the slot LAST; `writeHeaderLocked` must rewrite the index NAMES.
- **skip_list** — span-annotated (Redis `zskiplist`): `Rank`/`AtIndex`/`Ceil`/`Floor`/`Range`/`DeleteByRank` family; global RNG — never assert tower heights.
- **binary_search_st** — the array ST (algs4 §3.1): first `[K, V]` package, map verbs (`Put`/`Get`) + skip_list riders; `Put` O(n) shift is the honest cost; `binary_search_st_ts` is a wrapper twin (tree_set_ts pattern — snapshot iterators, DeleteFunc atomic rebuild).
- **tree_set** — the sorted-set facade over avl_tree (thin delegation: algebra, relations, riders `Floor`/`Ceil`/`Index`/`Range`; `tree_set_ts` is a wrapper twin — kd_tree_ts pattern).
- **stream** — Redis stream semantics over skip-list storage + one group-wide PEL; concurrent appends MUST use the AutoSeq form; delete/trim never touch PELs.
- **hyperloglog** — frozen xxHash64 + Ertl estimator, atomic count cache shared with the twin; merge-of-partition is bit-identical; accuracy floor ≈0.55% relative below 2.5m.
- **bloom** — frozen Murmur2 + SuperFastHash pair pinned by C-compiled vectors (the 2016 Go port's odd-byte bug — do not reuse its test vectors); Kirsch–Mitzenmacher probes make false negatives structurally impossible.
- **lfu** — exact Redis `LFULogIncr`/`LFUTimeElapsed` math including the 65535-minute wrap quirk; decay is recomputed from elapsed time, never accumulated.
- **dll** — error-based API (not panics); `Search` returns a live element handle; walk callbacks return true-to-stop; JSON replaces contents and keeps `eq`.
- **sll** — lean sibling of dll; `DeleteFound` is an O(n) value re-search; fixed error precedence.
- **queue** — slice with a moving window; `Pop` zeroes the slot and nils the slice on drain; stable-memory callers → `queue_dll`.
- **queue_dll** — self-contained list queue (no equality function — a queue never compares); iterators walk the LIVE list; no twin — shared-FIFO callers → `dqueue_ts`.
- **bag** — add-only with tail insertion → insertion-order iteration (deliberately NOT algs4 LinkedBag's reverse).
- **stack** — `All` numbers from the TOP down; `stack_sll_ts` is the stable-O(1)-memory variant; ts twins snapshot.
- **dqueue** — self-contained deque; plain walks the live list, the ts twin snapshots.
- **quicklist** — segmented deque; `maybeMerge` CASCADES; compression costs O(S) per mutating op; ts write-locks `At`/`Set`/iterators (they can materialize).
- **hash_tab** — fixed-size chains; per-table RANDOM maphash seed → bucket order nondeterministic; tests use FNV when placement matters.
- **hash_tab_ts** — the chained-table twin: real `Lock`/`Unlock` + `Nl*`, snapshot `All`/`Values`.
- **hash_tab_bt** — binary_tree buckets: cmp + hash must agree; in-bucket ascending order.
- **hash_tab_dll** — dll buckets; `Search` returns a live handle → O(1) `DeleteFound`; race-free compound is `Lock` + `NlSearch` + `NlDeleteFound`; generation-stamped `Scan`.
- **hash_grow** — open addressing; a hash of exactly 0 remapped to 1; full-table insert forces growth; generation-stamped `Scan`.
- **cuckoo** — four shift-derived slots (sizes powers of two only); kick chains roll back on failure; ts twin = background resizer (`waitQuiescent` in tests).
- **sharded_hash_ts** — striped, NO plain twin; Fibonacci-hash routing; Redis reverse-binary scan cursor (the SCAN contract is why internals are chains, not open addressing); multi-key `LockKey` ordering rule; `KeyMutex` is the allocation-free lock/Nl* hot path.
- **hash_set** — the hash-set facade over hash_grow (stores its own eq+hash so Clone and operand adoption work; algebra + relations; String sorts the formatted strings; `hash_set_ts` is a wrapper twin — kd_tree_ts pattern).
- **heap** — indexed ops report `false`, never panic; `All` is internal breadth-first order NOT sorted; ts twin has real `Lock`/`Unlock` + `Nl*`.
- **priority_queue** — composes heap, keeps its OWN comparator copy so `All` is genuinely sorted.
- **heap_sort** — composes heap; `InsertArray` = `AppendHeap` + bottom-up `Heapify`; ts multi-step ops hold the write lock atomically (`NlAppendHeap`/`NlHeapify`).
- **binomial_queue** — forest, `Merge` = binary addition with tree-linking carry; zero-value receiver adopts an operand's comparator; no twin.
- **cache** — Guava-style loading cache, sharded (default 16, Guava's shards×20 rule for small bounds; LRU/eviction/expiry per shard); expiration drains time-ordered queues — NEVER a whole-table scan (it was 83% of CPU); every timestamp is taken under the shard lock or the queues unsort; hits are LOCK-FREE: table is a hint, entry `state==entryLive` is the truth (retry everything else locked); entries immutable once live (refresh = replacement entry); read buffer is LOSSLESS (full → lock) and drained before every locked op; no atomic pointer stores in the ring (write-barrier call).
- **lru** — veto callback runs UNDER the write lock (never call back into the cache); soft cap when everything is vetoed; ts `Get` takes the WRITE lock.
- **tiny_lfu** — Caffeine W-TinyLFU port: aging 4-bit Count-Min sketch, strict frequency admission (ties reject), 1% window + SLRU main; weighted sizes conserved; ts uses sharded_hash_ts + striped bounded MPSC rings + on-demand batched maintenance, with exact stats and generation-checked stale-event suppression.
- **lru_disk_ts** — two-tier disk LRU: mem tier (`WithMemCapacity`, default 0 = off/nil) is a subset of the disk index; a mem hit still bumps `inner` (true global recency); demotion keeps the file, only disk eviction deletes; `PopOldest` decodes BEFORE the remove; no plain twin (b_tree_disk_ts precedent).
- **geo** — Redis-geohash bit-compatibility pinned by C + live-Redis oracles; FMA/fused-vs-unfused contracts are load-bearing; ranges are conservative-complete — never fewer results than Redis.
- **bitmap** — Redis bit family over `[]byte`; nil vs empty-non-nil mean different things; `BitPos`'s `endGiven bool` is load-bearing; writes are `append()`-shaped.
- **crc** — table-driven, bit-identical to stdlib; ECMA yields the CRC-64/XZ check value by stdlib's init/xorout convention (documented, don't "fix").
- **g_lib** — pure generic utilities; `Number` constraint lists exact types only (defined types do NOT satisfy it); `Point2D`/`RectHV` live here — with the planar predicates (`CCW`/`Area2`/`CompareXY`/`CompareYX`/`PolarOrder`) whose products are pinned UNFUSED via `math.FMA(x, y, 0)` (the geo FMA contract; Go's permitted contraction otherwise makes `CCW(a, b, b)` return the multiply's rounding error — observed on arm64).
- **geometry** — §9 query objects over `g_lib.Point2D` (NOT the `geo` Redis-geohash package): GrahamScan (STABLE polar sort is load-bearing for all-collinear; pop loop guards the base vertex — algs4 throws there), ClosestPair (faithful algs4 recursion, per-node strip allocs are the algs4 shape), FarthestPair (calipers + parallel-edge tie pairs); NaN-at-construction is the only panic; integer coords exact, Jarvis + brute-force oracles; no twin.
- **fft** — §9 FFT.java as stateless functions over `[]complex128` (geo precedent, no twin); radix-2 recursion keeps the reference's scratch-buffer refilling (safe only because the n==1 base case returns a fresh slice); `Convolve` deviates BY CONTRACT — any lengths, padded to smallest power of 2 ≥ n₁+n₂−1, trimmed to n₁+n₂−1 (algs4 demands equal power-of-2 lengths and returns padded output); the linear-convolution TEST oracle's inner loop must start at max(0, t−n₂+1) — a for-clause conjunction silently zero-tails it.
- **gauss** — §9.5 elimination query objects over [][]float64 (no twin); pivot ≤1e-8 ⇒ skip ⇒ free var reported 0; Gauss is RECTANGULAR with back substitution, Jordan square with the identity block feeding `Dual` (Farkas certificate — which y the row swaps pick is pivot-order-dependent, verify generically); NaN/±Inf rejected at the position (Abs-based pivoting passes NaN); the reference corner is UNDERDETERMINED-ONLY (m<n: columns m..n−1 never pivot, stay 0 — [[0,5]]·x=10 reports infeasible; square systems are sound, [[0,5],[0,3]] solves fine).
- **union_find** — non-generic, elements ARE the indices; ts twin's `Find`/`Connected` take the WRITE lock (path halving mutates).
- **index_pq** — self-contained, not composed on heap (the `qp` map must live inside swim/sink); `Insert` replaces a present key's value.
- **fib_heap** — amortized O(1) decrease-key is real, but constants lose to the binary heap at practical sizes (documented); ties poison mirror oracles — model tests need wide value ranges; no twin.
- **multiway_pq** — d-ary heap with heap's full surface; benchmarks must target worst-case sift paths (leaf fixes, root sinks — a random slot is a leaf); `multiway_pq_ts` is the heap_ts-discipline twin (the plain Heapify recurses through its PUBLIC method — the twin must recurse through the private one).
- **stable_pq** — ties pop FIFO via a monotonic stamp that survives `Truncate`; test models must compare numeric seq, never string tags; no twin (documented).
- **graph** — §4.1–4.2 query objects in the SAME package; `EulerianCycle`/`EulerianPath` walk a shared-edge view (one object per AddEdge in two slots, `selfLoops%2` pairing); ts twin snapshots adjacency and traverses lock-free on the snapshot.
- **symbol_graph** — string names ↔ indices over graph/digraph, frozen at construction (field 0 of a line connects to the other fields only); no twin (gauss precedent).
- **dijkstra** — ALL weights validated upfront (panic names the offending edge); PQ is `index_pq` (decrease-key = `Change`); `Adj` returns the live internal slice.
- **digraph** — O(1) `InDegree` via maintained `indeg`; `Topological`/`KosarajuSCC`/`TarjanSCC`/`GabowSCC`/`TransitiveClosure`/`DirectedEulerianCycle`/`DirectedEulerianPath`; source-less queries tolerate nil graphs (NewCC precedent); the three SCCs assign ids in different orders — compare canonicalized partitions, never raw ids; Eulerian's E+1 length check subsumes the connectivity test.
- **mst** — four algorithms, one surface; Kruskal filters `e.Other(v) >= v` (NOT `V <= W` — edges are stored un-normalized); Borůvka batch-unions AFTER the scan and skips reciprocal picks via `Union`'s false.
- **bellman_ford** — negative cycle reachable → `DistTo`/`PathTo` PANIC (algs4 semantics); `HasNegativeCycle`/`NegativeCycle` are the inspection API; `AcyclicSP`/`AcyclicLP` included.
- **floyd_warshall** — all-pairs SP, negatives legal; negative cycles detected ANYWHERE (bellman_ford only sees source-reachable ones); early-return freezes the V×V matrices and NegativeCycle walks the frozen predecessor row (stamped walk — rho tail skipped); `edgeTo` "nil" is dist==+Inf, never a zero-value copy (w==i never updates); finite-weights-only panic (NaN/±Inf rejected); `floyd_warshall_ts` is the query-object twin over dijkstra_ts.
- **trie** — constructor-free (byte order inherent); R=256 array nodes (2 KiB/node — memory callers → tst); empty key stored at the root.
- **tst** — one byte per node; the EMPTY KEY is rejected; rebuild keys via `string([]byte{x.c})` — `string(x.c)` corrupts non-ASCII.
- **patricia_trie** — crit-bit form; order-preserving prefix-free bit encoding; `KeysThatMatch` is the exact Redis glob (`stringmatchlen`) port.
- **suffix_array** — prefix-doubling + Kasai LCP; immutable after construction → no twin, concurrent reads safe; NO panics at all.
- **fenwick_tree** — 1-based internal array; out-of-range reads report zero/false, never panic.
- **quick_sort** — Dutch 3-way + median-of-3 + insertion cutoff + recurse-smaller-side (a library cannot pre-shuffle); NOT stable.
- **merge_sort** — THE stable sort: take-left-on-tie in three places; `Inversions` returns int64 and sorts a private copy.
- **multiway_merge** — STABLE k-way merge of sorted slices on index_pq (Peek+Change decrease-key); the value+stream wrapper tie-break is load-bearing (index_pq has no index tie-break); n==0 early return dodges NewIndexPQFunc's n<1 panic; no twin.
- **shell_sort** — 3x+1 gaps in hoisted-value gapped-insertion form; fully iterative — no adversarial input shape.
- **string_sort** — LSD/MSD/Quick3string; byte-wise order == Go's native string `<` so `slices.Sort` is the exact oracle; LSD's 2 panics (`w < 0`, key shorter than w).
- **kd_tree** — wrapper twin; subtree rectangles derived during descent, not stored; tests compare DISTANCE SEQUENCES (tie identities unspecified); `PointSet` is the oracle, deliberately untwinned.
- **substring** — KMP / BoyerMoore / RabinKarp query objects (RabinKarp is Las Vegas — verifies every hit); `-1` on miss; no panics.
- **huffman** — deterministic blobs ((freq, seq) tie-break — recompress reproduces byte for byte); single-symbol empty codeword and the count-inflation bomb are documented-and-legal; `readTrie` caps 511 nodes.
- **deflate** — RFC 1951 DEFLATE (the gzip/zip/`.tar.gz` codec): hash-chain LZ77 + lazy matching, canonical Huffman via pluto/heap, per-block stored/fixed/dynamic cost choice; `Expand` returns (bytes, consumed) so containers find their trailers; stdlib flate interop both directions is the test oracle; the fixed distance tree is legitimately incomplete (buildFixedTree skips validation); no twin.
- **gzip** — RFC 1952 over deflate+crc: minimal-header Compress, tolerant multi-member Expand (FEXTRA/FNAME/FCOMMENT/FHCRC parsed, FHCRC+trailer verified); CLI goldens + stdlib interop both directions; tar round-trip demo is the reason this exists.
- **zlib** — RFC 1950 over deflate: `78 9c` header (FDICT is FLG bit 5 — 0x20 is NOT FLEVEL), 4-byte big-endian Adler-32 trailer (ONE word, not two); stdlib interop both directions; no twin.
- **compress_z** — UNIX compress `.Z`/`.tar.Z` (zopen.c LZW, LSB-first — NOT pluto/lzw's wire format): 8-code groups with group-boundary realign (only CLEAR observably pads), growth checked after write BEFORE add, overshoot at -b9..11 only (width passes maxbits — why BSD tools reject their own narrow output), CLEAR resets free/width/oldcode and the next code adds nothing, encoder never emits CLEAR (inputs <10000 bytes have none anyway), empty input = 3-byte header (CLI writes 0 bytes); CLI goldens decoded AND re-encoded byte-identical; one panic (maxBits outside 9..16); no twin.
- **bzip2** — BWT+MTF+RLE+multi-table Huffman (`.bz2`/`.tar.bz2`): MSB-first stream (no bit reversal, opposite of deflate), prefix codes are plain DEFLATE-canonical emitted MSB-first, length deltas carry a terminator bit for EVERY symbol incl. symbol 0, RLE1 chunks at 259, RUNA/RUNB bijective base-2 zero runs, two identical tables + zero selectors is the smallest legal shape, equal rotations tie-break by start position (what the reference inverse BWT reconstructs), zero-freq symbols get weight 1 (whole alphabet is coded); encoder never matches CLI bytes (its fallback sort + multi-table optimizer) but ratios land within ~5% and stdlib + bzip2(1) both verify our streams; Expand is FASTER than stdlib's (~53 vs ~36 MB/s); one panic (level outside 1..9); no twin.
- **lz4** — LZ4 frame format v1.6.5 (`.lz4`/`.tar.lz4`): the header checksum EXCLUDES the magic (HC = XXH32(FLG+BD[+C.Size][+dictID])>>8) and is MANDATORY (no flag bit — FLG bit 1 is reserved, bit 0 is dictID); a sequence's offset comes BEFORE its extra match-length bytes (a matchLen ≥ 19 encoder that writes extras first is self-consistent and wrong); block checksums cover the STORED bytes, not the decoded output; overlap copy = the RLE (offset-1 match); we write 4 MB blocks (BD 0x70), the CLI writes 64 KB (BD 0x40) — both legal; linked blocks and dictID frames rejected on decode; empty input to Expand is malformed (a valid empty frame is 15 bytes); ~450 MB/s both directions; zero panics; no twin.
- **lzw** — widening codes 9→16 bits (NOT algs4's fixed 12 — not wire-compatible); EOF sentinel always written; `Expand` returns nil on malformed.
- **run_length** — strictly alternating run counts ALWAYS starting from zero-bits (a leading 1-bit ⇒ first count 0); over-255 runs split `255, 0, remainder`.
- **global_mincut** — Stoer–Wagner over dijkstra's EdgeWeightedGraph (the mst container precedent); O(V³) matrix form; the phase loop's `live := n - phase + 1` is an easy off-by-one; NaN weights are rejected explicitly (`< 0` passes NaN); no twin.
- **maxflow** — Edmonds-Karp on a private deep copy (caller's network untouched); NO epsilon rounding anywhere; tests verify by certificate + brute-force cuts.
- **segment_tree** — stored `combine`+`identity` are the whole difference between constructors; iterative inclusive `Query`.
- **sparse_vector** — canonical map of nonzeros (`Put(i,0)` deletes; cancel-to-zero prunes — a stored zero cannot exist); Axpy self-alias is legal (loop only overwrites the current key); twin's two-vector ops snapshot the operand's lock BEFORE the receiver's, never two locks at once.
- **bipartite** — Hopcroft-Karp phase DFS marks blacks `used` ONLY on augmentation success (failure prunes the WHITE — else zero-augment livelock); side A = TwoColor color false via inversion; König cover is the correctness certificate; direct augmentation beat the maxflow composition 6–35× (benched).
- **assignment_problem** — successive-shortest-paths n×n assignment; duals reported on the CALLER's weights (u=minW−px, v=py — algs4 returns the shifted instance's px/py); the dense in-matrix Dijkstra runs to COMPLETION before the sink argmin (an early break leaves tentative dists and breaks the dual update); the complete graph keeps every dist finite (a += Inf would NaN the duals).
- **testgraphs** (internal) — algs4 GraphGenerator/DigraphGenerator as shared test helpers: edge lists never pluto types (in-package graph tests import it without a cycle), caller rand (nil = identity for shuffle-only), oracle-upgrading deviations (contiguous bipartite sides, identity-order DAG, Strong's pinned c labels); the graph/digraph/bipartite `generated_test.go` files are its consumers.

- `srcpos`, `regex_ast`, `nfa`, `dfa` form one compiler-front-end pipeline shared with github.com/pschlump/lexie; positions (file:line:col) must stay attached to AST nodes, NFA states and errors. Notes: docs/packages/nfa_dfa.md and docs/nfa-vs-dfa.md.

## Formal verification — required process

Apply this process to every data structure and algorithm in the library. Verification is evidence about stated properties under stated assumptions; it is not a license to claim whole-program correctness. Keep the production root module dependency-free: verification code belongs in the nested `verification/` module, verifier binaries and jars belong under `~/.cache/pluto-verification/`, and no verifier runtime dependency may enter the root `go.mod`.

### 1. Establish the contract and existing evidence

- Read `docs/packages/<name>.md`, the package README, its existing tests, `verification/manifests/<name>.json`, and its phase report before changing verified code or proofs. For `_ts` packages, also read `docs/packages/twins.md`.
- Write down the precise properties to establish: representation invariants, pre/postconditions, ordering and multiset conservation, stability and tie rules, index/bounds safety, termination, error/panic/cancellation atomicity, ownership and defensive-copy behavior, and concurrency or persistence protocols where applicable.
- Identify the trusted base and limits explicitly: model bounds, concrete type instantiations, excluded domains such as NaN or out-of-range keys, trusted Go runtime/scheduler/hash functions, and any gap between a model and the production source.
- Keep the pinned versions and cache paths in `verification/tools.versions`. Do not mix a tool upgrade into an algorithm or proof change.

### 2. Build complementary evidence

Use the routes appropriate to the property; a single green tool is not a substitute for the rest of the process.

- **Dafny:** prove algorithmic and mathematical properties in `verification/dafny/`, including termination where claimed. Compile executable drivers and differential-test them against real Go in `verification/dafny/*_diff_test.go` or the phase differential tests. All Dafny runs use the pinned Z3 through `--solver-path`.
- **go2lean / Lean 4:** put direct-source concrete wrappers and independent executable postconditions in `verification/go2lean/<package>_int/`. Run `compile`, `props`, and `hunt -prove=false` through `make -C verification go2lean`. Describe these results as concrete translation and bounded/executable postcondition evidence, never as Lean theorems. Exhausted search is still bounded evidence. Wrapper oracles must be independent of the implementation helpers they check and must pass their own real-Go `TestSpecsHold` tests.
- **Gobra:** verify concrete annotated Go models in `verification/gobra/` for memory safety, separation-logic ownership, pointer/slice structure, defensive copies, and bounded protocol steps. State every specialization and bound; do not imply that a concrete `.gobra` model verifies arbitrary generics or the entire production package.
- **TLA+ / TLC:** model concurrent, cancellation, cleanup, ownership-transfer, crash/recovery, and other state-machine protocols in `verification/specs/`. Check safety invariants and any claimed bounded progress property with finite configurations. Record generated/distinct state counts, depth, constants, and disabled deadlock checking where relevant. TLC success is bounded model-checking evidence, not an unbounded theorem.
- **Real-Go differential and regression tests:** exercise the actual exported API against an independent, simple oracle. Use deterministic seeds, exhaustive small domains where practical, randomized wider cases, exact output comparisons, invariant checks after every model operation, and adversarial/error/cancellation cases. Run with `-race`, especially for `_ts` packages and snapshot/ownership claims.
- **Exact-source mutation testing:** add a phase mutation script that changes one production expression or statement at a time, runs the production tests and phase regressions, restores the source after every mutant, and requires every mutant to be killed. A surviving mutant blocks completion. Mutation kills strengthen the tests; they do not turn a bounded model into a proof.

### 3. Handle counterexamples and source changes

- Reproduce every counterexample on real Go. If it exposes a production defect, fix it and add a deterministic package regression plus a verification regression. If it exposes a bad model or oracle, correct the harness and pin the true behavior. If it is spurious because of a tool-model gap, record it in the manifest's `known_spurious_counterexamples` with concrete evidence.
- Never suppress a failure by weakening a postcondition, deleting a test, widening a timeout without diagnosis, or adding an undocumented assumption. Dafny `assume`, `{:axiom}`, `decreases _`, Lean `sorry`/`axiom`, and equivalent escape hatches are forbidden unless explicitly reviewed and documented; the manifest gate requires zero escape hatches.
- Any edit to a pinned production `.go` file invalidates its SHA-256 manifest entry. Re-run every route for that package, regenerate or update its manifest, and rerun the cumulative gate. Do not update hashes without rerunning the associated evidence.

### 4. Maintain machine-readable provenance

- Each verified package has `verification/manifests/<package>.json` containing its phase/status, SHA-256 for every non-test production Go source, covered exported symbols, exact properties, tool/version routes, proof files, differential tests, assumptions, limitations, and escape hatches.
- Use `python3 verification/generate_phase_artifacts.py <phase>` for phases supported by the generator. It preserves existing properties, routes, assumptions, and escape hatches when adding evidence. Review generated README and manifest wording for technical accuracy.
- Add focused Dafny, TLC, Gobra, go2lean, regression, and mutation routes to `verification/Makefile`; add new packages to `verification/manifests/manifest_test.go`; update the package `README.adoc`, `verification/results/phase<N>-report.md`, and `docs/formal-proof-todo.adoc`.
- Reports must give actual verifier/model-check counts, test scope, mutation totals, assumptions, and limitations. Keep proof obligations, bounded states, executable checks, and real-Go test results as distinct kinds of evidence.

### 5. Required completion gate and delivery

- During development, run focused checks for the edited proof/package. Before declaring a verification phase complete, run the exact cumulative gate `make -C verification all` and require it to finish successfully; also run `go test -count=1 ./...` from the repository root, `gofmt` on changed Go files, and `make race` or focused `-race` tests for concurrency changes.
- The full gate includes manifests, regressions, Dafny proofs and differential tests, TLC models, go2lean, Gobra, and all phase mutation campaigns. A timeout or aborted run is not a pass. If a verifier stalls, diagnose and fix the proof or invocation while preserving the claim, then rerun the complete gate.
- For phase-based work, use a dedicated `verify/phase-<N>-...` branch stacked on the preceding phase. Commit only that phase's production, proof, manifest, test, and documentation artifacts after the full gate is green; push the branch before starting the next phase.
- Keep `note/` and other informal scratch material out of commits. Leave unrelated working-tree changes untouched and report them separately.

## Tests

- Stdlib `testing` only — no external test frameworks or assertion libraries. Plain `t.Errorf`/`t.Fatalf`.
- `TestTreeNode{S string; N int}` (binary_tree_test.go): `S` is the key the comparator orders by; `N` is satellite data the comparator ignores, used to verify that duplicate inserts replace the stored value. New test types should follow this shape rather than implementing any interface.
- Shared helpers in thorough_test.go: `checkInvariants` (BST ordering, length vs node count, Search hits every key), `inOrder`, `expectPanic`.
- `TestTreeRandomizedModel` is an 800-step property test against a `map[string]bool` reference model with a **fixed seed (42)** — keep it deterministic.
- Benchmarks (`BenchmarkInsert`/`Search`/`Delete`, tree size 1000) live at the bottom of binary_tree_test.go.

## Conventions

- Source files start with the BSD 3-Clause copyright header block (`Copyright (C) Philip Schlump, 2012-2026.`).
- Exported functions/methods document their complexity (e.g. `// Complexity is O(log₂ n) on average, O(n) in the worst case.`).
- Leave the informal scratch files (`note`, `note.1`, `todo.md`...) alone — they are gitignored.

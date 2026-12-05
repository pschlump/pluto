# Phase 5 Verification Report and Gate Status (`verify/phase-05-priority-queues`)

Date: 2026-12-04
Branch: `verify/phase-05-priority-queues`
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, `sbt 2.1.2`

## 1. Phase 5 Summary & Gate Status

**Gate status: PASS with one recorded exception** across all five Phase 5
packages (`priority_queue`, `multiway_pq`, `stable_pq`, `min_max_pq`,
`index_pq`), bringing total formally verified Pluto packages to **24**
(Phases 1–5).

The recorded exception is documented transparently and is not a defect in
Pluto: for `min_max_pq`, `go2lean v0.1.3` leaves `bestDescendant` unmodeled
(havoc) because `bestDescendant` defines a nested closure that mutates local
variables `best` and `grandchild`. Consequently, the three `go2lean` properties
that call `PopMin`/`PopMax` (`DrainMin`, `DrainMax`, `BoundedKeepLeast3`)
report six spurious counterexamples. All six witnesses pass when replayed on
real Go (`TestMinMaxPQGo2leanWitnesses`), `PushPeekMinMax` (which avoids
`bestDescendant`) holds exhaustively on 52,060 inputs, and the Dafny model
proves the full min-max heap invariant and bounded eviction unconditionally
(1,526/1,526 verified). The six `go2lean` counterexamples are recorded under
`known_spurious_counterexamples` in `verification/manifests/min_max_pq.json`
and are **not counted as passes**. See §4.

Gate criteria, as measured by a full `make -C verification all` run (exit 0):

1. **Zero verifier errors.** All 26 Dafny files (including `specs/common.dfy`,
   `specs/bheap.dfy`, the five Phase 5 models, and `phase5_driver.dfy`) report
   `0 errors`, zero timeouts, and zero warnings; all 7 Gobra targets report
   `0 errors`. Zero proof escape hatches (`assume`, `trust`, `decreases _`,
   `sorry`, `axiom` — enforced by `manifest_test.go`).
2. **All Go tests pass**, including all 24 packages' manifests, regressions,
   and Go-vs-Dafny differential tests.
3. **SHA-256 manifests** exist for all 24 packages
   (`verification/manifests/*.json`), pinning every non-test production Go file.
4. **Every newly verified package** has a *Formal Verification* section in its
   `README.adoc` stating what was proved, by which tool versions, and under
   what assumptions/limitations.
5. **Regressions** for Phase 5 boundary cases and all six `min_max_pq`
   `go2lean` witnesses live in `verification/regressions_test.go`.
6. **`gofmt -l .` is empty and `go vet ./...` is clean** inside
   `verification/`; the Pluto root module still has no `go.sum`. One gate
   could not be run on this host: `golangci-lint 2.13.1` (built with
   `go1.27.0`) fails to typecheck under the host's Go `1.27.4` ("export data
   version 5 is greater than maximum supported version 4") and reports only
   that toolchain error, so lint results for Phase 5 are **not claimed**.

## 2. Phase 5 Package Verification Matrix

| Package | Unbounded total-correctness proof (Dafny `4.11.0` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search |
|---|---|---|---|
| `priority_queue` | `priority_queue.dfy`: **20/20**, 0 errors (0.91s) | `TestPriorityQueueDifferentialAgainstDafny` — 8 randomized 60-step traces (`Insert`/`Pop`/`Peek`/`UpdatePriority`/`Delete`/`Truncate`/`All`) | 6/6 hold; 2,000 random + 9,724 exhaustive each; mutation kills 4/5 (`SpecDrainSorted`), 12/13 (`SpecPeekMatchesFirstPop`) |
| `multiway_pq` | `multiway_pq.dfy`: **44/44**, 0 errors (1.23s) | `TestMultiwayPQDifferentialAgainstDafny` — `d ∈ {2, 3, 4, 8}`, 4 traces each (`Push`/`Pop`/`Peek`/`Fix`/`Delete`/`Truncate`/`AppendHeap`+`Heapify`) | 6/6 hold; 2,000 random + 9,724 exhaustive each (`DrainD4`, `HeapifyD3`); mutation kills 4/5 and 4/6 |
| `stable_pq` | `specs/bheap.dfy` (**37/37**, 5.52s) + `stable_pq.dfy` (**25/25**, 1.07s), 0 errors | `TestStablePQDifferentialAgainstDafny` — 8 heavy-tie traces including `Truncate` and `All`, exact `(key, tag)` == `(key, stamp)` match | 7/7 hold; 2,000 random + 9,724 exhaustive each (194,481 on `cmpKey`); mutation kills 18/20 (`SpecDrainStable`), 19/21 (`SpecTruncatePreservesFIFO`) |
| `min_max_pq` | `min_max_pq.dfy`: **1,526/1,526**, 0 errors (6.59s) | `TestMinMaxPQDifferentialAgainstDafny` — unbounded + bounded `limit ∈ {1, 3, 7, 15}`, 4 × 80-step traces each + alternating min/max drain | `PushPeekMinMax`: 3/3 hold exhaustively on 52,060 inputs (19/21 mutation kills). `DrainMin`/`DrainMax`/`BoundedKeepLeast3`: **6 counterexamples, shown spurious** (§4) — uninformative |
| `index_pq` | `index_pq.dfy`: **45/45**, 0 errors (3.44s) | `TestIndexPQDifferentialAgainstDafny` — `n ∈ {1, 4, 12, 25}`, 4 × 70-step traces each (`Insert`/`Change`/`Delete`/`Pop`/`Peek`/`Value`/`Truncate`/`All`) | 5/5 hold; 2,000 random + 9,261 / 9,724 exhaustive; mutation kills 14/14 (`SpecDeleteAndReplace`), 17/24 (`SpecInsertChangeDrain`) |

Shared Phase 5 verified driver: `verification/dafny/phase5_driver.dfy`
(9/9 verified, 1.54s).

### What each proof establishes

- **`priority_queue`:** composes Phase 1's verified binary min-heap
  (`dafny/heap.dfy`); proves heap-order preservation, exact multiset refinement
  for `Insert`/`Pop`/`UpdatePriority`/`Delete`/`Truncate`, root-minimum for
  `Peek`/`Pop`, first-match linear `Search`, out-of-range no-op safety, and
  that `All` drains a private snapshot in genuinely sorted order without
  mutating the queue.
- **`multiway_pq`:** proves for *every* branching factor `d >= 2` the
  parent/child index bijection (`d*p+1 <= k <= d*p+d <==> (k-1)/d == p`),
  d-ary min-heap preservation and multiset refinement across `Push`, `Pop`,
  `Delete`, `Fix`, `Truncate`, `up`, `down`, and bottom-up `AppendHeap` +
  recursive `Heapify` rebuild, minimum-element soundness for `Peek`/`Pop`, and
  total termination.
- **`stable_pq`:** introduces a reusable generic total-preorder binary heap
  (`specs/bheap.dfy`) and proves strictly monotonic insertion stamps surviving
  `Truncate`, pairwise distinct stored stamps, multiset refinement, and the
  `StableFIFO` theorem — draining via `Pop` or non-destructive `All` yields
  items ordered by `(key, stamp)` ascending so equal keys emerge FIFO.
- **`min_max_pq`:** proves equivalence of recursive level parity `IsMinLevel(i)`
  and `(BitLen(i+1)-1) % 2 == 0`, the full alternating-level ancestor-descendant
  min-max heap invariant across `Push` (unbounded and bounded), `PopMin`,
  `PopMax`, `Clear`, `bubbleUp`/`bubbleUpMin`/`bubbleUpMax`, `removeAt`,
  `bestDescendant`, and `trickleDownMin`/`trickleDownMax`, global min/max
  soundness of `PeekMin`/`PopMin`/`PeekMax`/`PopMax`, exact multiset refinement
  when unbounded, and bounded eviction (size cap `<= maximumSize`, evicting
  the global maximum of `old ∪ {value}`).
- **`index_pq`:** proves the `pq`/`qp` inverse bijection (`qp[pq[i]] == i`,
  `pq[qp[k]] == k` when present, distinct indices in `0..n-1`), binary min-heap
  order on the value view `seq(|pq|, i => vals[pq[i]])`, exact map refinement
  `Bindings()` across `Insert` (both fresh insert and duplicate replacement),
  `Change`, `Delete`, `Pop`, `Contains`, `Value`, and `Truncate`, minimum-value
  soundness of `Peek`/`Pop`, and non-destructive priority-order `All`.

## 3. Notable Engineering Findings from Phase 5

1. **Keeping nonlinear `(i - 1) / d` out of quantifiers turned 10 Z3 timeouts
   into 1.23 seconds.** In `multiway_pq.dfy`, symbolic branching factor `d >= 2`
   inside `forall` quantifiers triggered Z3's nonlinear arithmetic engine and
   timed out 10 methods. Marking `DParent(d, i)` as `{:opaque}` with a linear
   postcondition `ensures 0 <= DParent(d, i) < i`, and factoring the `d`-child
   scan (`d*i+1 .. d*i+d`) into `SmallestChild(i, n)` so `Down` and `Heapify`
   never mix `d * i` with heap-order quantifiers, verified all 44 obligations
   in 1.23 seconds.
2. **The ancestor-descendant formulation makes min-max heap proofs clean and
   fast.** Expressing `IsMinMaxHeap(s)` globally over all ancestor-descendant
   pairs `(a, d)` — paired with `MMExcept(s, bad)`, `MMDown(s, bad)`,
   `MMUpMin(s, cur, hole)`, and `MMUpMax(s, cur, hole)` — verified the entire
   Atkinson–Sack–Santoro–Strothotte algorithm (including `removeAt`'s
   `bubbleUp` followed by `trickleDown`, bounded eviction, and the subtle
   child-vs-grandchild equal-value tie in `bestDescendant`) in 6.59 seconds
   (1,526 verified, 0 errors).
3. **The child-vs-grandchild tie in `min_max_pq.go:bestDescendant` is sound.**
   Because `bestDescendant` uses strict `<` when scanning grandchildren after
   children, a tie between a child `c` and grandchild `gc` returns
   `grandchild = false`, and `trickleDownMin` swaps `index` with child `c` and
   returns immediately without recursing. The proof confirmed this is sound:
   swapping `s[index] > s[c]` into max-level node `c` increases `c`'s value,
   which only strengthens `c`'s max-level dominance over all its descendants.
4. **`index_pq[int].compare` translates `complete` directly in `go2lean`.**
   Unlike Phase 4's `multiway_merge` (where `IndexPQ[mergedItem]` received a
   struct comparator closure), direct `IndexPQ[int]` translated `compare`,
   `less`, `swap`, `swim`, `sink`, `fix`, `deletePos`, `Change`, `Delete`, and
   `Pop` as `complete` and passed 5/5 properties exhaustively with 14/14 and
   17/24 mutation kills.
5. **Immutable `const` sub-heap fields simplify Dafny framing.** Declaring
   `const h` in `PriorityQueue` and `StablePQ` keeps `fresh(q.h)` stable across
   loops in callers and drivers without extra object-identity loop invariants.

## 4. The `min_max_pq` go2lean counterexamples: evidence and disposition

**What go2lean reports.** In `min_max_pq_int`, `DrainMin`, `DrainMax`, and
`BoundedKeepLeast3` report six seed-42 counterexamples (one `nopanic` and one
spec violation each).

**Why they are model artefacts.**

- `min_max_pq.go:216` implements `bestDescendant` with a local closure
  `better := func(candidate int, isGrandchild bool)` that mutates captured
  locals `best` and `grandchild`. `go2lean v0.1.3` leaves `bestDescendant`
  unmodeled, so `trickleDownMin` and `trickleDownMax` translate as `partial`
  with havoc return tuples `(best, grandchild)`.
- Every counterexample witness shows havoc origins strictly inside
  `min_max_pq` (`#16/#17` in `trickleDownMax`, `#21/#22` in `trickleDownMin`),
  supplying arbitrary 64-bit integers like `7398764751757943855` or
  `-8858415804486000570` as slice indices.
- By contrast, `PushPeekMinMax` exercises `Push`, `bubbleUp`, `bubbleUpMin`,
  `bubbleUpMax`, `PeekMin`, `PeekMax`, `maxIndex`, and `isMinLevel` (all
  `complete`) and holds exhaustively across all 52,060 inputs (19/21 mutation
  kills).

**Why they do not reproduce on real Go.**

- All six witness inputs (`[3, 15, 0, 16]`, `[3, -4, 7, 6, 6]`,
  `[-6, 5, 3, -4, -7, 3, 3]`, `[1062147688336549073, ..., 2]`, `[1, 6, 7]`)
  are replayed directly against `pluto/min_max_pq` in
  `verification/regressions_test.go#TestMinMaxPQGo2leanWitnesses` and pass
  without panicking with exact sorted and bounded outputs.
- `verification/dafny/min_max_pq.dfy` proves the full min-max heap invariant
  and bounded eviction unconditionally (1,526/1,526 verified).
- `TestMinMaxPQDifferentialAgainstDafny` matches Dafny bit-for-bit across
  unbounded and bounded queues.

**Limits of this evidence, stated plainly.** As in Phase 4, `go2lean`'s own
replay stage could not run on macOS (it requires Linux `bubblewrap`); witnesses
were replayed with plain Go tests instead. Until `go2lean` models closures that
mutate captured locals, its bounded search is *uninformative* for `min_max_pq`
properties invoking `trickleDown`, and is not counted as a pass.

## 5. Carried Forward

- **Not proved, and not claimed:** JSON marshaling/unmarshaling (`json.go`),
  capability helpers (`Slice`/`String`/`Equal`/`Clone`), and `iter.Seq`
  early-termination plumbing in the five Phase 5 packages (all source files are
  SHA-256 pinned in their manifests so edits trigger review); `stable_pq`'s
  64-bit `seq` counter overflow after 2^63^-1 inserts; and the thread-safe
  `_ts` twins (scheduled in Track F).
- **Phase 6 next (`verify/phase-06-mergeable-heaps`):** `binomial_queue` and
  `fib_heap`.

# Phase 4 Verification Report and Gate Status (`verify/phase-04-sorting-and-ordering`)

Date: 2026-12-03
Branch: `verify/phase-04-sorting-and-ordering`
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, `sbt 2.1.2`

## 1. Phase 4 Summary & Gate Status

**Gate status: PASS with one recorded exception** across all five Phase 4
packages (`quick_sort`, `heap_sort`, `multiway_merge`, `string_sort`,
`ordering`), bringing total formally verified Pluto packages to **19**
(Phases 1–4).

The exception is not a defect and is not hidden: `go2lean` reports a
counterexample to `multiway_merge`'s stability that does not reproduce on the
real Go code. It is a model gap (`index_pq`'s `compare` is unmodeled), it is
documented with its evidence in `verification/manifests/multiway_merge.json`
under `known_spurious_counterexamples`, and go2lean's bounded search is
**not counted as a pass** for that property. See §4.

Gate criteria, as measured by a full `make -C verification all` run (exit 0):

1. **Zero verifier errors.** 19 Dafny files report `0 errors`, with no
   timeouts and no warnings; 7 Gobra targets report `0 errors`. No proof uses
   `assume`, `trust`, `decreases _`, `sorry`, or `axiom` (enforced by
   `manifest_test.go`).
2. **All Go tests pass**, including 19 packages' worth of differential and
   regression tests.
3. **SHA-256 manifests** exist for all 19 packages
   (`verification/manifests/*.json`).
4. **Every newly verified package** has a *Formal Verification* section in its
   `README.adoc` stating what was proved, by which route, and under what
   assumptions.
5. **Regressions** for Phase 4 boundary witnesses are in
   `verification/regressions_test.go`.

## 2. Phase 4 Package Verification Matrix

| Package | Unbounded total-correctness proof (Dafny `4.11.0` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search |
|---|---|---|---|
| `quick_sort` | `quick_sort.dfy`: **170/170**, 0 errors (15.9s) | `TestQuickSortDifferentialAgainstDafny` — sizes 11–15 around the cutoff, up to n = 120, heavy duplicates | 3/3 hold; 2,000 random + 14,425 exhaustive inputs each |
| `heap_sort` | `heap_sort.dfy`: **22/22**, 0 errors (1.0s) | `TestHeapSortDifferentialAgainstDafny` — ascending and descending drains, sizes 0–90 | 4/4 hold; 2,000 random + 9,724 exhaustive each |
| `multiway_merge` | `multiway_merge.dfy`: **105/105**, 0 errors (1.9s) | `TestMultiwayMergeDifferentialAgainstDafny` — up to 5 streams, heavy cross-stream ties | `MergeKEmpty` holds (7/7 mutation kills). `MergeTwoSorted`: **1 counterexample, shown spurious** (§4) — no search evidence either way |
| `string_sort` | `string_sort.dfy`: **867/867**, 0 errors (49.4s) | `TestStringSortDifferentialAgainstDafny` — LSD (w = 4), MSD, Quick3String; empty keys, shared prefixes, bytes `0x00`/`0xff`, sizes 0–60 | 6/6 hold; 12,720 exhaustive inputs on `SortAllThreeAgree`; `LSDFixedWidth` exhaustive stopped at the 10s budget after ~6,700 of 25,260 inputs |
| `ordering` | `ordering.dfy`: **32/32**, 0 errors (1.9s) | `TestOrderingDifferentialAgainstDafny` — `LeastOf`/`GreatestOf`, sizes 0–60, k ∈ {0, 1, 3, 10, 80} | 3/3 hold; 2,000 random trials (exhaustive skipped: domain too large); 11/23 mutation kills |

Shared Phase 4 verified driver: `verification/dafny/phase4_driver.dfy`
(11/11 verified).

### What each proof establishes

- **`quick_sort`:** sortedness, multiset preservation, bounds safety, and total
  termination for median-of-3 pivot selection plus Dijkstra 3-way partitioning
  with the insertion cutoff. The O(log n) stack bound of Go's
  recurse-smaller/iterate-larger loop is *not* proved: the model recurses into
  both partitions, which performs the same swaps and yields the same
  permutation.
- **`heap_sort`:** bottom-up Floyd heapify restores the min-heap property after
  `InsertArray`; `Sort`/`SortDown` return ascending/descending output equal to
  the inserted multiset and empty the sorter.
- **`multiway_merge`:** sortedness, permutation preservation, and stability —
  for every key, equal elements keep their concatenated-input order (earlier
  streams win ties, within-stream order is kept).
- **`string_sort`:** all three sorts yield Go's byte-wise string order (prefix
  sorts first) with permutation preservation and termination. LSD's stability is
  not separately proved.
- **`ordering`:** `AllEqual`, `Reverse`, `Then`, `ByKey`, `Lexicographical`
  preserve total-order laws; `Min`/`Max`/`IsOrdered`/`IsStrictlyOrdered` agree
  with their definitions; `LeastOf` returns a sorted sub-multiset of size
  `min(k, n)` whose every element is `<=` every discarded element, and
  `GreatestOf` dually.

## 3. Notable Engineering Findings from Phase 4

1. **Dafny 4.11 crashes on a nested `forall` whose `ensures` mentions a
   bound variable of an enclosing `forall`.** A statement of the form
   `forall b | ... ensures forall k :: ... ByteAt(a[k], ...) ...` aborted the
   verifier with an internal error (`An item with the same key has already been
   added. Key: Microsoft.Dafny.BoundVar`) rather than a diagnostic. Splitting it
   into a single flat quantifier (`forall b, k, p | ...`) fixed it. This is a
   tool bug, not a proof error, and it will recur for anyone writing nested
   elementwise facts.
2. **Make universally quantified facts opaque when they mention recursive
   functions.** `string_sort` went from repeated 30s timeouts to 867/867 in 49s
   after marking `SortedBStr`, `SharePrefix`, and a single-variable `HasPrefix`
   as `{:opaque}` and revealing them only inside small lemmas. Transparent
   predicates that mention `BStrCmp` (defined by recursion) make Z3 re-expand
   the definition at every array update.
3. **Separate the recursive driver from its loop.** Factoring the MSD bucket
   loop into its own method (`MSDBucketsLoop`) with a fixed `afterCount`
   reference removed the last timeouts: inside one method, the sorted-prefix
   invariant over a moving slice bound carried the whole recursive context into
   every iteration.
4. **A wrong lemma can "verify" if its proof body has unreachable branches.**
   An earlier `SortedBStrFromBands` lemma verified while proving nothing for
   one of its band pairs, because a case split left a branch whose goal did not
   match what the lemma asserted. It was replaced with two calls to the existing
   `SortedBStrConcat` lemma, each with an explicit, checked precondition. Lesson:
   a lemma that verifies suspiciously quickly deserves its body read.
5. **An `index_pq` comparator written as `a.key - b.key` is not a total order**
   on extreme keys (it overflows), which silently violates `MergeKFunc`'s
   sorted-input precondition. All verification comparators use `<`/`>`. This is
   the same hazard `docs/formal-proof-todo.adoc` already flags for callers.

## 4. The `multiway_merge` go2lean counterexample: evidence and disposition

**What go2lean reports.** `SpecMergeTwoSorted` is violated at trial 0 on every
seed tried (42, 7, 1234).

**Why it is a model artefact.**

- go2lean's own model report marks `MergeKFunc` `partial` because
  `index_pq.(*IndexPQ).less` calls `q.compare`, which go2lean left unmodeled
  (`t16 is havoc`). In the model the priority queue's order is therefore
  arbitrary, so the model can always choose to emit streams out of order.
- Every havoc site in all three witnesses (`index_pq#8` / `index_pq#16`)
  originates in `index_pq`, none in `multiway_merge`.

**Why it does not reproduce on real Go.**

- All three witnesses were replayed against `pluto/multiway_merge` with plain
  Go tests and pass. `TestMultiwayMergeGo2leanWitness` pins the seed-42 inputs
  permanently in `verification/regressions_test.go`.
- 65,536 exhaustive two-stream input pairs are all sorted and stable.
- The Dafny model proves stability unconditionally.

**Limits of this evidence, stated plainly.** go2lean's own replay stage could
not be used, because it requires Linux `bubblewrap` and this host is macOS.
The replay was done with hand-written Go tests instead, which is equivalent
evidence about the *witnesses* but is not go2lean's "confirmed vs spurious"
classification. `index_pq` is scheduled for its own proof in Phase 5; until
`compare` is modeled there, go2lean's search remains uninformative for this
property. If `TestMultiwayMergeGo2leanWitness` ever fails, the finding has
become real.

## 5. Carried Forward

- **`index_pq` (Phase 5):** its `compare`-dependent methods (`Insert`, `less`,
  `fix`, `swim`) translate as `partial` in go2lean because of a nil-comparison
  and an unmodeled call. Modeling it unblocks direct-source search for every
  package built on it (`multiway_merge`, and the Phase 5 heaps).
- **Linux CI for replay:** the Phase 1 workflow already runs go2lean on Linux
  with `bubblewrap`; routing this counterexample through `go2lean poc` there
  would turn the hand-run replay into go2lean's own classification.
- **Not proved, and not claimed:** `quick_sort`'s O(log n) stack depth,
  `LSDSort`'s stability, `ordering.SortedCopy` (delegates to the standard
  library), and the `iter.Seq` plumbing in `ordering`.

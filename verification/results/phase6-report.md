# Phase 6 Verification Report and Gate Status (`verify/phase-06-mergeable-heaps`)

Date: 2026-12-07
Branch: `wip/glm-phase-06-mergeable-heaps` (the working branch for the plan's
`verify/phase-06-mergeable-heaps`)
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, `sbt 2.1.2`

## 1. Phase 6 Summary & Gate Status

**Gate status: PASS** across both Phase 6 packages (`binomial_queue`,
`fib_heap`), bringing the total formally verified Pluto packages to **26**
(Phases 1–6).

Measured, not assumed: a full `make -C verification all` run exited 0. All 29
Dafny files and all 8 Gobra targets report `0 errors`, with no timeouts and no
warnings. All 9 Go test packages pass. go2lean ran on all 21 wrapper packages
and reported counterexamples only for the 7 properties already documented as
model artefacts in Phases 4–5, at the same trial numbers as before; neither
Phase 6 wrapper produced one. Reaching that run took two robustness fixes to
proof obligations that had been fragile all along (§3.9, §3.10), one of them
in a file from Phase 0. One gate cannot be measured on this host (criterion
6).

Phase 6 covers the two mergeable priority queues, `binomial_queue` and
`fib_heap`, bringing the total formally verified Pluto packages to **26**
(Phases 1–6). It is the first phase in which the three routes divide the work
explicitly: Dafny proves the algorithms as functional models, and Gobra proves
the pointer ownership of the one place where `binomial_queue`'s linked
structure does something a functional model cannot express — moving a tree
into another tree's children slice.

Gate criteria:

1. **Zero verifier errors.** All 29 Dafny files (27 models and drivers plus
   `specs/common.dfy` and `specs/bheap.dfy`) and all 8 Gobra targets report
   `0 errors`, with no timeouts and no warnings. No proof uses `assume`,
   `trust`, `decreases _`, `sorry`, or `axiom` (enforced by `manifest_test.go`).
2. **All Go tests pass**, including 26 packages' worth of manifests,
   differential and regression tests.
3. **SHA-256 manifests** exist for all 26 packages
   (`verification/manifests/*.json`).
4. **Both newly verified packages** have a *Formal Verification* section in
   its `README.adoc` stating what was proved, by which route, and what was
   not.
5. **Regressions** for Phase 6 boundary witnesses, both panic contracts, and
   the one real go2lean counterexample of this phase are in
   `verification/regressions_test.go`.
6. **`gofmt -l .` is empty over the whole repository, `go vet ./...` is
   clean** inside `verification/`, the Pluto root module still has no
   `go.sum`, and the two packages' own test suites pass. One gate could not be
   run on this host: `golangci-lint 2.13.1` (built with `go1.27.0`) fails to
   typecheck under the host's Go `1.27.4` ("could not import … please report
   an issue (typecheck)", the export-data version mismatch) and reports only
   that toolchain error, so lint results for Phase 6 are **not claimed**.

## 2. Phase 6 Package Verification Matrix

| Package | Unbounded total-correctness proof (Dafny `4.11.0` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search | Gobra `v26.09` pointer ownership |
|---|---|---|---|---|
| `binomial_queue` | `binomial_queue.dfy`: **267/267**, 0 errors (4.3s on a quiet host; slowest single verification condition 1.8s) | `TestBinomialQueueDifferentialAgainstDafny` — 5 hand-traced traces and 14 randomized 90-step traces over two queues; compares `Slice()`'s internal forest order at every step | 9/9 hold, 0 counterexamples (`DrainSorted`: 2,000 random + 9,724 exhaustive, 3/4 kills; `MergeDrain`: 1,930 of 2,000 checked, 5/8 kills; `MergeEmptiesOther`: 2,000 random, 13/15 kills) | `binomial_queue.gobra`: **0 errors** for `link`, `newNode`, `minRoot` and the distinctness lemmas; `TestBinomialQueueGobraDifferentialAgainstPluto` (400 × 48 steps); 13 of 15 mutants killed |
| `fib_heap` | `fib_heap.dfy`: **2,075/2,075**, 0 errors (31s; slowest single verification condition 6.2s) | `TestFibHeapDifferentialAgainstDafny` — index spaces n ∈ {1, 3, 8, 20}, 5 trials × 90 steps each, heavy value ties; compares every `(index, value)` answer | 9/9 hold, 0 counterexamples (each property 2,000 random + 14,425 exhaustive; kills 19/24, 23/24, 4/5) | not attempted (see §4) |

Shared Phase 6 verified driver: `verification/dafny/phase6_driver.dfy`
(8/8 verified, 1.8s).

### What each proof establishes

- **`binomial_queue` (Dafny).** Every tree in the forest is a true binomial
  tree — child *i* has degree *i*, and the root is `<=` every element below
  it — and a degree-*k* tree has exactly 2^*k* nodes, so `Length` is the
  binary counter `Σ 2^degree` over the forest. The forest's degrees stay
  strictly increasing. `mergeForest` is binary addition with tree linking as
  the carry and preserves the exact multiset of elements; `Insert` is a
  one-node merge; `DeleteMin` detaches a minimum root and merges its children
  back; `Merge` absorbs the other queue and leaves it empty and still valid;
  `FindMin`/`DeleteMin` return a minimum of all elements. All operations
  terminate.
- **`binomial_queue` (Gobra).** The ownership predicate `BTree(r)` holds: a
  node and everything below it are owned through the children slice (quantified
  permissions over the slice cells), no child is nil, and the children are
  pairwise distinct. Two owned trees can never share a root (a shared root
  would need 3/4 + 3/4 of one value field). `link` transfers the loser tree
  into the winner's ownership through a possibly reallocating `append`, and
  leaves exactly one top-level tree whose value is the smaller root, whose
  child count grew by one, and whose newest child is the loser. `minRoot`
  scans only owned cells and returns the index of a smallest root.
- **`fib_heap` (Dafny).** For every operation the trees stay heap-ordered
  with all stored indices pairwise distinct, roots stay unmarked, the minimum
  pointer is a true minimum, `Len` is the node count, and every index lies in
  `0..n-1`. `Insert` is the lazy splice, and a duplicate index goes through
  `changeNode`. Decrease-key either keeps the node in place or cuts it to the
  root list with the cascading cuts running up its ancestor chain.
  `consolidate` links equal-degree roots until every degree occurs exactly
  once and nothing is lost. Extract — `Pop`, `Delete`, and the increase
  direction of `Change` — removes a node from any position, promotes its
  children, and leaves a valid queue in which every root degree is distinct.
  The index→value bindings change by exactly the stated entry for every
  operation; out-of-range and absent indices report `false` and change
  nothing; `All` drains a private snapshot in non-decreasing value order,
  yielding every present index exactly once without touching the queue.

## 3. Notable Engineering Findings from Phase 6

1. **go2lean found a real counterexample — in the verification harness, not
   in Pluto.** The first version of the wrapper
   `go2lean/fib_heap_int.DecreaseDrain` decreased the *last* index by 100 and
   asserted it had become the minimum. At seed 42, trial 6, go2lean produced
   `xs = [100, 2, -8546187997773866486, …, 5651580146832650320]`: index 7 is
   near 2^62 and index 2 is near −2^62, so subtracting 100 from index 7
   leaves it nowhere near the minimum, and `Peek` correctly returned index 2.
   The witness had **no havoc sites** and revalidated in Lean, so it was not
   a model gap. The library was right; the wrapper's assumption was wrong.
   The wrapper now decreases strictly below the smallest value, and
   `TestFibHeapGo2leanWrapperWitness` pins the library's true behaviour on
   that exact input. This is the third kind of counterexample in the
   workflow: one that reproduces on real Go and indicts the oracle.
2. **A verified proof deserves mutation testing; two survivors explained a
   modelling choice.** 15 mutants of the Gobra proof were run. 13 were killed
   (wrong child count, either distinctness lemma call removed, `link` without
   its `unfold` or without its `fold`, `treeDistinct` without unfolds, root
   value fraction lowered to 1/4, `minRoot` with the comparison flipped,
   never updating, or skipping the first root, a client expecting the maximum,
   the loser's identity swapped). Two survived and are **not** counted as
   passes:
   - Dropping the pairwise-distinct conjunct from `BTree` still verifies.
     Injectivity for children that are already owned is discharged from the
     instances already held; only the appended child needs an explicit
     inequality, which the lemmas still supply. The conjunct is therefore an
     explicit, proved no-aliasing invariant rather than a soundness
     requirement.
   - Lowering the root-value fraction from 3/4 to 1/2 still verifies, because
     `treeDistinct` also holds the caller's 1/4 share (1/2 + 1/2 + 1/4 > 1).
     Lowering it to 1/4 is killed, which is what shows the fraction matters.
3. **Gobra does not treat two held predicate instances as contradictory by
   itself.** Two full instances of a predicate whose body owns a field
   completely do not prove their arguments distinct, even with an empty body.
   Distinctness has to be established by the `unfold` / `assert` / `fold`
   shape, with the permission conflict exposed. This is why `treeDistinct`
   exists as a separate lemma.
4. **Ghost lemmas are not framed by default.** A ghost callee that guarantees
   nothing about `y.value` breaks the caller's knowledge that `y.value` is
   unchanged, even though the callee has no `modifies` clause and Gobra
   rejects `modifies {}` on a function. Every lemma here states explicitly
   what it leaves unchanged.
5. **`unfolding P in e` is not a substitute for explicit permission.** Facts
   of that form did not survive a ghost call, did not combine, and did not
   yield the corresponding heap-dependent fact after a real `unfold`. The
   workable discipline is a fractional split: `BTree` owns 3/4 of the root
   value and 1/2 of the children slice and its cells, and contracts list the
   caller's share explicitly so that they can name the root value and the
   child list without unfolding anything. Contract clauses are
   well-formedness-checked in order, so a permission must be listed before
   any clause that reads what it protects.
6. **Dafny: map union is not automatically commutative, associative, or
   congruent.** `fib_heap.dfy` abstracts a queue as a map from index to
   value. A first attempt with sets of pairs failed on extensional set
   reasoning. The map version needed an explicit lemma family
   (`MapUnionComm`, `MapUnionSwap`, `MapUnionAssoc`, `MapUnionCong`,
   `MapUpdateLeft`/`Right`) and a `DisjointNotIn` lemma before set
   intersection facts could be used at all. `MapWithout` is defined by
   comprehension rather than with map subtraction, whose key axiom the solver
   did not apply.
7. **Dafny: a recursive datatype and a sequence of it cannot be mutually
   recursive.** `fib_heap.dfy` models each ring as the sequence of trees in
   right-pointer order from the pointer, so `Items(t)` needs `FItems(children)`
   needs `Items(child)`. Dafny's default `decreases` cannot relate a datatype
   to a sequence of it. The fix is a `FForest` cons-list for the children of
   a node (structural recursion throughout), keeping a plain sequence only for
   the top-level root ring.
8. **Dafny: the carry of a binomial merge always has the least remaining
   degree.** The invariant that makes `MergeForest`'s multiset accounting
   close is `Deg(carry) == thresh`: a carry is produced with degree `d + 1`,
   and every unprocessed tree then has degree at least `d + 1`. So a present
   carry is always collected, and no tree can be overwritten.
9. **The first full-pipeline run failed, in a Phase 0 file nobody had
   touched.** `dafny/shell_sort.dfy` timed out in `HSortPass` at the default
   30s limit. The file was unchanged since the Phase 0 commit and the
   toolchain was byte-identical to the one that passed the full Phase 5 run.
   The trigger was host contention: unrelated CPU-bound processes (a game and a
   168-hour soak campaign from another worktree) had the performance cores
   busy, and the solver is single-threaded per check. But contention only
   exposed a latent flake. The same unchanged file is recorded at 4.1s in the
   Phase 0 report and 26.4s in the Phase 1 report: that one check had always
   swung widely and was already within a few seconds of the limit. It was
   verified as a single program point; adding
   `{:vcs_split_on_every_assert}` to the method (theorem, invariants and body
   unchanged) makes it 79/79 in about 1.3s, stable across repeated runs under
   the same load.
10. **A per-check timing audit then found the same weakness in a Phase 6
    file.** `dafny --log-format csv` reports every verification condition's
    solver time. `fib_heap.dfy` as first written passed on a quiet host but
    held three checks of 22–27s each, and it did time out twice under the
    load above. Three changes fixed it at the root; pre- and postconditions
    are unchanged throughout.
    - *State invariants as single equalities, not partition equations.*
      `LinkPhase`'s loop invariants were `FIdx(placed) + FIdx(FSkip(r0, i))
      == FIdx(r0)` and three like them. Every back edge then has to rearrange
      a union, and that rearrangement sets off quantifier instantiation in a
      context carrying the table invariant. Stating `placed` as equal to the
      prefix of the first `i` roots (`FIdx(placed) == FIdx(FTake(r0, i))`)
      leaves only congruence and one lemma call. `LinkPhase` went from 92s of
      solver time with a 26.8s worst check to 4.5s with a 0.1s worst check.
    - *Split a long method where the source itself divides.* `ExtractAt` now
      calls `UnlinkAt` and then consolidates, exactly at the line where Go's
      `extract` decides `if q.min != nil { q.consolidate() }`. The final
      postconditions are thereby proved from two contracts instead of the
      whole method's context.
    - *Give a heavy tail its own small method.* The unlinking arithmetic moved
      into `UnlinkFromRing`, whose context is one ring.
    For the file as a whole: total solver time 419s → 163s, checks over 10s
    10 → 0, worst check 26.8s → 6.2s. The failed attempts are as instructive
    as the fix: adding hints inside the long method made a different check
    slow (one reached 94s); `{:vcs_split_on_every_assert}` alone did not
    change `LinkPhase` at all; and supplying a lemma call's preconditions in
    that large context produced a 44s check. Inside a long method, more facts
    mean more triggers — the context is the cost.
11. **Two Phase 4 files remain close to the limit and were not modified.**
    The same audit puts the slowest single check of `string_sort.dfy` at
    24.2s (`MSDBucketsLoop`) with a second at 21.8s (`MSDSortRange`), and
    that of `quick_sort.dfy` at 14.6s. Both pass at the default limit, and
    splitting `MSDBucketsLoop` only uncovers the heavy check behind it, so
    this is genuine proof weight rather than a one-attribute fix. Hardening
    them means re-engineering Phase 4 proofs, which is outside this phase; it
    is recorded in §6 with the numbers. Every other file's slowest check is
    at most 7.9s.
12. **Two of the new Go tests failed on their first run, and both times the
   test was wrong.** The Gobra differential test typed `pw.Merge(pw)` (a
   self-merge, which the package documents as a no-op) instead of
   `p.Merge(pw)`, and the Phase 6 regression test listed `Insert` on a nil
   `fib_heap` among the nil-tolerant operations although it had just asserted
   that this is one of the four documented panics. Both were test bugs; the
   library behaved as documented in both cases.

## 4. Verification-Cost Profile (all 29 Dafny files)

Slowest single verification condition per file, measured at a raised limit
with `dafny verify --log-format csv` on the loaded host described above, so
each figure is an upper bound for a quiet machine. A timeout can only be hit
by a single check exceeding 30s, so this column — not a file's wall time — is
what says whether the gate is robust.

| File | Checks | Solver total | Slowest check |
|---|---|---|---|
| `string_sort.dfy` (Phase 4) | 867 | 136.7s | **24.2s** |
| `quick_sort.dfy` (Phase 4) | 170 | 34.6s | 14.6s |
| `heap.dfy` (Phase 1) | 23 | 9.5s | 7.9s |
| `fib_heap.dfy` (Phase 6, after §3.10) | 2,075 | 162.9s | 6.2s |
| `specs/bheap.dfy` (Phase 5) | 37 | 10.7s | 4.7s |
| `binomial_queue.dfy` (Phase 6) | 267 | 14.4s | 1.8s |
| every other file | — | — | ≤ 2.6s |

`shell_sort.dfy` is not in the table because its slowest check is now far
below a second (§3.9).

## 5. Not Proved, and Not Claimed

- **`binomial_queue`:** a caller-supplied comparison function (including a
  reversed one); nil/zero-value tolerance, the three documented panics, and a
  zero-value receiver adopting the other queue's comparator — these are pinned
  by regression tests only; `Clone`, `Equal`, `Slice`, `String`, `All`/
  `Backward`, JSON and `Dump`; every complexity claim. In Gobra, only `link`,
  `newNode` and `minRoot` are proved: `mergeForest`, `Insert`, `DeleteMin`,
  `Merge` and `Truncate` are not, and the Dafny model is a functional datatype
  in which sharing cannot occur by construction.
- **`fib_heap`:** the amortized complexity bounds, which rest on the Fibonacci
  size lemma — a history property of link times; left/right and parent pointer
  consistency, which holds by construction of the model's tree datatype and is
  not proved about Go pointers (the differential test is the link between the
  two); a caller-supplied comparison function; nil/zero-value tolerance and the
  four documented panics; `Clone`, `Equal`, `Slice`, `String` and the
  `iter.Seq2` plumbing of `All`. No Gobra proof was attempted for `fib_heap`:
  its circular doubly-linked rings need circular list-segment predicates and
  were out of scope for one phase.
- **go2lean:** `MergeDrain` and `MergeEmptiesOther` have two-slice domains too
  large for exhaustive search; 70 of `MergeDrain`'s 2,000 random trials ran
  out of fuel without recurring. go2lean's own replay stage still requires
  Linux `bubblewrap` and was not available on this macOS host.
- **No Gobra whole-container proof** of either mergeable heap exists; Phases
  1–3 have them for `sll`, `bag`, `queue_dll`, `dqueue` and `dll`.

## 6. Carried Forward

- **Hardening `string_sort.dfy` and `quick_sort.dfy`** (§3.11): the two
  checks above 20s in `string_sort.dfy` and the 14.6s check in `quick_sort.dfy`
  should get the treatment of §3.10 — invariants as single equalities, and
  heavy tails in their own small methods — before a busy CI runner hits them.
  The audit is one command per file,
  `dafny verify --solver-path <z3> --verification-time-limit 120 --log-format csv <file>`,
  followed by taking the maximum `TestResult.Duration`.
- **A deterministic gate limit is worth considering.** Dafny also accepts
  `--resource-limit`, a Z3 resource bound that does not depend on host load.
  A wall-clock limit let a correct proof fail today purely because the machine
  was busy. No change was made; the default 30s limit stands.
- **go2lean's own replay stage** still requires Linux `bubblewrap`; it was not
  available on this macOS host.
- **`verification/` tooling and CI were inherited unchanged from Phase 5**:
  nothing under either path changed on `main` in between, and the 24 earlier
  manifests still validate.

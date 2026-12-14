# Phase 7 Verification Report and Gate Status (`verify/phase-07-arrays-ranges-and-fenwick`)

Date: 2026-12-10
Branch: `verify/phase-07-arrays-ranges-and-fenwick` (cut from Phase 6's `08a46a8`, in the
same worktree)
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, go2lean `v0.1.3`, elan `4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, sbt `2.1.2`

## 1. Phase 7 Summary & Gate Status

**Gate status: PASS** across all seven Phase 7 packages (`binary_search_st`,
`fenwick_tree`, `segment_tree`, `sparse_vector`, `ranges`, `range_set`,
`range_map`), bringing the total formally verified Pluto packages to **33**
(Phases 1–7).

Measured, not assumed: a full `make -C verification all` run — manifests,
regressions, Dafny, the differential tests, go2lean, Gobra — on the final
tree of this phase exited 0. All 37 Dafny
files and all 8 Gobra targets report `0 errors`, with no timeouts and no
warnings (13,026 verification conditions in Dafny). All 17 Go test
packages of `verification/` pass. go2lean ran on all 28 wrapper packages
and reported counterexamples only for the 7 properties already documented
as model artefacts in Phases 4–5, at the same trial numbers as before, and
for the 2 properties of this phase documented the same way (§3.5). No
production Go source of the seven packages changed in this phase: every
path it touched is under `verification/`, the packages' `README.adoc`, the
CI workflow and the plan document.

Phase 7 covers the array-based ordered structures and the range family —
2,934 lines of non-test Go in seven packages. Its routes are Dafny models
linked to Go by differential tests, and go2lean's direct-source search; no
Gobra proof was attempted or needed (none of the seven has pointer-owning
internal structure — they are slices, maps and values — and each is proved
whole by its functional model). The phase's technical centre is `range_map`,
which reuses `range_set`'s proofs under a second invariant instead of
duplicating them (§3.1).

Gate criteria:

1. **Zero verifier errors.** All 37 Dafny files (models and drivers of
   Phases 1–7 plus `specs/common.dfy` and `specs/bheap.dfy`) and all
   8 Gobra targets report `0 errors`, with no timeouts and no
   warnings. No proof uses `assume`, `trust`, `decreases _`, `sorry`, or `axiom`
   (enforced by `manifest_test.go`).
2. **All Go tests pass**, including 33 packages' worth of manifests, the seven
   differential tests of this phase, the regressions, the go2lean wrapper
   self-checks, and the Gobra differential tests.
3. **SHA-256 manifests** exist for all 33 packages
   (`verification/manifests/*.json`).
4. **All seven newly verified packages** have a *Formal Verification* section
   in their `README.adoc` stating what was proved, by which route, and what was
   not.
5. **Regressions** for the Phase 7 boundary witnesses and the packages' panic
   contracts are in `verification/regressions_test.go`
   (`TestPhase7ArraysRangesAndFenwickRegressions`: 28 documented panic sites),
   and each go2lean report of the phase that does not reproduce on the real Go
   code is pinned on it (`TestGo2leanWitnesses`).
6. **`gofmt -l .` is empty over the whole repository, `go vet ./...` is
   clean** inside `verification/`, the Pluto root module still has no
   `go.sum`, and the seven packages' own test suites pass. One gate
   could not be run on this host: `golangci-lint 2.13.1` (built with
   `go1.27.0`) again fails to typecheck under the host's Go `1.27.4`
   ("export data version 5 is greater than maximum supported version
   4") and reports only that toolchain error, so lint results for the
   new Go under `verification/` are **not claimed**. The patterns that
   made lint fail in Phase 4 — an unchecked error,
   `WriteString(fmt.Sprint(v))`, a self-comparison — were looked for by
   hand in the new files, and the two `WriteString(fmt.Sprint(v))`
   found were rewritten. (`make lint` at the repository root does not
   reach `verification/`, a nested module, and no Go source outside it
   changed.)

## 2. Phase 7 Package Verification Matrix

| Package | Unbounded total-correctness model (Dafny `4.11.0` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search |
|---|---|---|---|
| `binary_search_st` | `binary_search_st.dfy`: **168/168**, 0 errors (slowest single verification condition 3.0 s) | `TestBinarySearchSTDifferentialAgainstDafny` — 4 hand-traced and 12 randomized 90-step traces over every operation, including the iterators' early stopping; compares every answer, the half-open index range `span` computes, and how many entries an iterator visits | 10/10 specs hold; 31 properties, 25 exhaustive; 52/83 mutants |
| `fenwick_tree` | `fenwick_tree.dfy`: **387/387**, 0 errors (0.1 s) | `TestFenwickTreeDifferentialAgainstDafny` — 16 randomized 70-step traces over trees built from a size and from data, with out-of-range indices and negative deltas | 5/5 specs hold; 13 properties, 5 exhaustive; 12/12 mutants |
| `segment_tree` | `segment_tree.dfy`: **1,154/1,154**, 0 errors (0.1 s) | `TestSegmentTreeDifferentialAgainstDafny` — 14 randomized 80-step traces with half-open ranges in and out of order | 4/4 specs hold; 10 properties, 4 exhaustive; 8/8 mutants |
| `sparse_vector` | `sparse_vector.dfy`: **94/94**, 0 errors (0.1 s) | `TestSparseVectorDifferentialAgainstDafny` — 4 hand-traced traces (the first is the package's own `TestAxpyAlias` witness of `v.Axpy(α, v)`) and 12 randomized 70-step traces over two vectors, each ending in the self-elimination `v.Axpy(-1, v)` | 7/9 specs hold; 23 properties, 5 exhaustive; 41/44 mutants; the 2 reports are model gaps (§5) |
| `ranges` | `ranges.dfy`: **602/602**, 0 errors (5.3 s) | `TestRangesDifferentialAgainstDafny` — 60 random pairs of ranges of every kind on the seven range operations; 40 random contiguous sets over small domains and 8 fixed cases over Go's signed 8-bit domain | 9/9 specs hold; 18 properties, 8 exhaustive; 15/15 mutants |
| `range_set` | `range_set.dfy`: **2,558/2,558**, 0 errors (6.9 s) | `TestRangeSetDifferentialAgainstDafny` — 14 randomized 80-step traces, then every point of −6..10; compares the exact fragments `Remove` leaves and the stored ranges in order | 7/7 specs hold; 17 properties, 2 exhaustive; 22/30 mutants |
| `range_map` | `range_map.dfy`: **1,571/1,571**, 0 errors (7.0 s) | `TestRangeMapDifferentialAgainstDafny` — 14 randomized 80-step traces, then every point of −6..10; compares the exact fragments `Put` and `Remove` leave with their values | 6/6 specs hold; 20 properties, 3 exhaustive; 27/33 mutants |

Shared Phase 7 driver: `verification/dafny/phase7_driver.dfy` (327
verified, slowest condition 4.9 s), built with `dafny build --no-verify
--target:cs` by the tests; it is itself verified by `make dafny`, so that each
call it makes satisfies the model's precondition.

go2lean column: *specs hold* / properties in all (specs, no-panic, no-hang) /
properties checked on every input of a small domain / mutants of the wrapper
functions killed by their spec. The search is evidence, not a proof, and its
mutation pass mutates the wrapper package, not Pluto's code (§3.6).

### What each proof establishes

The models are the `int` specialization over any comparator satisfying
`IsTotalOrder` (Go's `cmp.Compare` and a caller-supplied three-way comparison
alike) — for the domain operations of `ranges`, additionally under the
precondition that the comparator agrees with the integer order, as every
library domain's does. Each differential test
drives the compiled model and the Go package through the same trace and
compares every result — that link is testing, not proof.

- **`binary_search_st` (Dafny).** The table is a pair of sequences. `search`
  is the lower bound — the index of the first key at or after the probe.
  `Put`, `Delete`, `DeleteAtHead`, `DeleteAtTail`, `DeleteRange`, `DeleteFunc`
  and `Truncate` keep the keys strictly sorted and paired with their values;
  `Get` and `Contains` find a key exactly when it is present; `FindMin` and
  `FindMax` are the first and last entries; `Floor` is the greatest key at or
  below the probe and `Ceil` the least at or above it; `Rank` and `AtIndex`
  are inverse for a present key and report `false` otherwise; `Lower` and
  `Higher` are the strict neighbours; `span`, `CountRange` and `DeleteRange`
  cover the closed range with both ends included; and `All`, `Backward` and
  `Range` visit every entry in order until one refuses the visitor, counting
  that one. All operations terminate.
- **`fenwick_tree` (Dafny).** The slot-*k* node covers the slots ending at
  *k*−1 (`Lowbit`); `Add` adds delta to exactly the nodes covering the slot;
  `Sum(i)` is the sum of slots 0..*i* and zero past either end; `RangeSum(lo,
  hi)` is `Sum(hi) − Sum(lo−1)` when both ends are in range and in order;
  `Value` is the slot and `Set` assigns it; `From` builds the same tree in one
  pass; and an out-of-range `Add` or `Set` reports `false` and changes nothing.
- **`segment_tree` (Dafny).** Proved for any monoid, of which the sum is one
  instance: `size` is the smallest power of two at least `n`; the leaf row
  holds the data and then the identity; every internal node combines its
  children; `Query(lo, hi)` is the monoid fold of the half-open range;
  `Update` assigns the leaf and recombines the path to the root; `Value` is the
  leaf; and an out-of-range or reversed query reports `false` and changes
  nothing.
- **`sparse_vector` (Dafny).** The stored map is exactly the non-zero slots
  after every operation: `Put` assigns a slot and a zero put unmaps it; `Get`
  reports a stored slot with its value; `NNz` is the number of stored slots;
  `Dense` is the dimension-length vector over zeros; `Dot` is the inner product
  with a dense vector; `DotSparse`, `Plus` and `Axpy` are pointwise; `Scale`
  multiplies every entry and leaves the original alone; and `Clone` is an
  independent copy. `Axpy`'s postcondition speaks of the operand's *old*
  entries and does not require the operand to differ from the receiver, so it
  covers a vector as its own operand: `v.Axpy(α, v)` is `(1+α)·v`, and
  `v.Axpy(-1, v)` is the zero vector.
- **`ranges` (Dafny).** A range is its two cuts, and `Contains` is membership
  between them. `compareLower`, `compareUpper` and `compareLowerUpper` are the
  cut order; `Encloses` is inclusion of both cuts and so of every point;
  `IsConnected` is each lower bound reaching the other's upper bound;
  `Intersection` is the meet and `Span` the join, holding exactly the common
  points and the smallest enclosing range; `Equal` is identity of bounds. The
  validating constructors reject reversed endpoints and `(a, a)`. `Canonical`
  is the closed-open equivalent over a checked discrete domain — modelled as
  `Dom(min, max)`, every Go integer type's domain, with successors,
  predecessors, extrema and distances. `ContiguousSet` is exactly the domain
  points of its range, with `Len` (reporting `false` where the size exceeds a
  `uint64`), `Rank` and `All`.
- **`range_set` (Dafny).** The stored form — valid, non-empty ranges whose
  upper cut is strictly before the next lower cut — survives `Add` and
  `Remove`. The two binary searches of `connectedWindow` return exactly the
  stored ranges connected to the operand. `Add` replaces them by their hull
  with the operand; `Remove` replaces them by each one's exact left and right
  fragments; in both the result is stored and its point set is the union, and
  the difference. `RangeContaining` finds the unique stored range holding a
  point; `Encloses` holds exactly when the operand is empty or some stored
  range encloses it.
- **`range_map` (Dafny).** Under its own invariant — valid, non-empty,
  pairwise disjoint ranges in ascending order, touching neighbours kept apart —
  `Put` keeps the map stored while mapping the operand's points to the new
  value and every other point as before, and `Remove` unmaps exactly the
  operand's points. The new entry's place among the fragments is decided by
  lower bound alone: `StepPieceOrder` shows every fragment of a range lies
  before the operand (its upper cut at or before the operand's lower cut) or
  after it (its lower cut at or after the operand's upper cut), as its lower
  bound says — so no fragment's lower bound ever equals the operand's, and
  the insertion bubble cannot swap equals. `RangeContaining` (so `Get`) finds
  the only entry that can hold a point and returns its range and value. Three
  worked examples at the end of the model pin the theorems on concrete maps.

## 3. Notable Engineering Findings from Phase 7

1. **One proof for two invariants.** `range_map` is `range_set`'s
   sibling: its stored form is the same with "strictly separated" relaxed
   to "not overlapping", which lets touching neighbours stay apart.
   Rather than duplicate `range_set.dfy`'s 2,558 conditions, the
   invariant became `StoredG(strict, rs, cmp)` and the lemmas about
   stored sequences — concatenation, stretches, splices, the two binary
   searches, the fragments of a window; seventeen at first, twenty now —
   took `strict` as a parameter. `range_map.dfy` (1,571 conditions) calls
   all of them with `strict = false`; `range_set.dfy` keeps its own
   `Stored(rs, cmp) = StoredG(true, rs, cmp)` and its operations
   unchanged in name. `Remove` and `RangeContaining` are each proved
   once, for either invariant.
2. **What made `range_map` tractable.** Its first `Put` — the window, the
   fragments, the insertion bubble, the splice, and "maps every point to
   the right value afterwards" — was one method and timed out everywhere:
   460 s of solver time with seven timeouts at 40 s. Cut along its seams
   it verifies in about 160 s of solver time for the whole module, no
   condition over 7 s: a method that runs the loops and states what they
   compute (`WindowPieces`), and single-purpose lemmas for each fact the
   splice needs — the block is stored, each seam holds, what the result
   maps, what a lookup then returns — with the method itself only calling
   them. Two smaller causes cost a round of debugging each: an open slice
   (`es[1..]`) and a closed one (`es[1..|es|]`) are different terms under
   an opaque predicate, and a lemma's `es[from..to]` will not match a
   caller's `es[1..]`; and in an `exists` body the index bound must sit
   in the first conjunct, or the indexing is rejected as out of range.
3. **The verifier and the tests rejected wrong statements — theirs to
   keep honest, not the library's.** Among the statements that did not
   survive: the meet's direction and the hull's branch conditions in
   `ranges.dfy`; a monotonicity lemma for the binary searches that held
   in one direction only; `Encloses` for an operand with reversed
   endpoints; `StoreCanonical` without its range precondition; a
   canonical range called valid for `(a, a)`. The worked examples then
   caught a range written `Closed(0, 10)` where a half-open one was meant
   — closed neighbours overlap at their shared endpoint, which is exactly
   why touching neighbours of a `RangeMap` must differ in openness there.
   The tests caught mistakes on their own side too, and the library was
   right each time: the driver's `py` op also wrote to `x`; the Go side
   rejected `[a, a)`, which the constructors accept; an 8-bit clamp was
   applied after the conversion to `int8`; a fixed-trace interpreter read
   the wrong argument; and three expectations computed by hand were wrong
   — in the regression test, the size of `(-2, +inf)` over `int` and the
   closed end a fragment keeps; in a wrapper's witness test, the sum of
   two vectors.
4. **A verified model deserves mutation testing, and the survivor
   explains itself.** Twelve bugs were seeded into the seven Go packages,
   one to four per package, at the places the proofs are about (`span`
   dropping a present upper bound, `Add` stopping one node early, `Query`
   taking the wrong fringe node, `Put` accepting the slot past the
   dimension, `Axpy` doing nothing when the operand is the receiver,
   `IsConnected` rejecting touching endpoints, `Len` off by one,
   `RangeContaining` missing a point just past an open upper bound,
   `Put`'s bubble running the other way, `connectedWindow` excluding
   touching entries, `subtract` taking the wrong endpoint openness), each
   restored afterwards. Eleven fail their differential test. The twelfth
   — `Put`'s bubble comparing `>= 0` instead of `> 0` — is equivalent,
   and the proof says why: by `StepPieceOrder` no fragment's lower bound
   equals the operand's, so the two conditions never differ.
5. **go2lean: check the oracle first.** Each range wrapper of this phase
   states its expected answers by integer arithmetic on the endpoints
   (`verification/go2lean/rangekinds`). Before go2lean ran, every wrapper
   package of this phase got a `TestSpecsHold` that compares each spec
   oracle with the library on a small, exhaustive window. It rejected
   four oracles that were wrong while the library was right: a span holds
   what either input holds (it is the smallest range enclosing both, gap
   included); "empty" means holding no integer (`Range.IsEmpty` is
   endpoint equality — `(a, a+1)` and `(−inf, min)` hold none and are
   stored); `Equal` goes by kind and both ends (it compares only the
   bounds present); and `Put`'s fragments are decided by integers (they
   are decided by bounds, where closed beats open: `[a, b]` minus `(a,
   b]` leaves `[a, a]`, and minus `[a, b)` leaves `[b, b]`). go2lean then
   reported 11 counterexamples on the first run, every one against the
   harness or its own model and none against the library: a helper that
   panicked on inputs its callers never pass; six specs that did not say
   what a dimension outside 1..64 returns; three over a domain built on
   `unsafe.Sizeof`, which go2lean does not model; and an overflow at the
   type's minimum in a wrapper's own ordering check. Each cause was fixed
   — and two of the six were then reported again, for a reason that is
   go2lean's and stands (§5).
6. **go2lean's mutation pass measures the wrapper, and a shared helper blinds
   it.** The pass mutates the wrapper package's own functions — the targets of
   its properties — not Pluto's code, and checks that each spec sees the
   change. Where a function and its spec oracle called the same helper
   (`valueOf`, `in`, `built`, `bothValid`, …), a mutant changed both
   consistently and was invisible. Every wrapper of this phase now keeps the
   two apart: a function that has nothing to do returns a fixed answer, and
   only its spec knows the oracle. `TestWrapperOraclesAreSeparate`
   (`verification/go2lean/rangekinds/oracle_separation_test.go`) enforces it:
   in all seven wrappers no helper is reachable from both a function under
   test and a spec.
7. **Delegating the models did not pay.** The first attempts at the
   `fenwick_tree`, `segment_tree` and `sparse_vector` models were drafted by
   subagents; none had finished when the session that started them ended. The
   `fenwick_tree` and `segment_tree` drafts on disk carried three and six
   solver timeouts, the `sparse_vector` draft had never been written, and
   each had to be re-derived to be trusted. The models that verified were
   written where the solver's answers could be read.

## 4. Verification-Cost Profile (the nine Phase 7 Dafny files)

Each file verified alone, as `make dafny` runs it, under the default limit of
30 s per condition; a quiet host (load average 2–4).

| File | Conditions | Slowest condition | Solver total |
|---|---|---|---|
| `specs/common.dfy` (shared; gained `ThreeWayOrder`, `NaturalOrder`) | 21 | 0.2 s | 1 s |
| `dafny/ranges.dfy` | 602 | 5.3 s | 57 s |
| `dafny/range_set.dfy` | 2,558 | 6.9 s | 201 s |
| `dafny/range_map.dfy` | 1,571 | 7.0 s | 159 s |
| `dafny/binary_search_st.dfy` | 168 | 3.0 s | 16 s |
| `dafny/fenwick_tree.dfy` | 387 | 0.1 s | 7 s |
| `dafny/segment_tree.dfy` | 1,154 | 0.1 s | 28 s |
| `dafny/sparse_vector.dfy` | 94 | 0.1 s | 2 s |
| `dafny/phase7_driver.dfy` | 327 | 4.9 s | 26 s |
| **Phase 7 total** | **6,882** | 7.0 s | 497 s |

The heaviest conditions of the phase are in `range_map.dfy` and
`range_set.dfy`, each more than four times inside the limit. One was lowered
during the phase: `binary_search_st.dfy`'s `Range` took 11 s as a single
condition, and the file's slowest condition fell to 3 s once its assertions
were split (`{:vcs_split_on_every_assert}`); cutting `PutSeams` in
`range_map.dfy` into one lemma per seam took that file's slowest condition
from 8 s to under 2 s (its slowest is now a worked example's).

## 5. Not Proved, and Not Claimed

- **The models are not the Go code.** Dafny proves the models; the differential
  tests are what tie each model to its package. They cover every operation of
  each package on randomized traces and compare every answer, but a trace is
  not a proof of the link.
- **No Gobra proof** exists for any Phase 7 package. None was attempted.
- **go2lean is search, not proof.** Two of its reports on `sparse_vector` are
  open model gaps, recorded in `verification/manifests/sparse_vector.json`
  under `known_spurious_counterexamples` and never counted as passes: it does
  not model `maps.Copy` ("call to maps.Copy ignored (no result, effects not
  modelled)"), so in its model `Clone` comes back empty and the receiver's
  share of `Plus` is unconstrained. The inputs it reported give `(true, 1, 1)`
  and `[-8, 6, 4, 6, 6, 0, 0]` on the real code (`TestGo2leanWitnesses`); the
  Dafny model proves both unconditionally. `Scale` translates `partial` for the
  same reason, though no report of it stands.
- **Not modelled, per package** (each also listed in the package's manifest
  and README): `binary_search_st` — `Keys`, `Clone`, `PutIter`, `RangeOf`,
  `String`, `StringFunc`, the JSON methods; `fenwick_tree` and `segment_tree` —
  the JSON methods, `Lock`/`Unlock`; `sparse_vector` — `Each`, `String`,
  `Lock`/`Unlock`; `ranges` — `ContainsAll`, the comparator accessors, and
  unsigned wrapping of `Distance` outside the signed range; `range_set` —
  `SubRangeSet`, `Complement`, `Span`, `Equal`, `Clone`, `Clear`, `All`;
  `range_map` — `SubRangeMap`, `Clone`, `Equal`, `Clear`, `Entries`, the nil
  receiver, and an empty operand.
- **The discrete-domain configurations are not modelled** for `range_set` and
  `range_map`: both are proved as `NewRangeSetFunc` and `NewRangeMapFunc` build
  them, where `canonical()` is the identity. `ranges`' `Canonical` and the
  domain operations are proved, and the differential test runs the
  `ContiguousSet` of a canonical range over a small domain and over Go's signed
  8-bit domain — but the coalescing of successor-adjacent ranges that the two
  sets perform under a domain is not.
- **Integer overflow is not modelled** for `fenwick_tree`, `segment_tree` and
  `sparse_vector`: the models' integers are unbounded.
- **Panic contracts and nil tolerance are pinned, not proved**: 28 panic sites
  by `TestPhase7ArraysRangesAndFenwickRegressions`.
- **No complexity bound is proved** for any Phase 7 package.
- **Lint is not claimed** (criterion 6).

## 6. Carried Forward

- **Hardening `string_sort.dfy` and `quick_sort.dfy`** (Phase 4, §3.9–3.11 of
  the Phase 6 report): both pass within the default limit in this run; the
  treatment `binary_search_st.dfy`'s `Range` received here is the one to give
  them.
- **The discrete-domain `range_set` and `range_map`**: under a domain,
  `adjacent(a, b)` becomes "successor-adjacent after canonicalisation", which
  is where the packages' own tests have the subtlest cases
  (`TestRangeSetDiscreteRemoveAtMaximumStoresNoEmptyRange`,
  `TestRangeMapDiscretePutAtMaximumStoresNoEmptyEntry`). The generic lemmas of
  `range_set.dfy` are parametrized by `strict`, not by an adjacency relation;
  making them parametric in `adjacent` is the natural next step.
- **go2lean's `maps.Copy` gap** (§5) lifts only upstream.
- **The Phase 7 models' heaviest conditions** are each under a quarter of the
  limit on a quiet host; the two heaviest are `PiecesStored` in `range_set.dfy`
  (6.9 s) and the worked examples of `range_map.dfy` (7.0 s).
- **`verification/` tooling and CI** now cover Phases 1–7: 37 Dafny files, 28
  go2lean packages, the wrapper self-checks in `make regressions`.

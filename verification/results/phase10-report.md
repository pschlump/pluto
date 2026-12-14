# Phase 10 Verification Report and Gate Status (`verify/phase-10-cuckoo-sets-and-views`)

Date: 2026-12-12
Branch: `verify/phase-10-cuckoo-sets-and-views` (cut from Phase 9's `1d47e89`, in
the same worktree)
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, go2lean `v0.1.3`, elan `4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, sbt `2.1.2`

## 1. Phase 10 Summary & Gate Status

**Gate status: PASS** across all seven Phase 10 packages (`cuckoo`,
`hash_set`, `set_view`, `set_util`, `map_util`, `iter_util`, and `g_lib`),
bringing the total formally verified Pluto packages to **49** (Phases 1–10).

Measured, not assumed: a full `make -C verification all` run — manifests,
regressions, Dafny, the differential tests, go2lean, Gobra — on the final
tree of this phase exited 0 in 17 min 34 s. All
56 Dafny files and all 11 Gobra
targets report `0 errors`, with no timeouts and no warnings
(21,871 verification conditions in Dafny, 2,811 of them in
this phase's eight files). All 34 Go test packages of
`verification/` pass. go2lean ran on all 42 wrapper
packages; the seven of this phase report 0 counterexamples and 0 moot/stuck
across 140 properties, and the only counterexample reports anywhere are the
9 already documented as model artefacts in Phases 4, 5, and 7. No
production Go source of the seven packages changed in this phase: every
path touched is under `verification/`, the seven packages' `README.adoc`,
the CI workflow, and `docs/formal-proof-todo.adoc`.

Phase 10 covers 3,292 lines of non-test Go: `cuckoo` (1,212), `hash_set`
(797), `set_view` (203), `set_util` (80), `map_util` (88), `iter_util`
(367), and `g_lib` (545). All three verification routes are used:

1. **Dafny `4.11.0` + pinned Z3 `4.16.0`** (seven package models, verified
   CLI driver `phase10_driver.dfy`, and Go differential suite
   `phase10_diff_test.go`) proving total correctness and algorithmic
   invariants across all seven packages.
2. **Gobra `v26.09` + pinned Z3 `4.16.0`** proving separation-logic slice
   and heap ownership for the two planned Phase 10 pointer/rollback targets:
   `gobra/cuckoo/cuckoo.gobra` (kick-chain rollback & 128-entry first-write
   buffer ownership) and `gobra/set_view/set_view.gobra` (live write-through
   `MutableView` ownership & predicate enforcement), each backed by a Go
   differential test.
3. **`go2lean v0.1.3` + Lean `4.35.0`** direct-source bounded and exhaustive
   search across all seven packages (`cuckoo_int`, `hash_set_int`,
   `set_view_int`, `set_util_int`, `map_util_int`, `iter_util_int`,
   `g_lib_int`), each guarded by `TestSpecsHold` and
   `TestWrapperOraclesAreSeparate`.

Gate criteria:

1. **Zero verifier errors.** All 56 Dafny files and all
   11 Gobra targets report `0 errors`, with no timeouts
   and no warnings. Zero escape hatches (`manifest_test.go`).
2. **All Go tests pass**, including 49 packages' worth of SHA-256 manifests,
   all seven Phase 10 Dafny differential suites, both Phase 10 Gobra
   differential tests, Phase 10 regressions, all go2lean self-checks, and
   `TestWrapperOraclesAreSeparate`.
3. **SHA-256 manifests** exist for all 49 packages.
4. **All seven newly verified packages** have a `== Formal Verification`
   section in their `README.adoc`.
5. **Regressions** for nil/zero-value reads, documented panics, NaN/inverted
   thresholds, `cuckoo` pathological collision rollback, `map_util.UniqueIndex`
   `go2lean` model-gap witness inputs, `iter_util` 0-pull guarantees, and
   `g_lib` unfused-FMA `CCW(a, b, b) == 0` / NaN / inverted `RectHV` edges
   are pinned in `verification/phase10_regressions_test.go`.
6. **`gofmt -l .` is empty over the whole repository, `go vet ./...` is
   clean** inside `verification/`, the Pluto root module still has no
   `go.sum`, and all seven root Go package test suites pass. As in Phases
   8–9, `golangci-lint 2.13.1` cannot typecheck under host Go `1.27.4` and
   is not claimed.

## 2. Phase 10 Package Verification Matrix

| Package | Unbounded model (Dafny `4.11.0` + Z3 `4.16.0`) | Separation logic (Gobra `v26.09` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search |
|---|---|---|---|---|
| `cuckoo` | `cuckoo.dfy`: **905/905** (0.4 s) | `gobra/cuckoo/cuckoo.gobra`: **0 errors** (26 s; slice ownership & exact rollback on kick-limit failure) | `TestPhase10CuckooDiff` (4 deterministic + 12 randomized traces, full slot/counter/Scan snapshots) + `TestGobraCuckooRollbackAndDifferential` | **7/7** specs hold; 27 props (15 `no_panic`, 5 `no_hang`, 7 `postcondition`), 11/27 exhausted; 23/30 mutants; 0 counterexamples (~24–36/2000 out-of-fuel on 256-slot scans, 0/20 reruns loop) |
| `hash_set` | `hash_set.dfy`: **973/973** (0.4 s) | N/A (backed by flat-slice `hash_grow`) | `TestPhase10HashSetDiff` (algebra, 5 relations, zero-value adoption, self-aliasing + 8 randomized traces) | **7/7** specs hold; 27 props (15/5/7), 11/27 exhausted; 21/28 mutants; 0 reports |
| `set_view` | `set_view.dfy`: **439/439** (0.3 s) | `gobra/set_view/set_view.gobra`: **0 errors** (4.3 s; live write-through `MutableView` ownership & domain enforcement) | `TestPhase10SetViewDiff` (all 4 algebraic views + Wrap & Filter `MutableView`) + `TestGobraSetViewDifferential` | **5/5** specs hold; 24 props (14/5/5), 14/24 exhausted; 20/25 mutants; 0 reports |
| `set_util` | `set_util.dfy`: **265/265** (0.1 s) | N/A (stateless slice iterators) | `TestPhase10SetUtilDiff` (empty, multi-dim, early-stop `Cartesian` & `PowerSet`) | **4/4** specs hold; 12 props (7/1/4), 9/12 exhausted; 36/62 mutants; 0 partial notes; 0 reports |
| `map_util` | `map_util.dfy`: **100/100** (0.1 s) | N/A (stateless map functions) | `TestPhase10MapUtilDiff` (`UniqueIndex` distinct/duplicate + 4-way `Difference`) | **2/2** specs hold on `Difference`/`DifferenceFunc`; 9 props (5/2/2), 1/9 exhausted; 27/33 mutants; 0 reports (`UniqueIndex` omitted: opaque `immutable` bound method values) |
| `iter_util` | `iter_util.dfy`: **51/51** (2.5 s) | N/A (stateless combinators & cursor) | `TestPhase10IterUtilDiff` (all combinators/consumers, pull counts for `Take`/`Only`, scripted `Peeking` traces) | **7/7** push-iterator specs hold; 21 props (11/3/7), 11/21 exhausted; 19/20 mutants; 0 reports |
| `g_lib` | `g_lib.dfy`: **35/35** (0.1 s) | N/A (pure stateless utilities) | `TestPhase10GLibDiff` (slice/math utilities + exact-coordinate `Point2D`/`RectHV`) | **8/8** slice/int specs hold; 20 props (10/2/8), 18/20 exhausted; 2/2 mutants; 0 partial notes; 0 reports |

Shared Phase 10 driver: `verification/dafny/phase10_driver.dfy` (**43/43**
verified, slowest 0.8 s).

## 3. Notable Engineering Findings from Phase 10

### 3.1 Solver lessons (Dafny 4.11 & Gobra v26.09 + Z3 4.16)

- **Opaque `IsPow2` & `ThresholdsValid` (`cuckoo.dfy`).** Keeping recursive
  `IsPow2` and nonlinear threshold arithmetic `(growNum * size) / growDen`
  opaque (with targeted lemmas `Pow2Gt256Half` and `ThresholdsValidUpdate`)
  dropped `cuckoo.dfy`'s slowest condition from 20 s to 0.4 s.
- **Avoid heap-dependent functions and `exists` alternations inside Gobra
  quantifiers (`gobra/cuckoo/cuckoo.gobra`).** Putting `exists k :: saved[k].pos == q`
  or a heap-reading `savedPosSet(saved, 0, nSaved)` inside `forall q` hung
  Viper's Silicon backend. Passing a pure ghost position sequence `ps seq[int]`
  with pure `posSet(ps)` (zero heap reads) verified the entire 128-kick
  placement and rollback proof cleanly in 26 s.
- **Boogie `MaxHolesLambdaLifter` bug on `bv64` casts inside lambdas
  (`phase10_driver.dfy`).** Putting `(ModPos(x.k, 4) as bv64) << 4` inside an
  anonymous lambda triggered an internal Boogie crash (`0bv57 ++ 4bv7`);
  naming the helper as a top-level function avoided it cleanly.
- **Real-number square positivity (`g_lib.dfy`).** Proving `x * x == 0.0 <==> x == 0.0`
  for `real` via `(x * x) * (1.0 / x) == x` proved `RealSqProps` and
  `RectDistanceOptimal` in 0.1 s.

### 3.2 Seeded-bug mutation check (28/28 killed)

28 realistic bugs were planted one at a time across all seven Go packages
(6 in `cuckoo`, 4 in `hash_set`, 4 in `set_view`, 3 in `set_util`, 3 in
`map_util`, 4 in `iter_util`, 4 in `g_lib`). The first pass killed 25/28 and
exposed three test blind spots:

1. `ck_no_hysteresis` (dropping `shrinkAt = growAt / 2` in `cuckoo`): the
   trace only inspected `Len`/`Capacity` after 5 deletes (below both clamped
   and unclamped thresholds). Inspecting `L` after each individual delete
   killed it.
2. `iu_only_two` (`if count == 2` in `iter_util.Only`): our test only checked
   the returned `(val, ok)` without counting how many items `Only` pulled.
   Checking `Only`'s pull count (2 vs. 3 on a 3-element sequence) killed it.
3. `gl_rect_open_xmax` (`p.X < r.Xmax` in `g_lib.RectHV.Contains`): no test
   point lay on the closed `Xmax` boundary. Adding `(5, 3)` on `[0,5]x[0,5]`
   killed it.

All **28/28** mutants were killed after closing those three gaps, and `git diff`
confirmed every production Go file was restored cleanly.

### 3.3 `go2lean` findings and model gaps

- In `set_util_int`, `go2lean` immediately caught two unbounded helper bugs in
  our own wrapper (`capSlice` panicking on negative `max` and `specPow2`
  running out of fuel on huge `n`) — fixed before final search, leaving
  `set_util_int` 12/12 clean with 0 partial notes.
- In `map_util_int`, a probe of `UniqueIndexFunc` hit `go2lean v0.1.3`'s
  opaque bound-method-value gap (`lookup$bound` / `getOrAdd$bound` inside
  `immutable/hashIndex`), yielding two spurious reports at trials 0 and 5.
  Both witness inputs are pinned on real Go in `phase10_regressions_test.go`
  (passing with zero panic and exact answers), and `map_util_int` focuses on
  `Difference` and `DifferenceFunc` (2/2 specs clean, 27/33 mutants killed).
- In `cuckoo_int`, 24–36/2000 random trials hit step fuel on 256-slot table
  scans (0/20 reruns loop; 0 counterexamples; `float64` threshold helpers are
  havoc).

## 4. Verification-Cost Profile (Phase 10 Dafny & Gobra files)

| File | Verifier | Conditions / Status | Slowest condition | Solver total |
|---|---|---|---|---|
| `dafny/cuckoo.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 905 verified, 0 errors | 0.4 s | 52 s |
| `dafny/hash_set.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 973 verified, 0 errors | 0.4 s | 75 s |
| `dafny/set_view.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 439 verified, 0 errors | 0.3 s | 26 s |
| `dafny/set_util.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 265 verified, 0 errors | 0.1 s | 7 s |
| `dafny/map_util.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 100 verified, 0 errors | 0.1 s | 3 s |
| `dafny/iter_util.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 51 verified, 0 errors | 2.5 s (`DrainWithPeeks`) | 4 s |
| `dafny/g_lib.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 35 verified, 0 errors | 0.1 s | 1 s |
| `dafny/phase10_driver.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 43 verified, 0 errors | 0.8 s (`RunCuckoo`) | 3 s |
| **Phase 10 Dafny subtotal** | | **2,811 verified, 0 errors** | **2.5 s** | **171 s** |
| `gobra/cuckoo/cuckoo.gobra` | Gobra `v26.09` + Z3 `4.16.0` | 0 errors | — | 26 s |
| `gobra/set_view/set_view.gobra` | Gobra `v26.09` + Z3 `4.16.0` | 0 errors | — | 4.3 s |

## 5. What Phase 10 Does Not Prove

- **Random-seeded `hash/maphash` values** (`cuckoo.NewHashTab`, `hash_set.NewHashSet`, `map_util.UniqueIndex`).
- **Nil/zero-value read-only containers and documented panics** (pinned in `verification/phase10_regressions_test.go`).
- **IEEE-754 `float64` rounding, NaN/±Inf propagation, and `math.FMA` contraction** in `g_lib/point2d.go` (scheduled for Phase 27) and `cuckoo` threshold floats (modelled as exact rationals in Dafny; havoc in `go2lean`; NaN/inverted cases pinned in regressions).
- **Signed-`int` overflow** in `cuckoo/scan.go:102` (`pos + count` when `pos > 0` and `count` is near `math.MaxInt`, same pattern as `hash_grow/scan.go`) and `g_lib`'s `Abs(MinInt)`/`Pow`.
- **Go runtime / stdlib reflection & coroutine internals**: `iter.Pull` coroutine scheduler, `g_lib.Remove` (`reflect.DeepEqual`), `FormatSorted`, `SortSlice`, `Ptr`, `DistanceTo` (`math.Sqrt`), `String`/`Dump`/`json.go`.
- **Probabilistic cuckoo load thresholds and amortized complexity bounds**, and **thread-safe twins** (`cuckoo_ts`, `hash_set_ts` — scheduled for Phase 37+).

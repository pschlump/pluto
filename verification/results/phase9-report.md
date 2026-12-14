# Phase 9 Verification Report and Gate Status (`verify/phase-09-chained-and-probing-hashes`)

Date: 2026-12-12
Branch: `verify/phase-09-chained-and-probing-hashes` (cut from Phase 8's `21c0e8b`, in
the same worktree)
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, go2lean `v0.1.3`, elan `4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, sbt `2.1.2`

## 1. Phase 9 Summary & Gate Status

**Gate status: PASS** across the four Phase 9 packages (`hash_tab`,
`hash_tab_dll`, `hash_tab_bt`, and `hash_grow`), bringing the total
formally verified Pluto packages to **42** (Phases 1–9).

Measured, not assumed: a full `make -C verification all` run — manifests,
regressions, Dafny, the differential tests, go2lean, Gobra — on the final
tree of this phase exited 0 in 14 min 43 s. All
48 Dafny files and all 9 Gobra
targets report `0 errors`, with no timeouts and no warnings
(19,060 verification conditions in Dafny, 2,465 of them in
this phase's six files). All 25 Go test packages of
`verification/` pass. go2lean ran on all 35 wrapper
packages; the four of this phase report 0 counterexamples, 0 out-of-fuel,
and 0 moot/stuck across 156 properties, and the only reports anywhere are
the 9 already documented as model artefacts in Phases 4, 5 and 7. No
production Go source of the four packages changed in this phase: every
path touched is under `verification/`, the four packages' `README.adoc`,
the CI workflow, and `docs/formal-proof-todo.adoc`.

Phase 9 covers 3,347 lines of non-test Go: `hash_tab` (723), `hash_tab_dll`
(751), `hash_tab_bt` (716), and `hash_grow` (1,157). All three verification
routes are used:

1. **Dafny `4.11.0` + pinned Z3 `4.16.0`** (shared `hash_specs.dfy`, four
   table models, verified CLI driver `phase9_driver.dfy`, and Go differential
   tests `phase9_diff_test.go`) proving generic equivalence-class refinement
   and total correctness across all four packages, including full bucket/slot
   layout equivalence.
2. **Gobra `v26.09` + pinned Z3 `4.16.0`** (`gobra/hash_tab/hash_tab.gobra`
   + `gobra/hash_tab/diff_test.go`) proving separation-logic pointer
   ownership of `hash_tab`'s singly linked `bucketNode` chains, whole-table
   disjoint bucket ownership, and deep-copy `Clone` heap separation.
   (`hash_tab_dll` delegates its buckets to `pluto/dll`, whose doubly linked
   pointer ownership is proved in Phase 3's `gobra/dll/dll.gobra`;
   `hash_tab_bt` delegates to `pluto/binary_tree`, whose heap pointer proof
   is scheduled for Phase 14; `hash_grow` uses flat value slices with no
   linked pointers.)
3. **`go2lean v0.1.3` + Lean `4.35.0`** direct-source bounded and exhaustive
   search across all four packages (`hash_tab_int`, `hash_tab_dll_int`,
   `hash_tab_bt_int`, `hash_grow_int`), each guarded by `TestSpecsHold` and
   `TestWrapperOraclesAreSeparate`.

Gate criteria:

1. **Zero verifier errors.** All 48 Dafny files and all
   9 Gobra targets report `0 errors`, with no timeouts
   and no warnings. No proof uses `assume`, `trust`, `decreases _`, `sorry`,
   `axiom`, `expect`, or `{:axiom}` (enforced by `manifest_test.go`).
2. **All Go tests pass**, including 42 packages' worth of SHA-256 manifests,
   all four Phase 9 Dafny differential suites, the Gobra `hash_tab`
   differential test, the Phase 9 regressions, all go2lean wrapper
   self-checks, and `TestWrapperOraclesAreSeparate`.
3. **SHA-256 manifests** exist for all 42 packages
   (`verification/manifests/{hash_tab,hash_tab_dll,hash_tab_bt,hash_grow}.json`).
4. **All four newly verified packages** have an updated `== Formal Verification`
   section in their `README.adoc` stating what was proved, by which route,
   and what was not.
5. **Regressions** for nil/zero-value read tolerance, documented panics,
   `NaN`/`±Inf`/non-positive saturation defaults, `DeleteFound(nil)`
   tolerance, and `UpsertFunc` panic-atomicity on a 100%-full table are
   pinned in `verification/phase9_regressions_test.go`.
6. **`gofmt -l .` is empty over the whole repository, `go vet ./...` is
   clean** inside `verification/`, the Pluto root module still has no
   `go.sum`, and the four packages' own test suites pass. As in Phase 8,
   `golangci-lint 2.13.1` cannot typecheck under host Go `1.27.4` ("export
   data version 5 is greater than maximum supported version 4"), so lint
   results for the new Go under `verification/` are **not claimed**.

## 2. Phase 9 Package Verification Matrix

| Package | Unbounded model (Dafny `4.11.0` + Z3 `4.16.0`) | Pointer ownership (Gobra `v26.09` + Z3 `4.16.0`) | Go differential test vs. Pluto | `go2lean v0.1.3` direct-source search |
|---|---|---|---|---|
| `hash_tab` | `hash_tab.dfy`: **159/159** (0.4 s) + shared `hash_specs.dfy` (**394/394**, 0.8 s) | `gobra/hash_tab/hash_tab.gobra`: **0 errors** (10.3 s; acyclic `Chain`, disjoint `Table`, `NewHashTab`, `Insert`, `Search`, `Delete`, `Truncate`, disjoint `Clone`) | `TestPhase9HashTabDiff` (3 deterministic + 16 randomized traces, full bucket layout snapshots) + `TestGobraHashTabDifferential` | **9/9** specs hold; 37 properties (20 `no_panic`, 8 `no_hang`, 9 `postcondition`), 25/37 exhausted; 27/35 wrapper mutants killed; 0 reports |
| `hash_tab_dll` | `hash_tab_dll.dfy`: **479/479** (0.6 s) + `hash_specs.dfy` | bucket list pointer ownership in Phase 3's `gobra/dll/dll.gobra` | `TestPhase9HashTabDllDiff` (2 deterministic handle-lifecycle traces + 16 randomized traces with `Search` → replace → `GetData` → `DeleteFound`) | **9/9** specs hold; 37 properties (21 `no_panic`, 7 `no_hang`, 9 `postcondition`), 22/37 exhausted; 31/40 wrapper mutants killed; 0 reports |
| `hash_tab_bt` | `hash_tab_bt.dfy`: **478/478** (0.3 s) + `hash_specs.dfy` | deferred to Phase 14 (`binary_tree` pointer proof) | `TestPhase9HashTabBtDiff` (2 deterministic single-/multi-bucket BST traces covering all four delete shapes + 16 randomized traces) | **9/9** specs hold; 38 properties (21 `no_panic`, 8 `no_hang`, 9 `postcondition`), 22/38 exhausted; 63/71 wrapper mutants killed; 0 reports |
| `hash_grow` | `hash_grow.dfy`: **931/931** (0.5 s) + `hash_specs.dfy` | N/A (flat value slices, no linked heap pointers) | `TestPhase9HashGrowDiff` (7 deterministic traces covering hash-0 remap, 100%-full wraparound backward shift, `gap > hf && home == gap`, power-of-two mask, forced growth via `Insert`/`Upsert`/`GetOrInsert`/`UpsertFunc`, panic-atomicity, `Scan` cursors & stale-gen restarts + 24 randomized traces) | **11/11** specs hold; 44 properties (24 `no_panic`, 9 `no_hang`, 11 `postcondition`), 24/44 exhausted; 46/66 wrapper mutants killed; 0 reports |

Shared Phase 9 driver: `verification/dafny/phase9_driver.dfy` (**24/24**
verified, slowest 0.6 s), using a keyed value `KV(k, v)` with key-only
equality/ordering so satellite payload replacement, `Upsert` old-value
return, `GetOrInsert` non-overwrite, `UpsertFunc` updates, and `hash_tab_dll`
handle `GetData` across replacement are exercised directly against Go.

### What each proof establishes

**`hash_specs.dfy`** (394 conditions). Reusable generic theory for all four
table models: equivalence relations (`IsEq`), hash agreement (`Agrees`,
`Keying`), opaque first-match index (`IndexOf`, `IndexOfSpec`, `IndexOfIs`),
equivalence-class lookup (`Find`, `Has`, `Distinct`, `LastEq`), multi-bucket
flattening (`Flatten`, `Placed`, `HasBucket`, `FindBucket`, `DistinctUpdate`,
`InsertLaw`, `RemoveBucketLaw`), finite-set cardinality equivalence
(`ClassesEqual`, `ClassesCount`), and shared selection/walk lemmas
(`Elements`, `Select`, `Marked`, `DeleteFuncPost`, `PairsOf`, `NumCalled`).

**`hash_tab.dfy`** (159 conditions) and **`gobra/hash_tab/hash_tab.gobra`** (0 errors).
In Dafny: generic chained table preserving `Distinct`, `Placed`, and exact
`length`; `Insert` replaces in place or prepends at the chain head; `Delete`
unlinks the matching element; `Equal` holds iff both tables hold the same
equivalence classes; `Clone` is independent; `InsertSlice`/`InsertIter`/
`DeleteSlice`/`DeleteFunc` match sequential application; `Walk`/`All`/`Values`
visit bucket order newest-first with exact call count `NumCalled`. In Gobra:
acyclic singly linked `bucketNode` ownership (`Chain`), pairwise-distinct
non-nil bucket heads, exact table length sum (`sumSeq`), and separate heap
ownership `Table(ht) && Table(res)` across `Clone`.

**`hash_tab_dll.dfy`** (479 conditions). Parallel value and node-identity
sequences (`buckets`, `ids`, `nextId`) modelling live `*dll.DllElement[T]`
handles: `Search` returns a live `Handle(id, data)`; `Insert` replacement
keeps `ids` and `nextId` unchanged so every live handle stays valid and the
replaced handle's `GetData(id)` immediately observes the new payload;
`DeleteFound(id)` locates the bucket by hashing `GetData(id)`, splices that
handle out, retires `id`, leaves every other handle live with unchanged data,
and satisfies the store removal law (`HandleSurvivesReplace`).

**`hash_tab_bt.dfy`** (478 conditions). Algebraic BST per bucket under an
opaque `StrictWeakOrder(cmp)` with point transitivity lemmas (`CmpRefl`,
`CmpSym`, `CmpLtLe`, `CmpLeLt`, `CmpEqTrans`): every bucket's `InOrder(t)`
is strictly ascending under `cmp`; `TreeSearch` matches `Find`; `TreeInsert`
replaces in place preserving tree shape on `cmp == 0`; `TreeDelete` handles
leaf, one-child, and two-children in-order successor promotion
(`TreeDeleteMin` proving `InOrder(t) == [m] + InOrder(t1)`); `Clone`
rebuilds each bucket via `TreeFromSeqSorted` producing identical sorted
sequences; `Walk`/`All`/`Values` visit ascending within each bucket.

**`hash_grow.dfy`** (931 conditions). Open addressing with linear probing:
- `HashOf` maps raw hash `0` to `1`, preserving key agreement and ensuring
  `hashes[i] == 0 <==> slots[i].None?`.
- `IsPow2BitTrick` (`bv64` constant-shift induction) + `MaskIsMod` prove
  Go's `home()` power-of-two mask optimization (`rh & (size - 1) == rh % size`).
- `NoHole` (quantified directly over slot index `k` using pure linear cyclic
  distance `Dist`) guarantees every slot strictly between an element's home
  and its actual slot is occupied, giving `Probe`/`Search` completeness.
- `DeleteAt` (backward-shift deletion) proves the exact geometric equivalence
  `!InProbeRange(gap, hf, home) <==> Dist(home, gap, size) < Dist(home, hf, size)`,
  maintains the single-hole invariant `NoHoleExcept`, proves full `NoHole`
  on exit (`DeleteExitGeometry`), and proves termination **even on a 100%-full
  table** via lexicographic measure `(TotalDist(slots, hashes), Rem(hf, gap, size))`
  (every shift strictly lowers `TotalDist`; every non-shift steps `hf` closer
  to `gap`).
- `Grow` doubles `size`, re-inserts all live elements in old index order
  preserving every class, bumps `generation`, and leaves `length < size` so
  a full-table retry in `Insert` or `PlaceNew` always succeeds on the next step.
- Single-probe `Upsert`, `GetOrInsert`, `Remove`, `UpsertFunc`, plus
  `UpsertFuncMayAbort` proving panic-atomicity (callback abort leaves
  `slots`, `hashes`, `size`, `length`, and `generation` completely unchanged).
- `Scan` proves cursor packing/unpacking (`CursorRoundTrip`), default count
  10, out-of-range safety, stale-generation restart at 0
  (`ScanRestartsOnStaleGen`), and exact full coverage on a quiescent table
  (`ScanFullCoverage`).

## 3. Notable Engineering Findings from Phase 9

### 3.1 Solver lessons (Dafny 4.11 + Z3 4.16)

Three structural techniques eliminated every solver timeout in Phase 9,
keeping all 2,465 conditions at ≤ 0.8 s:

- **Opaque `StrictWeakOrder` + point transitivity lemmas (`hash_tab_bt.dfy`).**
  Exposing a 3-variable transitivity quantifier `forall x, y, z :: cmp(x, y) <= 0 && cmp(y, z) <= 0 ==> cmp(x, z) <= 0`
  alongside sequence concatenation caused `TreeSearchSpec` and
  `TreeDeleteSpec` to time out at 20 s. Making `StrictWeakOrder` `{:opaque}`
  and calling point lemmas (`CmpSym`, `CmpLtLe`, `CmpLeLt`, `CmpEqTrans`)
  dropped the slowest condition in `hash_tab_bt.dfy` to 0.3 s.
- **Slot-index quantification over linear `Dist` (`hash_grow.dfy`).**
  Quantifying `NoHole` over probe offset `d` with `slots[(home + d) % n]`
  gave triggerless `%` quantifiers (19 warnings, 28 timeouts). Quantifying
  over slot index `k` directly with `Dist(hashes[i] % n, k, n) < Dist(hashes[i] % n, i, n)`
  and trigger `{:trigger slots[i], slots[k]}` eliminated all 19 warnings and
  all 28 timeouts — including full `DeleteAt` backward-shift verification
  in under 0.5 s.
- **Extracting post-loop quantifier reasoning (`DeleteFuncPost`).** Moving
  the post-loop equivalence between `Marked` and `Select` out of `DeleteFunc`
  dropped `hash_tab.dfy`'s slowest batch from 16.3 s to 0.3 s.
- **`{:induction false}` on `ModUnique` and constant shifts on `bv64`.**
  Automatic induction on `nat` with nonlinear `*`/`%` timed out; adding
  `{:induction false}` made `ModUnique` instant, and replacing variable
  `1 << k` shifts with constant `>> 1` induction (`IsPow2Bv`) verified
  `IsPow2BitTrick` + `MaskIsMod` in 0.6 s.

### 3.2 Seeded-bug mutation check (25/25 killed)

25 plausible bugs were seeded one at a time into the four Go packages
(5 in `hash_tab`, 5 in `hash_tab_dll`, 5 in `hash_tab_bt`, 10 in
`hash_grow`) and tested against `phase9_diff_test.go`. The first pass killed
22/25 and exposed **three genuine test blind spots**:

1. `dll_clone_reverse` (reversing bucket order in `hash_tab_dll.Clone`):
   our `CL` trace op had checked `Equal` (order-independent) without
   snapshotting `dup`'s bucket layout. Adding `dupSnap` to `CL` killed it.
2. `bt_equal_true` (`Equal` returning `true` on a miss): our traces only
   called `Equal` on identical tables or tables of different lengths (caught
   by the length shortcut before the loop). Adding `EQS` (same-length tables
   with a differing key) killed it.
3. `grow_probe_wrap_ge` (`home >= gap || home <= hf` in `inProbeRange` when
   `gap > hf`): this bug only triggers when backward-shift wraps past
   `size - 1` to `0` AND the key at `hf` has `home == gap`. Adding
   `wrap_backward_shift_home_equals_gap` (keys hashing to slot `4` in a
   size-5 table, deleting slot `4`) killed it immediately.

Re-running all 25 mutants after those three additions killed **25/25**
(0 survived), and `git diff` verified every production Go file restored cleanly.

### 3.3 `go2lean` findings and partial-translation notes

- `TruncateClears` in `hash_tab_int` initially had 0/4 wrapper mutants killed
  because `Truncate()` discarded everything `buildTable(xs)` inserted.
  Returning `(before, empty, after)` and checking `before == specDistinct(xs)`
  made every spec mutant-sensitive across all four wrappers.
- Every wrapper passes `TestSpecsHold` and `TestWrapperOraclesAreSeparate`
  before `go2lean` runs; **156/156 properties hold with 0 counterexamples,
  0 out-of-fuel, and 0 moot/stuck**.
- Partial translations reported honestly by `go2lean v0.1.3`:
  - `hash_tab.Insert`, `hash_tab_dll.DeleteFunc`, `dll.{InsertBeforeHead,AppendAtTail}`,
    `hash_tab_bt.DeleteFunc`, `binary_tree.Insert`: nil comparisons on
    function fields or pointers are modelled as havoc.
  - `hash_grow.{Insert,placeNew,newHashTab}`: `float64` `/` and `>` on
    `saturationThreshold` are modelled as havoc (the exact rational growth
    rule is proved in `hash_grow.dfy` and checked against Go's `float64` in
    `phase9_diff_test.go`; `NaN`/`±Inf` are pinned in `phase9_regressions_test.go`).

### 3.4 Edge case observed in `hash_grow/scan.go` (documented, not modified)

In `hash_grow/scan.go:102`:

```go
end := pos + count
if end > tt.size {
    end = tt.size
}
```

When `pos > 0` and a caller passes a `count` near `math.MaxInt`, `pos + count`
overflows signed `int` to a negative value; the `end > tt.size` clamp does not
fire, the loop runs zero iterations, and `encodeScanCursor` encodes the
negative `end` as a large `uint32` position, causing the next `Scan` call to
terminate early with `(nil, 0)`. Because Phase 9 modifies no production Go
source, this edge case is documented here and in `hash_grow.json`, and
`hash_grow_int.ScanFullCoverage` bounds `batch <= 16`.

## 4. Verification-Cost Profile (Phase 9 Dafny & Gobra files)

| File | Verifier | Conditions / Status | Slowest condition | Solver total |
|---|---|---|---|---|
| `dafny/hash_specs.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 394 verified, 0 errors | 0.8 s (`ClassesEqual`) | 11 s |
| `dafny/hash_tab.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 159 verified, 0 errors | 0.4 s | 7 s |
| `dafny/hash_tab_dll.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 479 verified, 0 errors | 0.6 s (`RemoveAt`) | 31 s |
| `dafny/hash_tab_bt.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 478 verified, 0 errors | 0.3 s | 25 s |
| `dafny/hash_grow.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 931 verified, 0 errors | 0.5 s (`MaskIsMod`) | 56 s |
| `dafny/phase9_driver.dfy` | Dafny `4.11.0` + Z3 `4.16.0` | 24 verified, 0 errors | 0.6 s | 2 s |
| **Phase 9 Dafny subtotal** | | **2,465 verified, 0 errors** | **0.8 s** | **132 s** |
| `gobra/hash_tab/hash_tab.gobra` | Gobra `v26.09` + Z3 `4.16.0` | 0 errors | — | 10.3 s |

## 5. What Phase 9 Does Not Prove

- **Random-seeded stdlib hashing (`NewHashTab`).** All models assume a
  deterministic `hash` agreeing with `eq`/`cmp == 0`; Go's `hash/maphash`
  output values and collision distributions are not modelled.
- **Nil and zero-value read-only tables and documented panics.** Models take
  valid constructed tables (`n >= 5`, non-nil `eq`/`cmp`/`hash`, non-nil
  `UpsertFunc` callback, live handle for `DeleteFound`) as preconditions;
  Go's nil/zero tolerance and 42 panic/boundary witnesses are pinned in
  `verification/phase9_regressions_test.go`.
- **Pointer ownership of `pluto/binary_tree` buckets in `hash_tab_bt`.**
  `hash_tab_bt.dfy` proves BST order and deletion on algebraic trees; heap
  pointer ownership of `binary_tree` nodes belongs to Phase 14.
- **Formatting, debugging, and JSON.** `String`, `StringFunc`, `Dump`, and
  `json.go` are SHA-256 pinned in the manifests and outside the formal models.
- **IEEE-754 `float64` saturation rounding and `Scan` `pos + count` overflow.**
  Dafny models saturation as exact positive rationals; `go2lean` treats
  `float64` `/` and `>` as havoc; `Scan` assumes `size < 2^32` and
  non-overflowing `pos + count` (§3.4).
- **Complexity and amortized runtime bounds.** No O(1) average or amortized
  cost claims are proved.
- **Thread-safe twins (`hash_tab_ts`, `hash_tab_dll_ts`, `hash_tab_bt_ts`, `hash_grow_ts`).**
  Scheduled for the concurrent-twins phase (Phase 37+).

# Phase 1 Verification Report and Gate Status

Date: 2026-12-03
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, `sbt 2.1.2`

## 1. Phase 1 Summary & Gate Status

**Gate status: PASS** across all five Phase 1 packages (`shell_sort`, `union_find`, `heap`, `merge_sort`, `sll`) and all four Gate criteria:

1. **CI reruns all proofs on the exact source revision:** `.github/workflows/verification.yml` runs manifest checks, regressions, Dafny (`4.11.0` + Z3 `4.16.0`), Go differential tests, `go2lean v0.1.3` (with Linux `bwrap` + `prlimit`), and Gobra (`v26.09` + Z3 `4.16.0`).
2. **Counterexamples & edge-case witnesses become regression tests:** `verification/regressions_test.go` pins all boundary witnesses (3h+1 gap transitions, `heap` upward/downward `Fix`/`Delete`, `union_find` rank-4 path halving & out-of-range reporting, `merge_sort` stability across `insertionCutoff=7` and non-power-of-two `MergeBU` tail runs, and `sll` single-element `Reverse` & tail `Delete`).
3. **Machine-readable proof manifests:** `verification/manifests/{shell_sort,union_find,heap,merge_sort,sll}.json`, automatically checked by `verification/manifests/manifest_test.go` against live SHA-256 hashes of every covered Pluto production `.go` file.
4. **Zero undocumented escape hatches:** `manifest_test.go` scans every proof file and rejects `assume`, `trusted`, `decreases _`, `sorry`, `axiom`, `expect`, and `{:axiom}`.

## 2. Package Verification Matrix

| Package | Production SHA-256 | Unbounded Total-Correctness Proof | Direct-Source `go2lean` (`v0.1.3`) | Differential Test vs. Pluto |
|---|---|---|---|---|
| `shell_sort` | `shell_sort.go`: `fe0d1fe5…` | **Dafny (`shell_sort.dfy`):** 9/9 verified (26.4s) — sortedness, permutation, bounds, `3h+1` `IsGap` total termination | **3/3 properties hold** (all **complete**, 2.4s) — `no_panic`, sortedness, permutation (2k random + 9,724 exhaustive each) | `TestShellSortDifferentialAgainstDafny` (33 edge/adversarial/seeded cases up to n=125) |
| `union_find` | `union_find.go`: `12a1a421…` | **Dafny (`union_find.dfy`):** 25/25 verified (2.06s) — forest acyclicity, strict rank increase, `Find` path-halving termination & root invariance, exact partition refinement, exact `Count`, out-of-range safety | **5/5 properties hold** (all **complete**, 1.6s) — `no_panic`, `no_hang`, partition consistency, out-of-range reporting (13,824 exhaustive; 4/4 & 15/24 mutation kills) | `TestUnionFindDifferentialAgainstDafny` (300-step randomized trace + root snapshots, n=32) |
| `heap` | `heap.go`: `79d57e99…` | **Dafny (`heap.dfy`):** 23/23 verified (8.17s) — `IsMinHeap`, root minimum, multiset refinement for `Push`/`Pop`/`Peek`/`Delete`/`Fix`, `Up`/`Down` total termination | **10/10 properties hold** (9.5s; 10/11 methods complete, `Push` partial on `hp.cmp == nil`; up to 204,204 exhaustive; 2/3–4/5 mutation kills) | `TestHeapDifferentialAgainstDafny` (300-step randomized trace + full drain + internal slice snapshots) |
| `merge_sort` | `merge_sort.go`: `1ee7d0bf…` | **Dafny (`merge_sort.dfy`):** 556/556 verified (7.13s) — `InsertionSort` (cutoff=7), `MergeInto`, `SortTopDown` (cutoff + ordered skip), `SortBottomUp` (MergeBU): sortedness, permutation, **stability (`FilterByKey`)**, exact `Inversions` + purity, total termination | **11/11 properties hold** (all 15 functions **complete**, 2.9s) — `Sort[int]`, `SortBottomUp[int]`, `SortFunc`/`SortBottomUpFunc` `Pair` stability (18/24 mutation kills), `Inversions[int]` vs brute force | `TestMergeSortDifferentialAgainstDafny` (16 sizes 0..80 with small key range 0..4 checking exact tag-for-tag stability + `Inversions`) |
| `sll` | `sll.go`: `267cfb5d…`<br>`capabilities.go`: `5ba2593f…` | **Gobra (`sll.gobra`):** 0 errors (7.45s) — length-parameterized acyclic `Seg(start, end, n)`, `Mem()` (`head`/`tail`/`length`), `Elems()`, `NewSll`, `IsEmpty`, `Len`, `Peek`, `InsertBeforeHead`, `Push`, `InsertAfterTail`, `Pop`, `Truncate`, `Search`, `Reverse`, `Delete`, `Equal`, `Clone` (explicit integer termination) | N/A (pointer container — verified via Gobra separation logic) | `TestSllGobraDifferentialAgainstPluto` (400-step randomized trace + nil-receiver checks) |

Shared verified infrastructure:
- `verification/specs/common.dfy`: 16/16 verified (0.86s)
- `verification/dafny/driver.dfy`: 7/7 verified (1.2s)
- `verification/specs/common.gobra`: 0 errors (3.47s)
- `verification/gobra/generics_spike/probe_comparator.gobra`: 0 errors (3.39s)

## 3. Notable Engineering Findings from Phase 1

1. **Unified Z3 `4.16.0` eliminates Homebrew Z3 `5.4.1` regressions in Dafny:** Running Dafny `4.11.0` against Homebrew's default Z3 `5.4.1` caused >130s CPU stalls on trivial sequence identities inside `merge_sort.dfy`; pinning `--solver-path` to the same `Z3 4.16.0` binary already used by Gobra cut `merge_sort.dfy` to **7.13s** (556/556 verified) and `heap.dfy` from 14.0s to **8.17s**, while shrinking the TCB to a single SMT solver version.
2. **Stability proofs via opaque `FilterByKey` + `WriteElem` isolation:** Modeling stability as `forall k :: FilterByKey(after, k) == FilterByKey(before, k)` handles arbitrary satellite tags cleanly without assuming unique IDs. Isolating single-element array writes (`WriteElem`) and making `SortedByKey`/`Stable` opaque kept all 3 `merge_sort` algorithms (`MergeX`, `MergeBU`, `Inversions`) fast and deterministic.
3. **Rank-based termination for `union_find` path halving:** Maintaining `parent[i] != i ==> rank[i] < rank[parent[i]]` proves both forest acyclicity and `nlFind` termination (`decreases maxRank - rank[p]`) directly without recursive tree-depth ghost state.
4. **Full `sll` verification in Gobra without magic wands:** Splitting `tail` out of `Seg(head, tail, length-1)` yields O(1) `InsertAfterTail` and clean segment-splitting proofs for `Delete`, `Search`, `Equal`, `Clone`, and in-place `Reverse` in 7.45s.
5. **Direct-source `go2lean` coverage on `union_find` and `merge_sort`:** Unlike `heap.Push` (which had 1 partial warning on `hp.cmp == nil`), 100% of functions in `pluto/union_find` and `pluto/merge_sort` (including struct slices `[]Pair` and `slices.Clone`) translated as **`complete`** with zero havoc.

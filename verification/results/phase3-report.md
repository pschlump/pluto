# Phase 3 Verification Report and Gate Status (`verify/phase-03-linked-and-streams`)

Date: 2026-12-03
Branch: `verify/phase-03-linked-and-streams`
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, `sbt 2.1.2`

## 1. Phase 3 Summary & Gate Status

**Gate status: PASS** across all three Phase 3 packages (`dll`, `quicklist`, `stream`), bringing total formally verified Pluto packages to **14** (Phases 1–3):

1. Every proof verifies with zero errors and zero escape hatches (`assume`, `trust`, `decreases _`, `sorry`, `axiom`).
2. `make -C verification all` passes end-to-end across all 14 manifests, regressions, 13 Dafny files, 9 `go2lean` packages, and 7 Gobra targets.
3. All three newly verified packages carry SHA-256 manifests (`verification/manifests/{dll,quicklist,stream}.json`) and `== Formal Verification` sections in their `README.adoc` files.
4. Boundary regression witnesses are pinned in `verification/regressions_test.go`.

## 2. Phase 3 Package Verification Matrix

| Package | Production SHA-256 | Unbounded Total-Correctness Proof | Direct-Source `go2lean` (`v0.1.3`) | Differential Test vs. Pluto |
|---|---|---|---|---|
| `dll` | `dll.go`: `6f07ac51…`<br>`capabilities.go`: `65619809…` | **Gobra (`dll.gobra`):** 0 errors (10.7s) — bidirectional `Dseg` ownership across 22 methods (`NewDll`, `IsEmpty`, `Len`, `InsertBeforeHead`/`Push`, `AppendAtTail`/`Enqueue`, `Pop`, `PopTail`, `Peek`, `PeekTail`, `Truncate`, `Search`, `ReverseSearch`, midpoint `Index`/`IndexFromTail`, interior `Delete`, `Trim`, `TrimTail`, in-place bidirectional `Reverse`, `Concat`, `Equal`, `Clone`) | N/A (pointer container — verified via Gobra separation logic) | `TestDllGobraDifferentialAgainstPluto` (500-step randomized trace asserting bidirectional `prev`/`next` integrity at every step) |
| `quicklist` | `quicklist.go`: `dc0c28a7…`<br>`capabilities.go`: `6725b998…` | **Dafny (`quicklist.dfy`):** 59/59 verified (2.06s) — segment bounds (`1 <= |s| <= segCap`), cascading `MaybeMerge` (`no adjacent pair <= segCap/2`), exact `Flatten(segs)` refinement across `PushHead`/`PushTail`/`PopHead`/`PopTail`/`Peek`/`At`/`Set`/`InsertBefore`/`InsertAfter`/`Delete`/`DeleteRange`/`Trim`/`MoveHeadToTail`, Redis `Norm`/`NormRange` & `Locate` | **6/6 properties hold** (7.1s; all core ops `complete`, optional `Codec` interface `partial`; 14,425 exhaustive on `PushEndsAndDrain`; 21/24 & 16/24 mutation kills) | `TestQuickListDifferentialAgainstDafny` (fills `1, 2, 3, 5, 8` × 220 randomized ops) |
| `stream` | `stream.go`: `36f6180f…`<br>`id.go`: `8833b214…`<br>`group.go`: `3554ff80…` | **Dafny (`stream.dfy`):** 51/51 verified (4.40s) — `CompareID` total order, `AutoSeq`/monotonic `Add` (`0-0` rejected, `ErrIDExhausted`), `Range`/`RevRange`, `Delete`/`TrimMaxLen`/`TrimMinID` preserving `LastID` & PELs, consumer-group PEL invariants (`ReadGroup` `>` vs replay, `Ack`, `Claim`, `AutoClaim` `10×count` cap & deferred PEL mutation) | N/A (depends on `skip_list` + `time.Now`; covered by Dafny + differential test) | `TestStreamDifferentialAgainstDafny` (260-step randomized stream + consumer-group + PEL trace) |

Shared Phase 3 verified driver:
- `verification/dafny/phase3_driver.dfy`: 8/8 verified (~1.0s)

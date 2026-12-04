# Phase 2 Verification Report and Gate Status (`verify/phase-02-linear-sequences`)

Date: 2026-12-03
Branch: `verify/phase-02-linear-sequences`
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`
Pinned solver & tools: Dafny `4.11.0`, Z3 `4.16.0` (shared by Dafny and Gobra), `.NET 8.0.134`, `go2lean v0.1.3`, `elan 4.5.0`, Lean `4.35.0` (`eb6cafb7`), Lake `5.0.0-src+eb6cafb`, Gobra `v26.09` (`d2c5af54`), OpenJDK `11.0.28`, `sbt 2.1.2`

## 1. Phase 2 Summary & Gate Status

**Gate status: PASS** across all six Phase 2 packages (`stack`, `queue`, `evicting_queue`, `bag`, `queue_dll`, `dqueue`), bringing total formally verified Pluto packages to **11** (Phases 1–2):

1. Every proof verifies with zero errors and zero escape hatches (`assume`, `trust`, `decreases _`, `sorry`, `axiom`).
2. `make -C verification all` passes end-to-end across all 11 manifests, regressions, 10 Dafny files, 8 `go2lean` packages, and 6 Gobra targets.
3. All six newly verified packages carry SHA-256 manifests (`verification/manifests/{stack,queue,evicting_queue,bag,queue_dll,dqueue}.json`) and `== Formal Verification` sections in their `README.adoc` files.
4. Boundary regression witnesses are pinned in `verification/regressions_test.go`.

## 2. Phase 2 Package Verification Matrix

| Package | Production SHA-256 | Unbounded Total-Correctness Proof | Direct-Source `go2lean` (`v0.1.3`) | Differential Test vs. Pluto |
|---|---|---|---|---|
| `stack` | `stack.go`: `58eadb76…`<br>`capabilities.go`: `faed288b…` | **Dafny (`stack.dfy`):** 19/19 verified (0.86s) — LIFO `TopDown()` refinement, `Slice() == RevSeq(data)`, `Equal`, `Clone`, `Truncate`, termination | **3/3 properties hold** (all 7 methods **complete**, 2.5s; 9,724 exhaustive; 18/24 mutation kills) | `TestStackDifferentialAgainstDafny` (300-step trace + empty ops) |
| `queue` | `queue.go`: `8f8064c6…`<br>`capabilities.go`: `186975c6…` | **Dafny (`queue.dfy`):** 18/18 verified (0.67s) — FIFO refinement (`Push`/`Enqueue`/`Pop`/`Dequeue`/`Peek`), `Slice`, `Equal`, `Clone`, `Truncate`, termination | **3/3 properties hold** (all 9 methods **complete**, 2.2s; 9,724 exhaustive; 18/24 mutation kills) | `TestQueueDifferentialAgainstDafny` (300-step trace + empty ops) |
| `evicting_queue` | `evicting_queue.go`: `5ab30876…` | **Dafny (`evicting_queue.dfy`):** 29/29 verified (0.93s) — ring invariant, division-free `wrap` bounds, `SuffixCap` semantics for `Push` & both `PushAll` paths, two-segment `Slice`, slot zeroing, rotation-independent `Equal` ignoring capacity, `Clone`, termination | **6/6 properties hold** (all 14 methods **complete**, 11.2s; up to 178,937 exhaustive; 21/24 mutation kills on `PushThenDrain`) | `TestEvictingQueueDifferentialAgainstDafny` (capacities `0, 1, 2, 3, 5, 7` × 180 steps incl. `PushAll` fast & incremental paths) |
| `bag` | `bag.go`: `fd6a2506…`<br>`capabilities.go`: `2b773ae0…` | **Gobra (`bag.gobra`):** 0 errors (6.58s) — acyclic `Seg(head, tail, length-1)` + `tail`, O(1) tail `Add` in insertion order, `Truncate`, `Equal`, `Clone`, explicit integer termination | **3/3 properties hold** (all 6 methods **complete**, 1.5s; 9,724 exhaustive; 13/14 mutation kills) | `TestBagGobraDifferentialAgainstPluto` (300-step trace + nil checks) |
| `queue_dll` | `queue.go`: `2389548d…`<br>`capabilities.go`: `669eec34…` | **Gobra (`queue_dll.gobra`):** 0 errors (7.47s) — bidirectional `Dseg(head, nil, tail, tail.prev, length-1)` + `tail`, full `prev`/`next` consistency, O(1) `Push`/`Enqueue`/`Pop`/`Dequeue`, `Peek`, `Truncate`, `Equal`, `Clone`, explicit integer termination | N/A (doubly linked pointer container — verified via Gobra separation logic) | `TestQueueDllGobraDifferentialAgainstPluto` (400-step trace asserting bidirectional links at every step) |
| `dqueue` | `dqueue.go`: `3d9af6ba…`<br>`capabilities.go`: `c67f9eff…` | **Gobra (`dqueue.gobra`):** 0 errors (7.54s) — bidirectional `Dseg` + `lemmaDsegSplitLast`, O(1) `PushFront`, `PushBack`, `PopFront`, `PopBack` (via `tail.prev`), `PeekFront`, `PeekBack`, `Truncate`, `Equal`, `Clone`, explicit integer termination | N/A (doubly linked pointer container — verified via Gobra separation logic) | `TestDqueueGobraDifferentialAgainstPluto` (500-step trace asserting bidirectional links at every step) |

Shared Phase 2 verified driver:
- `verification/dafny/linear_driver.dfy`: 7/7 verified (~0.9s)

## 3. Reusable Machinery Established for Phase 3

- **Bidirectional doubly linked predicate `Dseg(start, prev, end, last, n)`** plus `lemmaDsegAppend` and `lemmaDsegSplitLast` (verified in 7.5s with zero magic wands and explicit integer termination) carries directly into Phase 3 (`dll`, `quicklist`).
- **Pure `seq(n, ...)` abstraction for fixed-capacity ring buffers (`evicting_queue.dfy`)** verifies division-free `wrap` and two-segment slicing in < 1 second by avoiding `forall` postcondition trigger loops on `LogicalSeq()`.

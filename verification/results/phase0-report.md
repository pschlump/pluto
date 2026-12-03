# Phase 0 Verification Spike Report and Gate Decision

Date: 2026-12-03
Host: macOS (Darwin 27.2.0, `darwin/arm64`), Go `1.27.4`, OpenJDK `11.0.28`
Pluto revision: `main` (post-`842d97a`, 173 top-level packages, zero production dependencies)

## 1. Executive Verdict (Phase 0 Gate)

**Gate decision: PASS — proceed to Phase 1 with two primary routes plus Dafny as the algorithmic reference layer:**

1. **Direct-source route A — `go2lean` (`v0.1.3`)** for **concrete instantiations of generic slice/array algorithms** (`shell_sort`, `union_find`, `heap`, `merge_sort`, `binary_search_st`, `math_util`), using bounded + exhaustive counterexample search locally on macOS and **Linux CI (with `bwrap` + `prlimit`)** for sandboxed PoC replay and kernel-checked Lean 4 functional proofs (`go2lean prove`).
2. **Direct-source route B — `Gobra` (`v26.09` + Z3 `4.16.0`)** for **heap-manipulating pointer containers** (`sll`, `dll`, trees) and eventually selected `_ts` concurrency wrappers — using **mechanically specialized non-generic `.gobra` targets** (because Gobra `v26.09` does not parse Go generics or `iter.Seq`), while preserving Pluto's `NewXFunc` function-valued comparator pattern via Gobra's `implements`/`as` closure specifications.
3. **Reference-model route — `Dafny` (`4.11.0`) + Go differential testing** for **algorithmic/mathematical proofs** where unbounded total correctness, complex loop invariants, or multiset/heap reasoning are fastest to prove in Dafny first and locked to Pluto's Go code via trace-level differential tests (`verification/dafny/diff_test.go`).

No production code in Pluto was modified or forked, and Pluto's root `go.mod` remains zero-dependency.

## 2. Pinned Tool Versions and Trusted Computing Base (TCB)

All version pins are recorded in `verification/tools.versions`:

| Program | Pinned version | Commit / build / distribution | Role |
|---|---|---|---|
| **Go** | `1.27.4` (`darwin/arm64`) | Homebrew `go` (`go.mod` targets `go 1.27.0`) | Pluto compilation, `go test`, `go/ssa` input |
| **Dafny** | `4.11.0` | Homebrew `dafny` | Reference-model verification & `--target:cs` driver |
| **Z3 (Dafny)** | `5.4.1` (64-bit) | Homebrew `z3` | SMT solver used by Dafny `4.11.0` / Boogie |
| **.NET** | `8.0.134` | Homebrew `dotnet@8` | Runtime for `Dafny.dll` and compiled C# driver |
| **`go2lean`** | `v0.1.3` | `github.com/fooexec/go2lean/cmd/go2lean@v0.1.3` | Go/SSA-to-Lean translator, bounded/exhaustive hunter, `prove` |
| **`elan`** | `4.5.0` | Homebrew `elan-init` | Lean toolchain manager |
| **Lean 4** | `4.35.0` | `leanprover/lean4:v4.35.0` (commit `eb6cafb7290e8bd5f2937522d8d804f58f02bafc`) | Executable semantic model & proof kernel |
| **Lake** | `5.0.0-src+eb6cafb` | Bundled with Lean `4.35.0` | Lean runtime and search-executable builder |
| **Gobra** | `v26.09` | `viperproject/gobra` commit `d2c5af5450540c502855e53f4a5af1ba7630c41f` | Separation-logic Go verifier (`gobra.jar` built via `sbt assembly`) |
| **Z3 (Gobra)** | `4.16.0` (64-bit) | Upstream `z3-4.16.0-arm64-osx-15.7.3.zip` (`Z3_EXE`) | Gobra CI-tested SMT solver for Viper Silicon |
| **OpenJDK** | `11.0.28` | Homebrew `openjdk@11` (build `11.0.28+0`) | JVM for building and running `gobra.jar` |
| **`sbt`** | `2.1.2` | Homebrew `sbt` | Build-time only (`sbt assembly` for `gobra.jar`) |

### Trusted Computing Base by Route

| Route | Trusted Computing Base |
|---|---|
| **Dafny (`4.11.0`)** | Dafny `4.11.0` frontend/translator, Boogie VC generator, Z3 `5.4.1`, C# compiler & .NET `8.0.134` runtime (for differential traces), and manual model-to-Go correspondence |
| **`go2lean` (`v0.1.3`)** | `go/ssa` frontend (Go `1.27.4`), `go2lean v0.1.3` SSA-to-Lean translator & Go memory model (fixed-width `BitVec 64`, bounded slice capacity), Lean `4.35.0` kernel (+ external checkers under `-paranoid`), and host `go test` during replay |
| **Gobra (`v26.09`)** | Gobra `v26.09` (`d2c5af54`) parser/desugarer/encoder, Viper Silicon symbolic executor, Z3 `4.16.0`, OpenJDK `11.0.28`, and manual/generated equivalence between specialized `.gobra` copy and generic `.go` source |

No proof in Phase 0 uses `assume`, `trust`, `decreases _`, or weakened postconditions.

## 3. Measured Results

### 3.1 Verification Times and Outcomes

| Target | Tool | Outcome | Wall time | Scope / Properties verified |
|---|---|---|---|---|
| `specs/common.dfy` | Dafny `4.11.0` | **16 verified, 0 errors** | **1.06s** | `TotalOrder`, `CmpInt`, `SortedInt`, `HSortedInt` → `SortedInt`, `SwapPreservesMultiset`, `IsMinHeap`, `MinHeapRootIsMinAll` |
| `dafny/shell_sort.dfy` | Dafny `4.11.0` | **9 verified, 0 errors** | **4.13s** | Exact 3h+1 gap schedule (`IsGap`), hoisted-value gapped insertion (`HSortPass`), sortedness, multiset preservation, bounds safety, total termination |
| `dafny/heap.dfy` | Dafny `4.11.0` | **23 verified, 0 errors** | **14.04s** | `Push`, `Pop`, `Peek`, `Delete`, `Fix`, `Up`, `Down` (matching Pluto's `data[j] > data[i]` condition), `IsMinHeap`, multiset refinement, out-of-range safety, total termination |
| `dafny/driver.dfy` | Dafny `4.11.0` | **4 verified, 0 errors** | **~1.1s** | Executable differential CLI driver |
| `dafny/diff_test.go` | `go test` + `.NET 8` | **2/2 PASS** | **4.48s** | 33 Shellsort cases (edge + adversarial + seeded up to n=125) and 300-step randomized Heap trace + full drain + internal slice snapshots match Pluto byte-for-byte |
| `go2lean/shell_sort_int` | `go2lean v0.1.3` | **3/3 properties hold** (0 counterexamples) | **0.03s** compile + **2.5s** hunt (93.6s one-time Lean runtime build) | Direct SSA translation of `pluto/shell_sort.Sort[int]`, `shell[int]`, `cmp.Compare[int]` (**all complete**); `no_panic`, `SpecSortIntSorted`, `SpecSortIntPermutation`: 2,000 random + 9,724 exhaustive inputs each, 0 out-of-fuel, 0 vacuous |
| `go2lean/heap_int` | `go2lean v0.1.3` | **10/10 properties hold** (0 counterexamples) | **0.35s** compile + **2.3s** build + **9.5s** hunt | Direct SSA translation of `pluto/heap.Heap[int]` (`NewHeap`, `Pop`, `Delete`, `Fix`, `up`, `down`, `compare`, `Len`, `IsEmpty` **complete**; `Push` **partial** — see §4); up to 204,204 exhaustive inputs; mutation kills: 4/5 (`PushAllAndDrain`), 2/3 (`PushAndDelete`), 4/5 (`PushAndFix`) |
| `specs/common.gobra` | Gobra `v26.09` | **0 errors** | **3.47s** | `CmpInt`/`CmpIntSpec`, `TotalOrderSpec`, `SortedSeq`, `IsPermutation`, `RevSeq` + `LemmaRevLen` + `LemmaRevConcat`, `IsMinHeap` |
| `gobra/generics_spike/probe_comparator.gobra` | Gobra `v26.09` | **0 errors** | **3.39s** | Struct-stored `cmp func(int, int) int` comparator verified via `implements` / `as` closure specs with Go `if/else` body |
| `gobra/sll/sll.gobra` | Gobra `v26.09` | **0 errors** | **5.22s** | Full `Sll` int specialization: length-parameterized acyclic `Seg(start, end, n)`, `Mem()` (`head`/`tail`/`length`), `Elems()`, `NewSll`, `IsEmpty`, `Len`, `Peek`, `InsertBeforeHead`, `Push`, `InsertAfterTail` (O(1) via tail), `Pop`, `Truncate`, `Search`, `Reverse` (in-place O(n) + exact `revSeq` proof + explicit integer termination) |
| `gobra/generics_spike/probe_generics.gobra` | Gobra `v26.09` | **1 parse error (expected)** | **0.69s** | Fails at parser on `type Box[T any] struct` (`no viable alternative at input 'any'`) |
| `gobra/generics_spike/probe_iter.gobra` | Gobra `v26.09` | **2 type errors (expected)** | **0.98s** | Fails on `for v := range Single(x)` (`expected rangeable type`) and unannotated `yield(x)` call |

### 3.2 Annotation and Proof Overhead

| File | Total lines | Non-blank code+spec | Spec / proof lines | Spec+proof share | Notes |
|---|---:|---:|---:|---:|---|
| `specs/common.dfy` | 173 | 120 | 43 | 36% | Shared reusable Dafny library |
| `dafny/shell_sort.dfy` | 136 | 103 | 43 | 42% | Compare vs. 98 lines in `shell_sort/shell_sort.go` (~1.4×) |
| `dafny/heap.dfy` | 317 | 276 | 96 | 35% | Covers core `Push`/`Pop`/`Peek`/`Delete`/`Fix`/`up`/`down` |
| `go2lean/shell_sort_int/shell_sort_int.go` | 66 | 47 | 2 directives (42 oracle LOC) | — | Zero changes to `shell_sort/shell_sort.go` |
| `go2lean/heap_int/heap_int.go` | 134 | 105 | 4 directives (75 oracle LOC) | — | Zero changes to `heap/heap.go` |
| `specs/common.gobra` | 83 | 61 | 24 | 39% | Shared reusable Gobra library |
| `gobra/sll/sll.gobra` | 427 | 368 | 178 | 48% | Covers core `sll` ops (~1:1 proof-to-code ratio on loops/lemmas) |
| `gobra/generics_spike/probe_comparator.gobra` | 63 | 54 | 16 | 30% | Struct-stored closure comparator pattern |

## 4. Unsupported Constructs and Empirical Friction

### 4.1 `go2lean` (`v0.1.3`)

1. **Uninstantiated generic packages are skipped directly:** Running `go2lean compile` directly on `pluto/shell_sort` or `pluto/heap` skips all generic declarations (4 in `shell_sort`, 5 in `heap`). Concrete wrapper packages (`shell_sort_int`, `heap_int`) instantiate them cleanly and translate both `pluto/*` and `cmp.Compare[int]` through `go/ssa`.
2. **Function-field nil check modeled as havoc:** In `pluto/heap.Heap[int].Push`, `if hp.cmp == nil` produced a `partial` translation (`nil comparison t4 on a value of unknown nil-ness is havoc`). All other 10 compiled `heap` methods (`NewHeap`, `Compare`, `compare`, `up`, `down`, `Pop`, `Delete`, `Fix`, `Len`, `IsEmpty`) were `complete`. This matters for every Pluto container with a stored `cmp`/`eq`/`hash` function field and must be audited before trusting a `go2lean prove` theorem over `Push`.
3. **macOS sandbox limitation (`bwrap` / `prlimit`):** `compile`, `props`, and `hunt` work natively on macOS (`darwin/arm64`), but `go2lean doctor`, PoC replay (`poc`/`run`), and proof judging (`prove`) require Linux `bubblewrap` (`bwrap --clearenv`) + `prlimit`. `go2lean prove` successfully generated `Proofs/Functional_...lean` (`wpFun` partial-correctness theorem over `BitVec 64` slices with `#print axioms`), then refused unconfined judging without `bwrap`. **Action for Phase 1:** run `go2lean prove` and replay in a Linux CI container; treat local macOS `compile`+`hunt` as fast pre-commit search.
4. **Bounded search vs. proof:** Exhaustive search skipped `PushAndFix` (`4.29e+06 > 300000` domain limit), and `go2lean prove` proves partial correctness (`wpFun`), not termination. Termination and unbounded proofs still require Lean loop invariants or Dafny/Gobra.

### 4.2 `Gobra` (`v26.09`)

1. **Go generics unsupported at parser level:** `type Box[T any] struct` fails to parse (`no viable alternative at input 'any'`). Phase 1 Gobra targets must be **non-generic specializations** (e.g., `int` or a fixed struct `{key int; val int}`), kept synchronized with production Go via a generator or manifest hash + differential tests.
2. **Go 1.23+ `range`-over-func (`iter.Seq`) unsupported:** Fails with `expected rangeable type` and requires call-description annotations (`as Spec`) on anonymous function calls. Iterators stay outside Phase 1 Gobra scope (verify slice/cursor views or check separately).
3. **`pure func` body restriction:** Non-ghost `pure func` bodies must be a single `return <expr>` without `if` statements, while ternary `? :` is ghost-only. Consequence: real Go comparators with `if`/`switch` cannot be marked `pure func`; they verify cleanly as non-pure functions/closures implementing a non-pure `ghost func` spec (`probe_comparator.gobra` passed with 0 errors in 3.39s).
4. **Predicate termination and separation-logic syntax quirks:**
   - Using `decreases Seg(start, end)` or `c == nil || acc(&c.next, 1/4)` crashed Gobra's desugarer with `Violation$LogicException: got unexpected type assertion` instead of a clean error message. Using explicit implication (`c != nil ==> acc(...)`) and a ghost length parameter `Seg(start, end, n)` with `decreases n` completely eliminated both issues and proved genuine total termination without `decreases _`.
   - Ghost variables cannot appear in executable loop conditions (`for cp != nil` + `invariant (cp == nil) == (remLen == 0)` works cleanly).
   - No prebuilt release JAR is attached to GitHub release `v26.09`; building `gobra.jar` locally via `sbt assembly` on OpenJDK 11 succeeded cleanly (~109 MB fat jar) and pairs with Z3 `4.16.0` (CI-tested version).

### 4.3 `Dafny` (`4.11.0`)

1. **Quantifier / nonlinear-arithmetic sensitivity:** Symbolic modulo `(i - j) % h == 0` inside a 3-level nested loop timed out at 30s; factoring `HSortPass` out as its own method and dropping the unnecessary modulo invariant cut verification from >30s timeout to **4.13s**. Similarly, factoring `DownStepLemma` out of `IntHeap.Down` resolved a 30s timeout down to **14.04s** for the entire `heap.dfy` module.
2. **Value-type quantifier restriction (`T(!new)`):** Generic total-order predicates over `forall a: T` require `T(!new)` (non-reference types), which matches Pluto's by-value element contract.
3. **Go backend (`--target:go`) vs. Go 1.27:** `dafny build --target:go` emits legacy GOPATH-style imports (`import "DiffDriver"`, `import "dafny"`) that fail under Go 1.27 module mode inside a repo with `go.mod`. Using Dafny's default `--target:cs` backend with Homebrew's `dotnet@8` compiled and ran the full differential test suite in **4.48s**.

## 5. Recommendations for Phase 1

1. **Keep the two direct-source routes + Dafny reference workflow:**
   - **`go2lean` (in Linux CI + local macOS `hunt`)** for `shell_sort`, `union_find`, `heap`, and `merge_sort` concrete `int` instantiations: fast zero-fork bug finding, mutation-tested specs, and Lean kernel-checked partial-correctness certificates (`go2lean prove`).
   - **`Gobra` (non-generic specialization)** for `sll` (extend Phase 0's `sll.gobra` to cover `Delete`, `DeleteFound`, `Equal`, `Clone`, plus a Go differential test comparing the specialized `sll` against `pluto/sll[int]`) and then `binary_tree`.
   - **`Dafny`** for algorithmic/termination proofs (`union_find` path halving, `merge_sort` stability, `shell_sort` & `heap` already verified) paired with `go test ./dafny/` differential suites.
2. **Add a Linux CI job for Phase 1** with pinned `elan`/`lean 4.35.0`, `go2lean v0.1.3`, `bwrap`, `prlimit`, `dafny 4.11.0`, `z3 4.16.0`, and cached `gobra.jar` (`v26.09`) so every proof and differential test reruns automatically on exact source revisions.
3. **Add a machine-readable proof manifest** (`verification/manifests/<pkg>.json`) in Phase 1 recording git revision, covered functions, verifier version, assumptions, and whether the result is bounded search, partial proof, or total proof.

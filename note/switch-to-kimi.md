# Handoff Guide for Kimi 3.1 — Pluto Formal Verification (Phase 11)

Date: 2026-12-12
Handoff from: Claude Code (Phases 6–10 completed and committed locally)
Next task: **Phase 11 (`verify/phase-11-guava-maps-and-multisets`)**

---

## 1. CRITICAL: Worktree Isolation & Rules (Read First!)

We are working in an **isolated git worktree**, NOT the main checkout:

- **Your worktree root:** `/Users/philip/go/src/github.com/pschlump/pluto-glm-phase-06`
- **Nested verification Go module:** `/Users/philip/go/src/github.com/pschlump/pluto-glm-phase-06/verification` (`replace github.com/pschlump/pluto => ..`)
- **DO NOT TOUCH the sibling checkout:** `/Users/philip/go/src/github.com/pschlump/pluto` (currently on branch `feature/lucene-m6` at `45ab374`). Philip has a long-running soak test executing there. Never `cd` into `../pluto`, never checkout, merge, build, modify, or run tests there, and never kill unrelated processes.
- **Branch & commit rules:**
  - Phases 6–10 are stacked **locally** on branches in this worktree — all **local only, unmerged, untagged, unpushed**:
    - `08a46a8` — Phase 6 (`wip/glm-phase-06-mergeable-heaps`)
    - `261274c` — Phase 7 (`verify/phase-07-arrays-ranges-and-fenwick`)
    - `21c0e8b` — Phase 8 (`verify/phase-08-math-bits-and-hashing`)
    - `1d47e89` — Phase 9 (`verify/phase-09-chained-and-probing-hashes`)
    - `cb4ad80` — Phase 10 (`verify/phase-10-cuckoo-sets-and-views`) ← **current `HEAD`**
  - Start Phase 11 by cutting a new branch from `cb4ad80` in this worktree:
    ```sh
    cd /Users/philip/go/src/github.com/pschlump/pluto-glm-phase-06
    git checkout -b verify/phase-11-guava-maps-and-multisets
    make -C verification manifests
    ```
  - When Phase 11 is completely finished and the full gate (`make -C verification all`) has exited 0 on the final fingerprinted tree, **commit locally on `verify/phase-11-guava-maps-and-multisets` only**. Do **NOT** merge, tag, or push unless Philip explicitly asks.
  - **Zero production Go edits** unless a genuine bug is discovered by a proof or counterexample (Phases 6–10 changed zero production `.go` files; if an edge case is found and not fixed, document it honestly in the report and manifest).
  - **Keep Pluto root zero-dependency:** `/Users/philip/go/src/github.com/pschlump/pluto-glm-phase-06/go.mod` must remain stdlib-only and there must be **no `go.sum`** in the repo root.
  - Note: `./note/` is matched by `.gitignore` (`note*`), so this file does not dirty `git status`.

---

## 2. Current Verified Baseline (End of Phase 10, `cb4ad80`)

- **49 formally verified Pluto packages** (Phases 1–10).
- Latest full gate (`make -C verification all`) passed with exit code `0` in **17 min 34 s**:
  - **Dafny:** 56 files, **21,871 verified conditions**, 0 errors, 0 timeouts, 0 warnings.
  - **Gobra:** 11/11 targets, **0 errors** (`common.gobra`, `probe_comparator.gobra`, `sll`, `bag`, `queue_dll`, `dqueue`, `dll`, `binomial_queue`, `hash_tab`, `cuckoo`, `set_view`).
  - **Go tests in `verification/`:** 34/34 packages passing (manifests, regressions, go2lean self-checks & oracle separation, Gobra differential tests, Dafny differential tests).
  - **`go2lean`:** 42 wrapper packages; 0 new counterexamples in Phases 8–10 (the only 9 reports across the entire suite are the previously documented model artefacts from Phases 4, 5, and 7).

---

## 3. Phase 11 Scope — Files, Packages, and Properties

See `docs/formal-proof-todo.md` (search for `Phase 11`) for the authoritative roadmap entry.

**Target branch:** `verify/phase-11-guava-maps-and-multisets`
**Target packages (3 packages, 3,027 non-test Go LOC):**

### Package 1: `bimap` (384 non-test LOC)
- Files:
  - `bimap/bimap.go` (339 LOC)
  - `bimap/json.go` (45 LOC)
  - `bimap/README.adoc` (add `== Formal Verification` section)
- Key properties to prove & differentially test:
  - Coupled forward (`K -> V`) and inverse (`V -> K`) bijection invariant:
    - `(k -> v)` in forward iff `(v -> k)` in inverse;
    - both directions have identical length (`Len()`).
  - `Put(k, v)`: rejects value collision (when `v` is already bound to a different key `k' != k`) with error and **rollback / zero mutation** to either direction; updating an existing key `k` to a fresh value `v` removes the old inverse mapping `oldV -> k` cleanly.
  - `ForcePut(k, v)`: atomically evicts any conflicting old key `k'` bound to `v` (and old value `oldV` bound to `k`) so the bijection invariant holds afterwards.
  - `Inverse()` live view: reflects mutations made through either the forward `BiMap` or the inverse view, and `Inverse().Inverse()` returns to the original orientation.
  - `Get`, `GetByValue`, `ContainsKey`, `ContainsValue`, `Delete`, `DeleteValue`, `Clear`/`Truncate`, `Clone`, `Equal`, iterators.
  - Non-detaching in-place JSON replace (`bimap/json.go`): check how `UnmarshalJSON` updates in place without detaching `Inverse()` — model the in-place state replacement or pin it in `phase11_regressions_test.go` and state clearly what is/isn't modelled.

### Package 2: `linked_hash_map` (482 non-test LOC)
- Files:
  - `linked_hash_map/linked_hash_map.go` (443 LOC)
  - `linked_hash_map/json.go` (39 LOC)
  - `linked_hash_map/README.adoc` (add `== Formal Verification` section)
- Key properties to prove & differentially test:
  - **Dual lookup parity:** native Go `map` path (`New`, comparable keys) vs. backward-shift open-addressing probing path (`NewFunc`, caller `eq`/`hash`) produce identical map semantics and identical insertion-order iteration.
  - **First-insertion order:** inserting a new key appends to the tail of the intrusive doubly linked list; updating an already-present key replaces its value **without changing its position** in the order list; deleting unlinks the node while preserving the relative order of all remaining entries.
  - `Get`, `Put`, `Delete`, `Contains`, `Len`, `IsEmpty`, `Clear`/`Truncate`, `Keys`, `Values`, `All`, `Backward`, `Clone`, `Equal`, `First`/`Last` (check exact exported methods by reading `linked_hash_map/linked_hash_map.go`!).
  - Backward-shift probing invariant (`NoHole`) on the `NewFunc` path (can reuse patterns from `verification/dafny/hash_grow.dfy` and `verification/dafny/hash_specs.dfy`).

### Package 3: `multiset` (2,161 non-test LOC)
- Files (8 non-test `.go` files — **SHA-256 pin all 8 in `verification/manifests/multiset.json`**):
  - `multiset/multiset.go` (35 LOC) — shared types/errors
  - `multiset/table.go` (159 LOC) — hash table helper for `HashMultiset`
  - `multiset/hash.go` (471 LOC) — `HashMultiset`
  - `multiset/json.go` (97 LOC) — JSON for `HashMultiset`
  - `multiset/linked_table.go` (187 LOC) — hash table helper for `LinkedHashMultiset`
  - `multiset/linked.go` (396 LOC) — `LinkedHashMultiset`
  - `multiset/linked_json.go` (48 LOC) — JSON for `LinkedHashMultiset`
  - `multiset/tree.go` (768 LOC) — AVL-backed `TreeMultiset`
  - `multiset/README.adoc` (add `== Formal Verification` section)
- Key properties to prove & differentially test:
  - **Positive-count invariant:** every stored distinct entry has `count > 0`; removing or setting count to 0 deletes the entry completely (so `DistinctElements` counts only entries with `count > 0`).
  - **Signed-`int` count overflow checks:** `Add`, `SetCount`, and `TotalCount`/`Size` reject overflow cleanly without corrupting the multiset or entry counts (check exact max-int guard in `multiset/*.go`!).
  - **`TotalCount` invariant:** equals the exact sum of all stored entry multiplicities.
  - **`HashMultiset`:** finite multiset refinement (`Count`, `Add`, `Remove`, `SetCount`, `Contains`, `DistinctElements`, `Size`/`TotalCount`, `Clear`, `Equal`, `Clone`, iterators).
  - **`LinkedHashMultiset`:** same multiset invariants PLUS intrusive doubly linked first-insertion order (increasing count of an existing element keeps its order position; dropping count to 0 unlinks it; re-inserting appends at tail).
  - **`TreeMultiset` (AVL-backed):** BST key order under strict weak order `cmp`, cached node heights, AVL balance invariant `|height(L) - height(R)| <= 1` preserved across single/double rotations on insert and delete, positive-count + total-count invariants, `FirstEntry`/`LastEntry`/`PollFirstEntry`/`PollLastEntry`, and range queries (`SubMultiset`/`HeadMultiset`/`TailMultiset` — check exact API in `multiset/tree.go`!).

### Recommended Verification Routes for Phase 11
Per `docs/formal-proof-todo.md`: *Routes: Gobra + Dafny* (plus `go2lean` where clean):
1. **Dafny (`4.11.0` + Z3 `4.16.0`)** + verified `verification/dafny/phase11_driver.dfy` + `verification/dafny/phase11_diff_test.go`:
   - `verification/dafny/bimap.dfy`
   - `verification/dafny/linked_hash_map.dfy`
   - `verification/dafny/multiset_hash.dfy` (for `HashMultiset` + `LinkedHashMultiset`, or combined) and `verification/dafny/multiset_tree.dfy` (for AVL `TreeMultiset` — splitting keeps verification fast and modular!).
   - Reuse `verification/dafny/hash_specs.dfy` wherever helpful!
2. **Gobra (`v26.09` + Z3 `4.16.0`)** + Go differential tests:
   - Pointer/heap ownership of the intrusive doubly linked insertion-order list (e.g., `verification/gobra/linked_hash_map/linked_hash_map.gobra` + `diff_test.go`), and/or coupled forward/inverse ownership or AVL node ownership (`verification/gobra/multiset/multiset.gobra` + `diff_test.go`).
   - Use `verification/gobra/dll/dll.gobra`, `verification/gobra/hash_tab/hash_tab.gobra`, `verification/gobra/cuckoo/cuckoo.gobra`, and `verification/gobra/set_view/set_view.gobra` as templates.
3. **`go2lean v0.1.3` + Lean `4.35.0`** (where supported cleanly):
   - Try concrete `int` wrappers `verification/go2lean/{bimap_int,linked_hash_map_int,multiset_int}/`, each with `TestSpecsHold` and registered as `phase11Wrappers` in `verification/go2lean/rangekinds/oracle_separation_test.go`.
   - Remember: if `go2lean` hits an unmodelled Go construct (like `unsafe.Sizeof`, `maps.Copy`, or opaque bound method values), document the gap honestly and pin any probe witness inputs on real Go in `verification/phase11_regressions_test.go` rather than leaving spurious reports.

---

## 4. Pinned Toolchain & Exact Commands

All tool pins live in `verification/tools.versions`:

| Tool | Version | Path / Invocation |
|---|---|---|
| Go | `1.27.4` (`darwin/arm64`) | `go` on PATH |
| Dafny | `4.11.0` | `dafny` on PATH (`/opt/homebrew/bin`) |
| Z3 (pinned) | `4.16.0` | `$HOME/.cache/pluto-verification/z3-4.16.0/z3-4.16.0-arm64-osx-15.7.3/bin/z3` |
| .NET | `8.0.134` | `/opt/homebrew/opt/dotnet@8/bin/dotnet` (NOT on default PATH) |
| Gobra | `v26.09` (`d2c5af54`) | `$HOME/.cache/pluto-verification/gobra-v26.09/target/scala-2.13/gobra.jar` |
| OpenJDK | `11.0.28` | `/opt/homebrew/opt/openjdk@11/bin/java` |
| `go2lean` | `v0.1.3` | `$HOME/go/bin/go2lean` |
| Lean 4 / elan | `4.35.0` / `4.5.0` | `$HOME/.elan/bin` |
| `golangci-lint` | `2.13.1` | **Broken on Go 1.27.4** ("export data version 5 > 4"); check patterns by hand and **never claim lint passed**. |

### Useful commands (run from `/Users/philip/go/src/github.com/pschlump/pluto-glm-phase-06/verification`)

**Verify one Dafny file + inspect slow conditions:**
```sh
Z3="$HOME/.cache/pluto-verification/z3-4.16.0/z3-4.16.0-arm64-osx-15.7.3/bin/z3"
dafny verify --solver-path "$Z3" --verification-time-limit 20 --log-format csv dafny/<file>.dfy
# (optional filter while iterating: --filter-symbol ModuleName.Member)
python3 -I /tmp/pluto-phase7-scratch/tools/vctiming.py . 0.5 2>/dev/null | head -10
rm -rf TestResults
```
*Note: `dafny verify dafny/x.dfy` ONLY verifies modules declared in `x.dfy`, NOT included files — so every new `.dfy` file (including `phase11_driver.dfy`) must be added to `verification/Makefile`'s `dafny` target.*

**Verify one Gobra file:**
```sh
export PATH="/opt/homebrew/opt/openjdk@11/bin:/opt/homebrew/bin:$PATH"
Z3_EXE="$HOME/.cache/pluto-verification/z3-4.16.0/z3-4.16.0-arm64-osx-15.7.3/bin/z3" \
  java -jar -Xss128m "$HOME/.cache/pluto-verification/gobra-v26.09/target/scala-2.13/gobra.jar" \
  -i gobra/<pkg>/<pkg>.gobra
```

**Run `go2lean` on one wrapper (NEVER disable its sandbox):**
```sh
export PATH="$HOME/go/bin:$HOME/.elan/bin:/opt/homebrew/bin:$PATH"
go test -v ./go2lean/<pkg>_int ./go2lean/rangekinds
ws="/tmp/pluto-go2lean-p11-<pkg>_int"
rm -rf "$ws"
go2lean compile -workspace "$ws" -module . "./go2lean/<pkg>_int"
go2lean props   -workspace "$ws" -module . -package "github.com/pschlump/pluto/verification/go2lean/<pkg>_int"
go2lean hunt    -prove=false -workspace "$ws" -module .
```

**Definitive full gate (run detached on fingerprinted final tree; ~18–22 min):**
```sh
# 1. Check hygiene first
gofmt -l ..
go vet ./...
test ! -f ../go.sum
(cd .. && go test -count=1 ./bimap ./linked_hash_map ./multiset)
uptime

# 2. Fingerprint tree (excluding verification/results/phase11-report.md)
# 3. Launch detached:
G=/tmp/pluto-phase11-scratch/gate
rm -rf "$G" && mkdir -p "$G"
(nohup sh -c 'export PATH="$HOME/go/bin:$HOME/.elan/bin:/opt/homebrew/opt/openjdk@11/bin:/opt/homebrew/bin:$PATH"; cd /Users/philip/go/src/github.com/pschlump/pluto-glm-phase-06 && date +%s > /tmp/pluto-phase11-scratch/gate/gate.start && make -C verification all > /tmp/pluto-phase11-scratch/gate/gate.log 2>&1; echo $? > /tmp/pluto-phase11-scratch/gate/gate.status; date +%s > /tmp/pluto-phase11-scratch/gate/gate.end' >/dev/null 2>&1 &)
```
Then wait until `$G/gate.status` exists, verify exit code `0`, verify 0 Dafny errors/timeouts/warnings, verify all Gobra targets report 0 errors, verify tree fingerprint matches before/after, fill exact measured figures into `verification/results/phase11-report.md`, and commit on `verify/phase-11-guava-maps-and-multisets`.

---

## 5. Phase 11 Completion Checklist (Every File to Create/Update)

Use Phase 9 (`1d47e89`) and Phase 10 (`cb4ad80`) as exact templates!

- [ ] Dafny models in `verification/dafny/` (0 errors, 0 warnings, zero escape hatches, fast conditions ≤ ~2 s).
- [ ] Verified CLI driver `verification/dafny/phase11_driver.dfy` + differential suite `verification/dafny/phase11_diff_test.go` (supporting `PLUTO_PHASE11_DRIVER=<built .dll>` override for fast mutation checks).
- [ ] Gobra separation-logic proof(s) in `verification/gobra/<pkg>/` + Go differential test `diff_test.go`.
- [ ] `go2lean` wrapper packages in `verification/go2lean/<pkg>_int/` with `TestSpecsHold` + `phase11Wrappers` in `verification/go2lean/rangekinds/oracle_separation_test.go` (zero shared helpers between target functions and `Spec*` oracles).
- [ ] Seeded-bug mutation check: plant 20–30 realistic bugs one at a time across `bimap`, `linked_hash_map`, and `multiset`; verify `phase11_diff_test.go` kills them (close any blind spot exposed); confirm `git diff` on production `.go` files is empty afterwards.
- [ ] Boundary & panic regression suite: `verification/phase11_regressions_test.go` (nil/zero-value tolerance, documented panics, `int` count overflow witnesses, JSON in-place replace checks, any `go2lean` model-gap witnesses).
- [ ] Three SHA-256 manifests (`"status": "verified_phase11"`, `"phase": 11`, `"escape_hatches": []`):
  - `verification/manifests/bimap.json`
  - `verification/manifests/linked_hash_map.json`
  - `verification/manifests/multiset.json`
- [ ] Add `// Phase 11` (`"bimap"`, `"linked_hash_map"`, `"multiset"`) to `requiredPkgs` in `verification/manifests/manifest_test.go`.
- [ ] Update `verification/Makefile` (`regressions`, `dafny`, `GO2LEAN_PKGS`, `gobra`, header comment `Phases 0–11`).
- [ ] Update `.github/workflows/verification.yml` (both path filters, root `go test` package list, verification `go test` Gobra list, titles `Phases 1–11`).
- [ ] Update `verification/README.md` (package count 52, Dafny/go2lean/Gobra counts, Phase 11 entries).
- [ ] Add `== Formal Verification` section to `bimap/README.adoc`, `linked_hash_map/README.adoc`, and `multiset/README.adoc` (detailing exact tool versions, what was proved, and what was NOT proved).
- [ ] Write `verification/results/phase11-report.md` (measured gate numbers, package matrix, solver/mutation findings, cost profile, and explicit "What Phase 11 Does Not Prove" section).
- [ ] Tick off Phase 11 in `docs/formal-proof-todo.md` with measured results and honest caveats.
- [ ] Run `gofmt -l .`, `go vet ./...` in `verification/`, confirm no root `go.sum`, run root tests for all 3 packages, run definitive fingerprinted `make -C verification all` gate, verify 0 errors/warnings, and commit locally on `verify/phase-11-guava-maps-and-multisets` (commit only; no merge, tag, or push).

---

## 6. Hard-Won Solver & Tool Gotchas (Save Yourself Hours!)

### Dafny 4.11 + Z3 4.16
- **Escape-hatch gate (`manifest_test.go`):** forbids non-comment lines matching `^\s*(assume\b|trusted\b|decreases\s+_\b|sorry\b|axiom\b|expect\b|\{:axiom\})` across Dafny, Gobra, and Lean proof files.
- **No 3-variable transitivity quantifiers in sequence-heavy contexts:** make `StrictWeakOrder(cmp)` `{:opaque}` and expose point lemmas (`CmpRefl`, `CmpSym`, `CmpLtLe`, `CmpLeLt`, `CmpEqTrans`) — this took `hash_tab_bt.dfy` from 20 s timeouts to 0.3 s.
- **No `%` inside quantifiers:** for open-addressing `NoHole` invariants, quantify directly over slot index `k` with pure linear `Dist(home, k, n) < Dist(home, i, n)` and trigger `{:trigger slots[i], slots[k]}` (see `verification/dafny/hash_grow.dfy`).
- **Keep nonlinear arithmetic & recursive power-of-two checks opaque:** `{:opaque}` `ThresholdsValid` and `IsPow2`, and add `{:induction false}` on Euclidean division uniqueness lemmas (`ModUnique`/`DivUnique`).
- **Use `{:vcs_split_on_every_assert}`** on heavy methods/lemmas and extract post-loop quantifier reasoning into standalone helper lemmas (`DeleteFuncPost` dropped `hash_tab.dfy` from 16.3 s to 0.3 s).
- **Syntax traps:**
  - Nullable generic class is `C?<T>` (not `C<T>?`).
  - `set`, `nat`, `opened`, `old`, `yield`, `reads`, `by` are keywords/reserved.
  - `A ==> B <==> C` parses as `(A ==> B) <==> C` — always parenthesize `A ==> (B <==> C)`.
  - Inside a `modifies this` method, a `while` loop havocs `this`'s fields unless given a narrower `modifies res` clause or explicit field invariants.
  - Bit-vector `&`, `|`, `^` bind **tighter** than `*`, `+`, shifts (opposite of Go!); never put a `bv64` cast/shift inside an anonymous lambda (Boogie `MaxHolesLambdaLifter` crash — name it as a top-level function); never use variable shift amounts on `bv64`.
  - In constructors, write `new;` before calling `this` predicates/lemmas; `seq(n, i => ...)` reading a field needs `var cur := field;` first.
  - `var x :| x in s` is compilable in a `method`, not in a `function`.

### Gobra v26.09 + Z3 4.16
- No Go generics (`[T any]`) and no range-over-func (`iter.Seq`) — write non-generic `int` specializations plus a Go erasure `diff_test.go`.
- **Never put `exists` or a heap-reading pure function inside a `forall` quantifier** — Silicon will hang in a quantifier loop. Pass a pure ghost `seq[int]` / `set[int]` instead (see `verification/gobra/cuckoo/cuckoo.gobra`).
- `old` is a Gobra keyword (cannot name a struct field `old`).
- Loop invariants are checked top-to-bottom: put `acc(&x.field, 1/2)` BEFORE any expression reading `x.field`.
- Use read-only fractional permission (`1/2`) in loops for unmodified fields so the loop does not havoc them.
- A struct literal `&T{..., ghostField: v}` returns `gpointer[T]`, not `*T` — omit ghost fields from `&T{...}` and assign `t.ghostField = v` on the next line.
- In unbounded-int mode, `uint64` parameters need `requires h >= 0` for `0 <= int(h % uint64(size))`.

### `go2lean v0.1.3`
- Self-check every wrapper oracle against the real Go library (`TestSpecsHold`) **before** running `go2lean`.
- Every top-level function in a wrapper package (including helpers!) is tested for `no_panic` and `no_hang` on arbitrary inputs — guard every slice bound and loop count in helpers!
- Never share a helper between a target function and a `Spec*` oracle (`TestWrapperOraclesAreSeparate` enforces this).
- `go2lean` evaluates `Spec*` on the post-call state (copy slices before mutating in place).
- Known unmodelled features in `go2lean v0.1.3`: `unsafe.Sizeof`, `maps.Copy`, `float64` arithmetic (havoc), bound method values (`fn$bound`, opaque), `iter.Pull` coroutines.

### Host quirks
- `sed` is GNU sed (`sed -i 's/.../.../' file`, no `''`).
- In zsh, never name a loop variable `path` (clobbers `$PATH`).
- Always run Python reading untrusted/scratch data with `python3 -I`.

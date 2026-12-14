# Pluto Formal Verification (`verification/`)

Isolated formal-verification workspace for `github.com/pschlump/pluto` (Phases 0–31; 103 verified packages).

## Isolation contract

- This directory is a separate nested Go module (`verification/go.mod`) that
  references Pluto via `replace github.com/pschlump/pluto => ..`.
- Pluto's root `go.mod` remains zero-dependency (stdlib only), and root
  `go build ./...` / `go test ./...` / `golangci-lint` are unaffected.
- Verifier binaries and built jars live outside the repository under
  `~/.cache/pluto-verification/` (see `tools.versions`).

## Pinned toolchain versions (Phase 0 & Phase 1)

| Program | Pinned version | Details / Source |
|---|---|---|
| Go | `1.27.4` (`darwin/arm64`) | Host Go toolchain (`go.mod` declares `go 1.27.0`) |
| `go2lean` | `v0.1.3` | `github.com/fooexec/go2lean/cmd/go2lean@v0.1.3` |
| `elan` | `4.5.0` | Homebrew `elan-init` |
| Lean 4 / Lake | `4.35.0` / `5.0.0-src+eb6cafb` | `leanprover/lean4:v4.35.0` (commit `eb6cafb7290e8bd5f2937522d8d804f58f02bafc`) |
| Dafny | `4.11.0` | Homebrew `dafny` (run with `--solver-path` → Z3 `4.16.0`) |
| Z3 (pinned solver) | `4.16.0` (64-bit) | Upstream release `z3-4.16.0-arm64-osx-15.7.3.zip` (shared by both Dafny and Gobra) |
| .NET SDK / Runtime | `8.0.134` | Homebrew `dotnet@8` (for `dafny` and `--target:cs` differential driver) |
| Gobra | `v26.09` | `viperproject/gobra` commit `d2c5af5450540c502855e53f4a5af1ba7630c41f` (assembled via `sbt 2.1.2`) |
| Java (OpenJDK) | `11.0.28` | Homebrew `openjdk@11` (for building and running `gobra.jar`) |
| `sbt` | `2.1.2` | Homebrew `sbt` (build-time only, for `sbt assembly`) |

## Layout

| Path | Role |
|---|---|
| `tools.versions` | Pinned tool versions, commits, and cache paths |
| `Makefile` | Reproducible targets (`all`, `manifests`, `regressions`, `dafny`, `dafny-diff`, `go2lean`, `gobra`, `gobra-probes`, `phase11-mutations` through `phase31-mutations`, `doctor`) |
| `specs/` | Shared formal conventions (`README.md`, `common.dfy`, `bheap.dfy`, `common.gobra`) |
| `dafny/` | Verified Dafny models (Phases 1–8; Phase 9: `hash_specs`, `hash_tab`, `hash_tab_dll`, `hash_tab_bt`, `hash_grow`; Phase 10: `cuckoo`, `hash_set`, `set_view`, `set_util`, `map_util`, `iter_util`, `g_lib`; Phase 11: `bimap`, `linked_hash_map`, `multiset`; Phase 12: `multimap`; Phase 13: `table`, `immutable`; Phase 14: BST/splay; Phase 15: AVL/tree-set; Phase 16: red-black/interval trees; Phase 17: B-tree/skip-list; Phase 18: trie/TST/Patricia; Phase 19: substring/suffix-array; Phase 20: source positions/regex/automata; Phase 21: basic graphs/digraphs; Phase 22: generic graph storage/adapters; Phase 23: weighted shortest paths and MSTs; Phase 24: cuts, flow, matching, and assignment; Phase 25: statistics, quantiles, and selection; Phase 26: numerical/geometry models; Phase 27: IEEE special values and rounding-error bounds; Phase 28: Bloom probes/codecs and HLL registers/estimators; Phase 29: classic codec grammars and LZW/CLEAR lockstep; Phase 30: canonical DEFLATE/LZ77 and gzip/zlib framing; Phase 31: LZ4 overlap and bzip2 RLE/BWT/MTF models), CLI drivers, and Go differential tests |
| `go2lean/` | Direct-source concrete wrappers and Go postcondition specs for 53 packages (Phases 1–12 plus Phase 13: `table`, `immutable`; Phase 25: `stats`; Phase 29: `run_length`, `huffman`, `lzw`, `compress_z`), each Phase 7–13 wrapper with a `TestSpecsHold` that checks its own oracles against the library before go2lean runs, plus the `rangekinds/` oracle helpers and `TestWrapperOraclesAreSeparate`, which keeps each function under test from sharing a helper with its spec oracle |
| `gobra/` | Separation-logic proofs and Go differential tests for `sll`, `bag`, `queue_dll`, `dqueue`, and `dll` (Phases 1–3), `binomial_queue`'s `link`/`newNode`/`minRoot` (Phase 6), `hash_tab` (Phase 9), `cuckoo` kick-chain rollback and `set_view.MutableView` live write-through ownership (Phase 10), and bounded `bimap`, `linked_hash_map`, and `multiset` models (Phase 11), and a bounded `multimap` live-view model (Phase 12), bounded `table` and defensive-copy `immutable` models (Phase 13), and bounded `binary_tree`/`splay_tree` ownership and rotation proofs (Phase 14), bounded AVL/red-black/interval/B-tree/skip-list models (Phases 15–17), trie/TST/Patricia and string/suffix models (Phases 18–19), bounded source-position/regex/NFA/DFA models (Phase 20), and bounded graph/digraph/symbol-graph models (Phase 21), and bounded generic-graph storage models (Phase 22), and bounded weighted-graph relaxation/certificate models (Phase 23), and bounded cut/flow/matching/assignment models (Phase 24), and bounded probabilistic probe/register models (Phase 28), and bounded DEFLATE/gzip/zlib framing models (Phase 30), plus Go-subset probes (`generics_spike/`) |
| `manifests/` | Machine-readable proof manifests (`*.json`, 103 packages) + automated SHA-256 & escape-hatch verifier (`manifest_test.go`) |
| `regressions_test.go`, phase-specific `*_regression*_test.go` files | Deterministic regression tests pinning edge cases and counterexamples from verification |
| `results/` | Phase reports (`phase0-report.md` through `phase31-report.md`) |
| `../.github/workflows/verification.yml` | Linux CI workflow rerunning manifests, regressions, Dafny, `go2lean`, and Gobra on every PR/push |

## Quick run

From this directory (`verification/`):

```sh
make doctor       # check local toolchain pins
make manifests    # verify SHA-256 source hashes & zero escape hatches
make regressions  # run every phase's edge-case regressions, the go2lean wrapper self-checks & the Gobra differential tests
make dafny        # verify all 107 Dafny files with pinned Z3 4.16.0
make dafny-diff   # run Go differential tests against compiled Dafny models
make go2lean      # compile, generate specs, and run search on all 53 packages
make gobra        # verify common.gobra, the comparator probe, and 49 package proofs
make phase11-mutations # kill 24 one-at-a-time production mutations
make phase12-mutations # kill 16 one-at-a-time production mutations
make phase13-mutations # kill 16 one-at-a-time production mutations
make phase14-mutations # kill 12 one-at-a-time production mutations
make phase15-mutations # kill 12 one-at-a-time production mutations
make phase16-mutations # kill 14 one-at-a-time production mutations
make phase17-mutations # kill 16 one-at-a-time production mutations
make phase18-mutations # kill 20 one-at-a-time production mutations
make phase19-mutations # kill 19 one-at-a-time production mutations
make phase20-mutations # kill 20 one-at-a-time production mutations
make phase21-mutations # kill 16 one-at-a-time production mutations
make phase22-mutations # kill 20 one-at-a-time production mutations
make phase23-mutations # kill 20 one-at-a-time production mutations
make phase24-mutations # kill 20 one-at-a-time production mutations
make phase25-mutations # kill 22 one-at-a-time production mutations
make phase26-mutations # kill 30 one-at-a-time production mutations
make phase27-mutations # kill 12 one-at-a-time production mutations
make phase28-mutations # kill 24 one-at-a-time production mutations
make phase29-mutations # kill 39 one-at-a-time production mutations
make phase30-mutations # kill 24 one-at-a-time production mutations
make phase31-mutations # kill 31 one-at-a-time production mutations
make all          # run all of the above
```

## Counterexample workflow

Any counterexample produced by `go2lean`, Dafny, or Gobra is promoted into a
deterministic Go test in `verification/regressions_test.go` (and, if it reveals
a defect in production code, also added to the package's own `*_test.go`).
A counterexample that does *not* reproduce on the real Go code is recorded in
the package manifest under `known_spurious_counterexamples` together with the
evidence, so that a model gap is never mistaken for either a defect or a clean
run; `manifest_test.go` carries that field through. A third kind exists: a
counterexample that DOES reproduce on real Go but betrays a wrong assumption
in the verification harness itself (a wrapper's oracle), not a defect in the
library. Then the harness is fixed and the witness is pinned as a regression of
the library's true behaviour (`TestFibHeapGo2leanWrapperWitness`, Phase 6).
The Phase 7 range wrappers add a guard in front of go2lean: each wrapper package's
`TestSpecsHold` checks every one of its spec oracles against the library on a
small, exhaustive window (`verification/go2lean/*_int/*_test.go`, and
`rangekinds/rangekinds_test.go` for the shared endpoint arithmetic). In Phase 7 it
caught four wrong oracles before go2lean could report them as counterexamples —
a span includes the gap, `Range.IsEmpty` is endpoint equality rather than "holds
no integer", `Equal` compares only the bounds present, and `Put`'s fragments are
decided by bounds ("closed beats open"), not by integers. The two reports go2lean
does make on `sparse_vector` (`Clone`, `Plus`) are model gaps — `maps.Copy` is not
modelled — and are pinned on the real code by `TestGo2leanWitnesses`.
The Phase 8 wrappers (`crc_int`, `hashing_int`, `bitmap_int`) are under the same rule, and
`TestSpecsHold` and go2lean between them caught three mistakes in the wrappers'
own oracles and harness before anything was reported against the library. `math_util`
has no wrapper: every bound of its checked functions comes from `unsafe.Sizeof`, which
go2lean v0.1.3 treats as an arbitrary value (Phase 8 report, §3.4).
Changing a verified production source file invalidates its SHA-256 in
`verification/manifests/<pkg>.json`; re-verify all routes for that package and
update its manifest before merging.

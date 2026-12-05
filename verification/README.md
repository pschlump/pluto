# Pluto Formal Verification (`verification/`)

Isolated formal-verification workspace for `github.com/pschlump/pluto` (Phases 0–5; 24 verified packages).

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
| `Makefile` | Reproducible targets (`all`, `manifests`, `regressions`, `dafny`, `dafny-diff`, `go2lean`, `gobra`, `gobra-probes`, `doctor`) |
| `specs/` | Shared formal conventions (`README.md`, `common.dfy`, `bheap.dfy`, `common.gobra`) |
| `dafny/` | Verified Dafny models (Phase 1: `shell_sort`, `heap`, `union_find`, `merge_sort`; Phase 2: `stack`, `queue`, `evicting_queue`; Phase 3: `quicklist`, `stream`; Phase 4: `quick_sort`, `heap_sort`, `multiway_merge`, `string_sort`, `ordering`; Phase 5: `priority_queue`, `multiway_pq`, `stable_pq`, `min_max_pq`, `index_pq`), CLI drivers, and Go differential tests |
| `go2lean/` | Direct-source concrete wrappers and Go postcondition specs for 19 packages (`shell_sort`, `heap`, `union_find`, `merge_sort`, `stack`, `queue`, `evicting_queue`, `bag`, `quicklist`, `quick_sort`, `heap_sort`, `multiway_merge`, `string_sort`, `ordering`, `priority_queue`, `multiway_pq`, `stable_pq`, `min_max_pq`, `index_pq`) |
| `gobra/` | Separation-logic proofs and Go differential tests for `sll`, `bag`, `queue_dll`, `dqueue`, and `dll`, plus Go-subset probes (`generics_spike/`) |
| `manifests/` | Machine-readable proof manifests (`*.json`, 24 packages) + automated SHA-256 & escape-hatch verifier (`manifest_test.go`) |
| `regressions_test.go` | Deterministic regression tests pinning edge cases and counterexamples from verification |
| `results/` | Phase reports (`phase0-report.md`, `phase1-report.md`, `phase2-report.md`, `phase3-report.md`, `phase4-report.md`, `phase5-report.md`) |
| `../.github/workflows/verification.yml` | Linux CI workflow rerunning manifests, regressions, Dafny, `go2lean`, and Gobra on every PR/push |

## Quick run

From this directory (`verification/`):

```sh
make doctor       # check local toolchain pins
make manifests    # verify SHA-256 source hashes & zero escape hatches
make regressions  # run Phase 1 edge-case regressions & sll differential test
make dafny        # verify all 6 Dafny files with pinned Z3 4.16.0
make dafny-diff   # run Go differential tests against compiled Dafny models
make go2lean      # compile, generate specs, and run search on all 4 packages
make gobra        # verify common.gobra, comparator probe, and sll.gobra
make all          # run all of the above
```

## Counterexample workflow

Any counterexample produced by `go2lean`, Dafny, or Gobra is promoted into a
deterministic Go test in `verification/regressions_test.go` (and, if it reveals
a defect in production code, also added to the package's own `*_test.go`).
A counterexample that does *not* reproduce on the real Go code is recorded in
the package manifest under `known_spurious_counterexamples` together with the
evidence, so that a model gap is never mistaken for either a defect or a clean
run; `manifest_test.go` carries that field through.
Changing a verified production source file invalidates its SHA-256 in
`verification/manifests/<pkg>.json`; re-verify all routes for that package and
update its manifest before merging.

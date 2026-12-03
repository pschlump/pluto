# Pluto Formal Verification (`verification/`)

Isolated formal-verification workspace for `github.com/pschlump/pluto`.

## Isolation contract

- This directory is a separate nested Go module (`verification/go.mod`) that
  references Pluto via `replace github.com/pschlump/pluto => ..`.
- Pluto's root `go.mod` remains zero-dependency (stdlib only), and root
  `go build ./...` / `go test ./...` / `golangci-lint` are unaffected.
- Verifier binaries and built jars live outside the repository under
  `~/.cache/pluto-verification/` (see `tools.versions`).

## Pinned toolchain versions (Phase 0)

| Program | Pinned version | Details / Source |
|---|---|---|
| Go | `1.27.4` (`darwin/arm64`) | Host Go toolchain (`go.mod` declares `go 1.27.0`) |
| `go2lean` | `v0.1.3` | `github.com/fooexec/go2lean/cmd/go2lean@v0.1.3` |
| `elan` | `4.5.0` | Homebrew `elan-init` |
| Lean 4 / Lake | `4.35.0` / `5.0.0-src+eb6cafb` | `leanprover/lean4:v4.35.0` (commit `eb6cafb7290e8bd5f2937522d8d804f58f02bafc`) |
| Dafny | `4.11.0` | Homebrew `dafny` |
| Z3 (Dafny backend) | `5.4.1` (64-bit) | Homebrew `z3` (Dafny runtime dependency) |
| .NET SDK / Runtime | `8.0.134` | Homebrew `dotnet@8` (for `dafny` and `--target:cs` differential driver) |
| Gobra | `v26.09` | `viperproject/gobra` commit `d2c5af5450540c502855e53f4a5af1ba7630c41f` (assembled via `sbt 2.1.2`) |
| Z3 (Gobra backend) | `4.16.0` (64-bit) | Upstream release `z3-4.16.0-arm64-osx-15.7.3.zip` (Gobra CI-tested version) |
| Java (OpenJDK) | `11.0.28` | Homebrew `openjdk@11` (for building and running `gobra.jar`) |
| `sbt` | `2.1.2` | Homebrew `sbt` (build-time only, for `sbt assembly`) |

## Layout

| Path | Role |
|---|---|
| `tools.versions` | Pinned tool versions, commits, and cache paths |
| `Makefile` | Reproducible verification targets (`all`, `dafny`, `dafny-diff`, `go2lean`, `gobra`, `gobra-probes`, `doctor`) |
| `specs/` | Shared formal conventions (`README.md`, `common.dfy`, `common.gobra`) |
| `dafny/` | Verified Dafny models (`shell_sort.dfy`, `heap.dfy`), executable CLI driver (`driver.dfy`), and Go differential tests (`diff_test.go`) |
| `go2lean/` | Concrete `int` wrappers and Go postcondition specs directly importing `pluto/shell_sort` and `pluto/heap` |
| `gobra/` | Separation-logic `sll` verification (`sll/sll.gobra`) and Go-subset capability probes (`generics_spike/`) |
| `results/phase0-report.md` | Measured timings, annotation/proof ratios, unsupported constructs, TCB inventory, and Phase 0 Gate verdict |

## Quick run

From this directory (`verification/`):

```sh
make doctor       # check local toolchain pins
make dafny        # verify common.dfy, shell_sort.dfy, heap.dfy, driver.dfy
make dafny-diff   # run Go differential tests against compiled Dafny models
make go2lean      # compile, generate specs, and run bounded/exhaustive search
make gobra        # verify common.gobra, comparator probe, and sll.gobra
make all          # run all of the above
```

See `results/phase0-report.md` for full Phase 0 measurements and the selected
Phase 1 architecture.

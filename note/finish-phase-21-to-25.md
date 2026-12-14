Completed Phases 21–25 in the isolated worktree. The soak worktree was not modified.

Local commits on `verify/phase-25-stats-and-quantiles`:

- `d1ddb82` — Phase 21 basic graphs
- `ce97c91` — Phase 22 generic graph
- `313f625` — Phase 23 shortest paths and MST
- `bb3908b` — Phase 24 cuts, matching, and flow
- `c2a1d4b` — Phase 25 statistics and quantiles

Verification results:

- Full cumulative `make all` passed for Phases 0–25.
- Full repository `go test -count=1 ./...` passed.
- All 96 Dafny files, 43 Gobra models, 49 go2lean packages, and 86 manifests passed.
- Phases 21–25 mutation campaigns killed **98/98** mutations: 16, 20, 20, 20, and 22 respectively.
- Reports are in `verification/results/phase21-report.md` through `verification/results/phase25-report.md`.

Phase 25 uncovered and fixed a real defect in `stats/paired.go:54`: `PairedAccumulator.Merge` omitted a weighting factor from its cross-product correction. The new contiguous-split regression confirms merged regression results now match direct accumulation exactly. The corrected source hashes are pinned in `verification/manifests/stats.json`.

The worktree is clean.

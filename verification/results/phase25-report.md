# Phase 25 Verification Report — Statistics and quantiles

Status: complete locally on December 13, 2026. One production defect was corrected in `stats/paired.go`; the exact new source hashes are pinned in `manifests/stats.json`.

## Production correction

A deterministic 50-pair collinear regression split 17/33 exposed an incorrect paired-merge correction. The former `Δx·Δy·nB` term omitted the `nA/(nA+nB)` factor, producing slope `6.921968787515006` instead of `3` while X/Y variances stayed correct. `PairedAccumulator.Merge` now uses `(other.X.mean - mergedX.mean)·Δy·nB`, the centered form that includes the required weight. Dafny proves that this merge preserves both the combined mean and product for collinear inputs; the real-Go regression checks merge, slope, transformation, and inverse round trips.

## Evidence

- `dafny/stats.dfy`: 33 Dafny-verified units, zero errors. The model covers bounded partition progress, target subranges, median-of-medians descent, Welford online/merge laws, paired collinear merge, min/max semantics, and exact rational Type-7 results.
- `dafny/phase25_driver.dfy`: 5 verified units, zero errors; executable rational rank/interpolation oracle.
- `dafny/phase25_diff_test.go`: 80 deterministic random trials with n=1..9, scales 1..4, all indexes, exact-rank cases, and input-preservation checks against real `stats.Quantiles`.
- `phase25_regression_test.go`: direct-versus-merged Welford moments over 100 random data sets and every split; bit-for-bit `math.Min`/`math.Max` parity over NaN, signed zero, and infinities; NaN pre-scan and error precedence; sorted/reverse/organ-pipe/duplicate-heavy selection through n=257; infinity interpolation; paired merge and transformations.
- `go2lean/stats_int`: direct-source compilation, props, and bounded hunt completed. All three properties (no panic, no hang, successful exact-rank result) had no counterexample in 2,000 random trials; the spec reported 12/16 generated mutants failing. The compile report marks floating-point comparisons/arithmetic partial, so this route does not claim IEEE value correctness.
- `phase25_mutations.py`: 22/22 one-at-a-time exact-source mutations killed, including restoration of the former paired-merge defect. Equivalent pivot-quality/cutoff candidates were replaced by target-boundary and median-bookkeeping mutations.

## Limits

Dafny's exact real arithmetic and rational quantile outputs model mathematical Type-7 behavior; the Go comparison allows only final floating-point rounding tolerance. Go tests separately pin IEEE NaN/Inf and signed-zero behavior. Partition and selection progress are bounded models, not unbounded Go execution-time proofs. go2lean's floating-point operations are partially modeled as documented in the manifest.

# Phase 26 Verification Report — Exact numerical and geometry layer

Status: complete locally on December 13, 2026. Production Go source is unchanged; exact source hashes are pinned in the five Phase 26 manifests.

## Evidence

- `dafny/numerical_geometry.dfy`: 36 Dafny-verified units, zero errors. The model covers exact integer orientation and convolution, matrix solution certificates, exhaustive closest/farthest distances, k-d split containment and coverage, bit spread/gather/interleave identities, and touching-range coverage.
- `dafny/phase26_driver.dfy`: 5 verified units, zero errors. `phase26_diff_test.go` compares 50 deterministic trials each for convolution and pair distances, 50 interleave trials, and 30 geohash encodes with real Go implementations.
- `phase26_regression_test.go`: direct DFT and inverse-FFT checks, padded linear convolution, Gaussian/Jordan solutions and dual objective agreement, counterclockwise corner-only hulls, k-d tree comparison with `PointSet`, decoded-cell containment, neighbors, and conservative geohash ranges.
- `phase26_mutations.py`: 30/30 one-at-a-time exact-source mutations killed across FFT/convolution, Gauss/Jordan, geometry, k-d tree, and geohash/range code. Behaviorally equivalent coordinate-step and range-normalization candidates were replaced by observable stepping and endpoint mutations.
- SHA-256 manifests cover all ten verified production files for `fft`, `gauss`, `geometry`, `kd_tree`, and `geo`.

## Limits

Dafny uses exact integer arithmetic for certificates and models. FFT, linear algebra, and geometry floating-point results are checked by independent executable oracles with documented tolerances; this phase does not claim an IEEE-754 rounding-error bound. The nearest-k regression honors the contract that membership among points tied at the cutoff is unspecified while checking selected distances and deterministic ordering.

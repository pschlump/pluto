# Phase 27 — IEEE-754 special values and rounding-error bounds

## Scope

Phase 27 adds the floating-point assurance layer for `g_lib`, `geometry`, and
`stats`, with error-bound instantiations for the Phase 25–26 Welford, FFT, and
Gauss algorithms. No production Go source changed in this phase.

## Verified model

`verification/dafny/ieee754.dfy` verifies **36 units with 0 errors** using Dafny
4.11.0 and Z3 4.16.0. It proves:

- degenerate `CCW(a,b,b) == 0` and NaN orientation behavior;
- signed-zero minimum/maximum identities;
- a recursive two-rounded-operation relative-error bound and its step bound;
- Welford, FFT butterfly, and Gauss correction instantiations.

The rounding model uses exact real values with an explicit relative-error unit.
It is not a bit-level model of all float64 hardware rounding and overflow.
Those behaviors, including finite-coordinate intermediate overflow, are pinned
by real-Go witnesses.

## Executable evidence

`verification/phase27_regression_test.go` checks 100 deterministic finite point
pairs for degenerate FMA-pinned orientation, NaN/Inf geometry and rectangle
predicates, nonfinite Welford accumulation and merging, and bitwise
`math.Min`/`math.Max` parity. Same-sign infinity cases distinguish stable means
from NaN means. The real-Go Phase 27 tests pass.

`verification/phase27_mutations.py` establishes **12/12 exact-source mutations
killed** across product rounding, orientation comparisons, inclusive rectangle
predicates, NaN rejection, nonfinite accumulation, extrema, and infinity means.

## Reproduction

```sh
cd verification
dafny verify --solver-path "$HOME/.cache/pluto-verification/z3-4.16.0/z3-4.16.0-arm64-osx-15.7.3/bin/z3" dafny/ieee754.dfy
go test -count=1 . -run Phase27
make phase27-mutations
```

The Phase 27 evidence and limitations are linked from the `g_lib`, `geometry`,
and `stats` manifests. `make all` includes the model and mutation campaign.

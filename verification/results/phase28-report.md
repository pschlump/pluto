# Phase 28 — Probabilistic structures

**Status:** verified locally  
**Branch:** `verify/phase-28-probabilistic-structures`  
**Packages:** `bloom`, `bloom_filter`, `hyperloglog`

## Evidence

- `dafny/probabilistic.dfy`: 35 verified units, 0 errors. Proves bounded
  Kirsch–Mitzenmacher and Guava probes, set/no-false-negative and OR-merge laws,
  HLL index/rank bounds, register-max monotonicity/idempotence, saturation-power
  monotonicity, and the standard-error arithmetic bound.
- `dafny/phase28_driver.dfy`: 3 verified units, 0 errors. Differential tests
  compare 100 randomized double-hash streams and 200 hash/rank decompositions.
- Bounded Gobra models for all three packages verify with 0 errors.
- Real-Go regressions independently reconstruct classic Bloom bytes from the
  frozen Murmur2/SuperFastHash definitions and generic PBF1 bytes through the
  public `hashing.HashObject` path. They cover partition merges, PBF1/Guava/dense
  codec rejection, HLL packed-register max, cache behavior, LinearCounting, and
  empirical FPP/cardinality bounds.
- `phase28_mutations.py`: 24/24 exact-source mutations killed, covering probe
  arithmetic, bit updates, counters, merges, codecs, probe-sink encoding, HLL
  registers, cache invalidation, and estimator selection.

The probabilistic claims are deliberately scoped: FPP and Ertl cardinality
accuracy use their formulas plus deterministic empirical checks. The formal
models prove the deterministic transitions and arithmetic bounds, not a complete
stochastic theorem about hash distributions or estimator convergence.

Production Go source is unchanged. SHA-256 manifests pin every production file.

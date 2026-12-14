# Phase 35 — LRU, LFU and TinyLFU caches

Status: verified on 2026-12-13.

## Scope

`lru`: recency updates, eviction order, eviction veto and soft-cap behavior. `lfu`: Redis-style logarithmic counters, saturating decay, 16-bit clock wrap, decay-time configuration and reset semantics. `tiny_lfu`: window/probation/protected segmentation, strict frequency admission, weighted size accounting, eviction veto and statistics.

## Evidence

- `verification/dafny/cache_policies.dfy`: proved decay bounds, touch membership/length and segment bounds; exact decay, wraparound and recency examples.
- Executable Dafny differential: 1,280 critical counter/period pairs and capacities 1 through 512.
- Real-Go regressions: LRU recency/veto, LFU clock/reset/decay, TinyLFU admission/weights, segment bounds and veto invariants.
- Package-level boundary tests cover all counter values at critical decay periods and direct wraparound arithmetic.
- `python3 verification/phase35_mutations.py`: six exact-source mutants covering each policy.

## Bounds and assumptions

The Dafny model fixes pure policy arithmetic, not Go pointers, hashing or randomized draws. Real implementations are exercised by package tests; LFU probability-dependent behavior is tested through its deterministic core. A cache with every eviction candidate vetoed may exceed its configured capacity.

## Checklist

- [x] SHA-256 manifests
- [x] Dafny model and executable differential
- [x] real-Go regression and package tests
- [x] mutation testing
- [x] README Formal Verification sections and roadmap

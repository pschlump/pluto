# Phase 36 verification report

## Scope

`cache` and `intern`.

## Evidence

- `verification/specs/cache_intern.tla` models interleaved cache miss/load/publish/evict transitions and two intern readers with delayed publication and write-lock rechecks. TLC 2.20 (pinned `tla2tools.jar` release v1.8.0) exhaustively checked 153 distinct states at depth 10 with no invariant violations.
- Real-Go regression tests exercise eight callers sharing one cache load, write expiration and snapshot removal, and equal-value intern races. The package intern test uses a blocking equality callback to hold both readers on the initial miss, forcing the second writer to recheck under the write lock.
- `go test -race` passed for both packages.
- SHA-256 manifests and Formal Verification README sections were generated for both packages.

## Mutation analysis

Four exact-source mutations cover the intern write-lock recheck and table growth threshold, cache write-expiration comparison, and capacity-eviction bound. All 4/4 were killed. Every mutation was restored in `finally`.

## Claim boundary

The TLA+ result is a bounded protocol model, not a proof of the Go implementation. The differential regressions connect the modeled single-flight, representative, expiration, and capacity properties to concrete Go behavior. Scheduler, runtime, hashing, and wall-clock behavior remain trusted.

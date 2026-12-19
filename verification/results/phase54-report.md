# Phase 54 — external sort verification

## Scope

- Production package: `external_sort`.
- Dafny model: `verification/dafny/external_sort.dfy`, reusing `sequence_algorithms.dfy` for stable run construction and `multiway_merge.dfy` for stable k-way merge.
- Protocol model: `verification/specs/external_sort_protocol.tla` and its finite TLC configuration.
- Independent arithmetic/protocol model: `verification/gobra/external_sort_protocol/external_sort_protocol.gobra`.
- Real-Go regressions: `verification/phase54_regression_test.go` and the production package suite.
- Exact-source mutations: `verification/phase54_mutations.py` (9 semantic/resource-lifecycle mutants).

## Verified properties

- `MakeRunsCorrect` proves that bounded initial runs are sorted, retain equal-key input order, and preserve the complete record multiset. `MergeRound` proves bounded-fan-in progress; `MergeToOne` terminates and produces one sorted run. `ExternalSort` establishes key order, stability by original serial, and exact multiset preservation for serial-ordered input with `runSize > 0` and `fanIn >= 2`.
- Dafny verifies 112 obligations in `external_sort.dfy` with pinned Z3. The reused `multiway_merge.dfy` model separately proves stable k-way merge with termination.
- The TLA+/PlusCal-style state model covers monotonically issued run names, live/open run sets, bounded merge fan-in, final-output streaming, failure, cancellation, and deferred workspace cleanup. TLC completed with 778 generated states, 299 distinct states, and maximum depth 12, with no invariant violations.
- Gobra verifies the fresh-name quantifier, merged-run-count decrease, `fanIn + 1` descriptor bound, terminal cleanup predicate, and two ghost lemmas with zero errors. This is an independent bounded protocol/arithmetic model, not a verification of the generic Go source.

## Differential and mutation checks

- One hundred seeded real-Go trials vary input length (0–349), run size (1–19), fan-in (2–8), and buffer size. Records contain duplicate keys and original serials; output is compared element-for-element with `slices.SortStableFunc`. Every trial also checks private-workspace removal.
- Failure/cancellation regressions check `errors.Is` propagation and workspace removal after output failure and context cancellation. Production tests additionally cover malformed/truncated input, codec/comparison/input errors, cleanup joins, invalid configuration, multipass merge counts, and sampled memory behavior. Both suites pass under the race detector.
- Exact-source mutations cover initial-run stability, value and equal-key heap ordering, run-name reuse, merge-round retention, unread suffixes, decode counts, output emission, and cleanup. Final result: 9/9 killed.

## Claim boundary

The deductive proof concerns the sequence model and its stability/multiset laws. Filesystem behavior, actual descriptor lifetime, errors, cancellation, caller-owned memory, and concrete Go statements are checked by the bounded protocol models and real-Go tests. The TLA+ configuration fixes `MaxRuns = 5` and `MaxFanIn = 2`; it is a finite protocol model, and no unbounded TLC or whole-program Gobra claim is made.

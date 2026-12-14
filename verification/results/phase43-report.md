# Phase 43 verification report

## Scope

`aho_corasick`, `bm25`, `edit_distance`, and `rank_fusion`.

## Evidence

- `verification/dafny/lexical_ranking.dfy` verifies first-match correctness, nonnegative edit distance with zero identical-string distance, reciprocal-rank monotonicity, and transitive stable ordering. Dafny verified 10 declarations with no errors.
- `verification/dafny/phase43_diff_test.go` compares 30 matching cases, 36 edit-distance cases, and eight reciprocal-rank values between Dafny and real Go.
- Real-Go regressions check byte-at-a-time Aho–Corasick stream equivalence, duplicate/rank aggregation and stable fusion ordering, and bounded nonnegative BM25 results.
- All four production package suites passed. SHA-256 manifests and README Formal Verification sections record the source boundary.

## Mutation analysis

Six exact-source mutations broke output-chain traversal, stream offsets, substitution cost, BM25 top-k replacement, earliest-rank retention, and descending fusion order. Real package tests killed 6/6. Every source was restored in `finally`.

## Claim boundary

The Dafny first-match and dynamic-programming models are bounded executable specifications, not a proof of every production optimization. Real-Go differential and package tests establish agreement for the enumerated cases. Floating-point BM25 behavior and Unicode decoding retain Go/IEEE semantics.

# Phase 48 verification report

Scope: `count_min` and `ddsketch`.

## Proofs and checks

- `verification/dafny/countmin_ddsketch.dfy` verifies 14 declarations. It proves
  minimum-counter lower bounds, pointwise merge totality, bounded nearest-rank
  arithmetic, and selection of a nonempty bucket. Overflow guards are modeled
  explicitly.
- `verification/gobra/count_min/count_min.gobra` verifies the overflow guard;
  `verification/gobra/ddsketch/ddsketch.gobra` verifies nearest-rank bounds and
  quantile-domain validation.
- The Dafny differential test checks merged Count-Min totals and DDSketch rank
  arithmetic. Real-Go tests compare estimates with exact reference counts,
  compare merged and direct quantiles bit-for-bit, and cover signed/zero order.
  Package-internal tests prove counter/bucket and merge overflow leave all
  counters unchanged.
- Eleven exact-source mutations were killed: estimate minimum, total and cell
  overflow, merged cells, Clear total, nearest rank, negative ordering, negative
  values, bucket representatives, merged total, and compatibility.

## Claim boundary

The standard Count-Min epsilon/delta guarantee depends on hash independence and
remains a probabilistic assumption. Existing accuracy tests provide empirical
evidence. DDSketch logarithmic mapping and floating-point relative accuracy are
checked against exact sorted values in production tests; the Dafny model proves
integer rank, count, and selection laws rather than IEEE-754 logarithm/error
bounds.

# Phase 19 verification report

Date: 2026-12-13

## Scope

- `substring`: raw-byte KMP, Boyer–Moore bad-character search, and deterministic
  Las Vegas Rabin–Karp search.
- `suffix_array`: byte-lexicographic suffix order, adjacent LCP and inverse rank,
  longest repeated substring, and separator-based two-string LCS.

No production Go source was changed. The branch is
`verify/phase-19-strings-and-suffix-array`; source hashes and exact assumptions
are recorded in `verification/manifests/substring.json` and
`verification/manifests/suffix_array.json`.

## Dafny 4.11.0 + Z3 4.16.0

- `verification/dafny/substring.dfy`: 23 verification units, 0 errors. Proves
  proper-border restart behavior, longest valid transitions, rightmost-byte
  tables, positive skip arithmetic, rolling-hash updates, and exact candidate
  verification over arbitrary finite byte sequences.
- `verification/dafny/suffix_array.dfy`: 36 verification units, 0 errors. Proves
  lexical transitivity/totality, complete sorted suffix permutations, exact LCP
  tables, inverse rank, maximum adjacent-LCP repeated substrings, separator
  selection, and maximum cross-half adjacent-LCP common substrings. Ties retain
  the first sorted position.
- `verification/dafny/phase19_driver.dfy`: 13 verification units, 0 errors.
- No assumptions, axioms, `assume`, or `decreases _` escape hatches.

The Dafny implementation is an executable functional specification, not
translation-validated Go. In particular, production prefix doubling and Kasai
construction are checked against the sorted/LCP specification rather than
claimed to have a line-by-line proof.

## Gobra v26.09 + Z3 4.16.0

- `verification/gobra/substring/substring.gobra`: 0 errors. A bounded two-state,
  256-symbol DFA proves slice ownership and exact Step/Set; a 256-entry
  bad-character table proves exact positive Skip; pure rolling updates prove
  their arithmetic formulas.
- `verification/gobra/suffix_array/suffix_array.gobra`: 0 errors. Finite
  text/order slices prove ownership, equal lengths, suffix bounds, duplicate-free
  order, exact At, bounded successful Rank, and fuel-bounded Prefix comparison.

The Gobra Rank postcondition intentionally proves only a bounded successful
index; exact inverse rank, sortedness, LCP maxima, and LCS semantics reside in
Dafny and the differential checks. No arbitrary-length production constructor
loop is claimed by the bounded DFA model.

## Differential and regression evidence

From `verification/dafny`, `go test -run Phase19 -count=1 -v` passed:

- `TestPhase19SubstringDiff`: 80 seeded trials × 100 operations, comparing KMP,
  Boyer–Moore, and Rabin–Karp with `strings.Index` and the compiled Dafny model.
  Inputs include arbitrary binary bytes and planted matches.
- `TestPhase19SuffixArrayDiff`: 80 trials × 5 mixed binary texts (400 arrays),
  comparing complete order, LCP, inverse-rank, and longest-repeated traces.
- `TestPhase19LCSDiff`: 80 trials × 20 pairs (1,600 pairs), including exact
  first-sorted tie behavior.

`go -C verification test -run Phase19 -count=1 .` passed. Deterministic tests
exhaustively check 5,080 text/pattern pairs for all searchers and 1,093 strings
for suffix order, LCP, rank, selection, and repeated substrings. They also pin
nil/zero receivers, empty patterns, binary data, invalid indexes, separator
exhaustion with all 256 bytes, and known LCS ties.

`go test ./substring ./suffix_array` passed.

## Mutation campaign

`python3 verification/phase19_mutations.py`: **19/19 killed**. Targets include
KMP mismatch/match/restart transitions and match positions; Boyer–Moore
rightmost tables, skip signs and clamping; Rabin–Karp leading powers, rolling
updates and both verification guards; suffix terminal ranks, ordering, class
construction, Kasai reuse and repeated-substring choice; and LCS cross-half and
separator logic. Two initial mutants survived because they were behaviorally
equivalent on the tested semantics; they were replaced with independently
incorrect skip and same-half-pair mutants before the complete 19/19 run.

## Full cumulative gate

`/usr/bin/time -p make all` from `verification/` passed all Phase 0–19 targets.
Timing: real 2070.64 s, user 4166.16 s, sys 1002.55 s. The gate ended with the
Phase 19 campaign at 19/19 killed. An earlier attempt under concurrent Gobra
load timed out on the pre-existing `hash_grow` Dafny proof; the isolated rerun
passed without changing that proof.

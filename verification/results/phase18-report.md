# Phase 18 — Trie, ternary search trie, and Patricia trie

Date: 2026-12-13
Branch: `verify/phase-18-trie-tst-patricia`

## Scope and gate

Phase 18 covers `trie` (3 production Go files), `tst` (3), and
`patricia_trie` (5). The proof routes are Dafny 4.11.0 with Z3 4.16.0,
Gobra v26.09 with Z3 4.16.0, executable Dafny differential tests,
deterministic real-Go regressions, a mutation campaign, and the complete
`make -C verification all` gate. Production Go is unchanged.

## Measured results

- `verification/dafny/trie.dfy`: **18 verification units, 0 errors**. It proves
  byte-lexicographic ordering including empty keys, exact association-list
  updates, prefix and single-byte-dot queries, longest-prefix completeness,
  and unbounded recursive R-way insert/lookup/delete lemmas.
- `verification/dafny/tst.dfy`: **7 verification units, 0 errors** over
  unbounded finite ternary nodes. It proves nonempty-key lookup, inserted-key
  presence, deleted-key absence, and the modeled pruning cases.
- `verification/dafny/patricia_trie.dfy`: **26 verification units, 0 errors**.
  It proves marker/MSB-first encoding behavior, prefix critical bits,
  first-difference search, exact-leaf descent, and the fueled Redis glob model.
- `verification/dafny/phase18_driver.dfy`: **17 verification units, 0 errors**
  and compiles as the executable specification.
- `TestPhase18TrieDiff`, `TestPhase18TSTDiff`, and
  `TestPhase18PatriciaDiff`: **80 seeded trials × 80 operations each**,
  comparing complete snapshots and lookups with prefix, wildcard, longest-prefix,
  glob, and critical-bit queries as applicable.
- `verification/gobra/trie/trie.gobra`, `verification/gobra/tst/tst.gobra`, and
  `verification/gobra/patricia_trie/patricia_trie.gobra`: **0 errors each**.
  They prove bounded pointer ownership, exact sizes, navigation, insertion,
  critical-bit splitting, and pruning/sibling-collapse cases.
- `verification/phase18_regressions_test.go` passes raw invalid-UTF-8 and binary
  keys, empty-key behavior, duplicate payload replacement, byte ordering,
  pruning and sibling collapse, glob classes/escapes/empty-key semantics, and
  the recursion cutoff.
- `python3 verification/phase18_mutations.py`: **20/20 one-at-a-time production
  mutants killed**. Covered trie/TST counts, links, traversal, pruning and query
  navigation; Patricia encoding, critical bits, split placement, deletion and
  longest-prefix descent; glob negation, reversed ranges and escaped prefixes.

## Full cumulative gate

`/usr/bin/time -p make all` from `verification/` passed all Phase 0–18 targets.
Timing: real 1998.17 s, user 4103.02 s, sys 996.46 s. The gate ended with the
Phase 18 campaign at 20/20 killed.

## Proof scope and correspondence

The separately compiled Dafny driver is an executable specification, not
production Go. Seeded differential traces establish behavioral correspondence
with the real APIs. Gobra v26.09 does not parse the production generics: its
three routes are bounded non-generic models, with arbitrary finite recursive
structure handled by Dafny and production recursion exercised by differential
and package invariant tests. The TST lemmas prove inserted-key presence and
deleted-key absence; complete snapshot and other-key behavior is covered by the
executable specification and differential traces.

The Patricia glob model uses sufficient finite fuel for the randomized traces;
the production recursion cutoff is separately pinned by a real-Go regression.
The matcher intentionally follows the Redis C empty-key behavior: `*` does not
match an initially empty key, while trailing stars match after key bytes have
been consumed. JSON, iterators, clone/equality, nil/zero-value behavior, and
convenience methods are pinned by Go tests rather than all being modeled
formally. No runtime or allocation claim about production Go is proved. No
production defect was found.

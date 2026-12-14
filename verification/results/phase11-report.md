# Phase 11 — Guava maps and multisets

Date: 2026-12-12  
Branch: `verify/phase-11-guava-maps-and-multisets`

## Scope and gate

Phase 11 covers `bimap` (2 production Go files), `linked_hash_map` (2), and
`multiset` (8). Production Go source is unchanged. The proof gate is
`make -C verification all`: manifests and regressions, all Dafny models, Go
differential tests, all go2lean searches, all Gobra proofs, and the 24-mutant
production check. The final gate exited 0 in **20 min 30 s**.

## Package matrix

| Package | Dafny | Gobra | go2lean | Main properties |
|---|---|---|---|---|
| `bimap` | `bimap.dfy` + `phase11_driver.dfy` | Bounded one-association ownership model | 2/2 specs | Forward/inverse bijection, conflict rollback, ForcePut eviction, non-detaching inverse |
| `linked_hash_map` | `linked_hash_map.dfy` + driver | Bounded two-slot ownership model | 2/2 specs | Native/probing parity, stable update position, append/reinsert order, backward-shift delete |
| `multiset` | `multiset.dfy` + driver | Bounded single-value ownership model | 2/2 specs | Positive counts, overflow atomicity, linked order, exact tree ranges, rotation inorder preservation |

## Measured results

- Dafny 4.11.0 with Z3 4.16.0: `bimap.dfy` 10 conditions,
  `linked_hash_map.dfy` 12, `multiset.dfy` 29, and `phase11_driver.dfy` 21;
  **72 total, 0 errors**.
- Randomized Go-vs-Dafny differential suites pass: 100 bimap traces, 100 linked
  traces alternating native and probing maps, and 120 multiset traces across
  Hash, LinkedHash, and Tree, plus overflow and fixed range cases. Seeds are
  11001, 11002, and 11003.
- Gobra v26.09 with Z3 4.16.0: all three proofs report **0 errors**. Their
  production differential suites pass with seeds 11011, 11012, and 11013.
- `verification/phase11_regressions_test.go` passes and pins conflict/JSON
  rollback, inverse attachment, duplicate-key order, nil/zero behavior,
  signed-int overflow, linked reinsertion, tree ranges, and range independence.
- go2lean v0.1.3 / Lean 4.35.0: **6/6 specs hold**, 20 properties, 0
  counterexamples, 0 out-of-fuel, 0 moot/stuck, 18/20 exhausted. The wrapper
  mutation pass kills 14/17 mutants (bimap 4/4, linked map 2/2, multiset 8/11).
  The surviving wrapper mutations are reported by the bounded search and are
  not production mutants.
- `python3 verification/phase11_mutations.py`: **24/24 one-at-a-time production
  mutants killed** by production tests and/or the Phase 11 differential and
  regression suites.

## Proof scope and solver findings

The Dafny models use unbounded mathematical maps and sequences. They prove
bijection coupling, conflict failure atomicity, stable insertion order, positive
counts, checked signed-int addition, sorted range filtering, and preservation
of inorder sequence by the modeled right AVL rotation.

Gobra v26.09 does not parse production generics, so its proofs are deliberately
bounded non-generic specializations: one bimap association, two ordered-map
entries, and one distinct multiset value. Dafny supplies the unbounded abstract
models; production differential tests bind both routes to real behavior.

The full Go AVL cached-height and balance-factor invariants are not proved.
Random `hash/maphash` values and native Go map internals are not modeled.
Nil/zero-value contracts, malformed JSON, all iterator/algebra variants, and
complexity claims are outside the proof models; boundary behavior is pinned by
regressions where applicable.

The first go2lean wrappers used natural constructors and exposed unmodeled
`hash/maphash` values as counterexamples. The wrappers were corrected to use
deterministic caller-selected equality/hash functions; the final runs above
have no counterexamples. No production defect was found.

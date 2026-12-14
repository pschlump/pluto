# Phases 15–20 completion summary

Date: 2026-12-13

## Status

Phases 15–20 are complete and committed locally. The final branch is
`verify/phase-20-regex-and-automata`, based on the Phase 14 commit `ebfd748`.
No merge, tag, or push was performed, and no production Go source was changed.

| Phase | Packages | Local commit |
| --- | --- | --- |
| 15 | `avl_tree`, `tree_set` | `fdb24f8` — Verify AVL trees and ordered tree sets |
| 16 | `rb_tree`, `interval_tree` | `63af5f7` — Verify red-black and interval trees |
| 17 | `b_tree`, `skip_list` | `37a5e78` — Verify B-trees and skip lists |
| 18 | `trie`, `tst`, `patricia_trie` | `76ee597` — Verify trie, ternary trie, and Patricia structures |
| 19 | `substring`, `suffix_array` | `2e4e742` — Verify substring search and suffix arrays |
| 20 | `srcpos`, `regex_ast`, `nfa`, `dfa` | `38f1c8c` — Verify regex and finite automata |

## Verification evidence

- **Phase 15:** The AVL Dafny model verified 39 units with zero errors. Real-Go
  differential testing ran 80 seeded trials of 90 operations for each tree type,
  plus 160 set-algebra trials. The bounded Gobra model passed with zero errors,
  and the mutation campaign killed 12/12 mutants.
- **Phase 16:** Dafny verified 29 red-black units, 18 interval-tree units, and
  15 driver units. Differential testing ran 80 trials of 100 red-black operations
  and 80 trials of 90 interval operations. Both bounded Gobra models passed, and
  14/14 mutants were killed.
- **Phase 17:** Dafny verified 33 B-tree units, 33 skip-list units, and 12 driver
  units. B-tree traces covered orders 3–8 with 80 trials of 100 operations;
  skip-list traces ran 80 trials of 100 operations and checked positional and
  range behavior. Both Gobra models passed, and 16/16 mutants were killed.
- **Phase 18:** Dafny verified 18 trie units, 7 TST units, 26 Patricia units,
  and 17 driver units. Each real implementation ran 80 trials of 80 operations
  against its executable model. All three bounded Gobra models passed, and
  20/20 mutants were killed.
- **Phase 19:** Dafny verified 23 substring units, 36 suffix-array units, and
  13 driver units. Checks included 80 trials of 100 substring operations, 400
  suffix arrays with complete order/LCP/rank/repeated-substring traces, and 1,600
  LCS pairs. Both bounded Gobra models passed, and 19/19 mutants were killed.
- **Phase 20:** Dafny verified 70 units across source positions, regex derivatives,
  parsing, automata refinement, and the executable driver. Differential checks
  covered 8,000 parser cases, 3,200 NFA/DFA/minimized-DFA matches, and 4,000
  source-position cases. All four bounded Gobra models passed, and 20/20 mutants
  were killed.

Across the six phases, **101/101 independent production-source mutants were
killed**. Each phase also added deterministic real-Go regression tests,
SHA-256 source manifests, package documentation, a roadmap update, and a detailed
report under `verification/results/`.

## Final checks

The complete cumulative gate passed:

```sh
make -C verification all
```

This covered Phases 0–20, including manifests, regressions, Dafny proofs,
differential tests, go2lean/Lean checks, Gobra proofs, and every mutation
campaign. Final timing was 2212.67 seconds real, 4244.66 seconds user, and
1017.96 seconds system time.

The repository-wide checks also passed:

```sh
make build
make vet
make test
```

The pinned verification toolchain includes Go 1.27.4, Dafny 4.11.0 with Z3
4.16.0, Gobra v26.09 with Z3 4.16.0, and go2lean v0.1.3 with Lean 4.35.0.

## Proof scope

The Dafny developments prove properties of arbitrary finite functional models;
the compiled Dafny drivers act as executable specifications for differential
comparison with the real Go APIs. They are not translation validation of every
production pointer-based branch. Production rebalancing, construction, and
splicing paths are additionally exercised by package invariant tests, seeded
traces, deterministic regressions, and mutation testing.

Gobra v26.09 does not parse the production generic implementations. Its proofs
therefore use bounded, non-generic ownership and arithmetic models, with the
exact bounds and assumptions recorded in each manifest. In particular, the DFA
Gobra proof covers a two-state/two-symbol single step; arbitrary finite DFA runs
and quotient-compatible refinement are proved in Dafny.

The work does not claim production runtime or allocation complexity proofs or a
proof of the skip-list random level distribution. JSON, clone/equality,
nil/zero-value behavior, and convenience APIs are covered by Go tests where they
are not modeled formally.

No production defect was found. Differential testing exposed and corrected model
issues involving substring tie selection and EOF acceptance at candidate prefixes;
production behavior remained unchanged.

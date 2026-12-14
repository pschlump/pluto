# Phase 20 verification report

Date: 2026-12-13
Branch: `verify/phase-20-regex-and-automata`
Packages: `srcpos`, `regex_ast`, `nfa`, `dfa`

## Toolchain

- Go 1.27.4
- Dafny 4.11.0 with Z3 4.16.0
- Gobra v26.09 (`d2c5af5450540c502855e53f4a5af1ba7630c41f`) with Z3 4.16.0

No production Go source was changed.

## Dafny models

- `verification/dafny/srcpos.dfy`: 10 verification units. Exact byte offsets,
  concatenation, newline/column updates and clamped prefix positions over
  arbitrary finite byte sequences.
- `verification/dafny/regex_ast.dfy`: 19 units. Byte derivatives, nullability,
  actual-end EOF acceptance, longest-prefix acceptance/maximality and class,
  append, plus and optional semantics.
- `verification/dafny/regex_parser.dfy`: 12 units. A total functional parser
  with exact ASTs or error offsets, well-formed ranges and bounded positions.
- `verification/dafny/automata.dfy`: 16 units. Equivalent-symbol moves, unique
  lowest-rule acceptance, bounded DFA runs and induction for quotient-compatible
  refinement preserving acceptance.
- `verification/dafny/phase20_driver.dfy`: 13 units. Executable parser,
  derivative and source-position traces.

These total 70 verification units. All pass Dafny 4.11.0/Z3 4.16.0. The models
contain no assumptions, axioms, `{:verify false}`, `assume`, `extern`, or
skipped verification.

## Differential and deterministic checks

`go -C verification/dafny test -run Phase20 -count=1 -v` passed in 8.563 s:

- 80 trials x 100 randomized parser patterns: exact canonical AST or error offset.
- 40 trials x 16 AST shapes x 5 inputs: 3,200 longest-match comparisons across
  real NFA, DFA and minimized DFA against the derivative model.
- 80 trials x 50 random texts/offsets: 4,000 `Advance`/`Within` comparisons.

An initial model error treated EOF as available at every candidate prefix. The
model was corrected to allow EOF only when the candidate ends at the complete
input; no production defect was found.

`go -C verification test -run Phase20 -count=1 .` passes. Regressions cover
position/error relocation, valid and invalid parser forms, `Clone`, `Repeat`,
BOL/EOF and longest-match behavior, multiple rules, full byte symbol sets,
minimization and `MaxStates`. Production package tests also pass.

## Gobra bounded models

- `gobra/srcpos/srcpos.gobra`: exact offsets, monotone lines, memory safety and
  termination for bounded byte slices.
- `gobra/regex_ast/regex_ast.gobra`: exact inclusive classes, negation and escape
  mappings with slice memory safety.
- `gobra/nfa/nfa.gobra`: bounded dense/sparse membership and addition.
- `gobra/dfa/dfa.gobra`: 0 errors for a two-state/two-symbol table with four
  transitions, two accepts and one input. Proves slice ownership for one step,
  state/dead-state bounds and current accept-table correspondence. Arbitrary
  finite tables and bounded runs remain in the Dafny model; the general Gobra
  loop exceeded a five-minute check and is not claimed as proved.

The Gobra models do not claim arbitrary pointer-graph ownership, parser-loop
translation validation, subset construction, or production partition-refinement
equivalence. Those scopes are specified in the SHA-256 manifests.

## Mutation campaign

`python3 verification/phase20_mutations.py` applies 20 independent exact-source
mutations. Coverage includes source offsets/newlines/clamping, parser postfix,
escapes, ranges, class negation and repetition, NFA dot/BOL/EOF/rule/match
selection, and DFA BOL/EOF/rule/minimization/match selection. The campaign uses
production tests, Phase 20 regressions, then differential tests as needed.

Final result: 20/20 killed.

## Full gate

`make -C verification all` passed across Phases 0–20, including manifests,
regressions, Dafny, differential tests, go2lean, Gobra and all mutation campaigns.
Phase 20 completed at 20/20 mutants killed.

Timing: real 2212.67 s, user 4244.66 s, sys 1017.96 s.

The repository's `make build`, `make vet`, and `make test` also passed.

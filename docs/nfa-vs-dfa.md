# NFA or DFA? When to run each

Both automata come from the same `regex_ast` tree and the same
`nfa.Build`. The choice is about *when you pay*.

|                       | run the NFA (`nfa.Sim`)            | convert to DFA (`dfa.Build`)          |
|-----------------------|------------------------------------|---------------------------------------|
| set-up cost           | O(pattern)                         | O(DFA states x classes), can be exponential |
| memory                | O(NFA states)                      | O(DFA states x classes)               |
| per input byte        | O(live NFA states)                 | O(1): one table lookup                |
| worst case            | O(n x m)                           | O(n), but build may explode (2^m)     |
| good for              | one-off searches, huge/pathological patterns, tiny inputs | long inputs, many lines, a pattern used repeatedly, **compilers** |

## Measured (examples/grep/greplib, Apple M-series, `go test -bench`)

Steady-state scan of a 2200-byte line that does not match:

| pattern                                  | NFA          | DFA           |
|------------------------------------------|--------------|---------------|
| `lazy cat`                               | 41 us (54 MB/s) | 5.2 us (422 MB/s) |
| `(quick\|slow) (brown\|red) (fox\|wolf)s? +jumped` | 71 us (31 MB/s) | 5.4 us (411 MB/s) |
| `[a-z]+ing [a-z]+ed`                     | 62 us (35 MB/s) | 5.2 us (425 MB/s) |

Compile + search a single 22-byte line: NFA 12.6 us, DFA 482 us. The DFA
loses by ~38x because construction + minimization is never repaid.

Pathological `(a|b)*a(a|b){n}c` on a 1000-byte line (build + run):

| n  | NFA     | DFA                                   |
|----|---------|---------------------------------------|
| 4  | 91 us   | 406 us                                |
| 8  | 128 us  | 8.6 ms                                |
| 12 | 170 us  | cannot be built (> 4000 states)       |

The NFA grows linearly with n; the minimal DFA is 2^(n+1) states.

## Rules of thumb

* Searching a lot of text (grep over files, a lexer over a source file):
  DFA. The build cost is amortized over millions of byte steps.
* Searching one short string, or a pattern you will use once: NFA.
* Patterns with large counted repetition / nested alternation, or
  untrusted patterns: NFA, or DFA with `MaxStates` and a fallback —
  exactly what `grep --engine=auto` does.
* **A compiler/lexer generator** (Lexie) always wants NFA -> DFA ->
  minimize -> code generation: the automaton is built once, offline,
  its cost is irrelevant, and the generated scanner does one table
  lookup per byte with no per-byte allocation. Anything the NFA can do
  at run time (priority between rules, longest match, error annotations)
  is baked into DFA states at build time — see dfa.State.Accept/Errors.
* Features a finite automaton cannot express (back-references) are
  rejected by the grep demo with an explanatory error; real grep uses a
  backtracking matcher for them.

Reproduce: `go test ./examples/grep/greplib -run xxx -bench . -benchtime=200ms`.

# srcpos, regex_ast, nfa, dfa

Four packages that form one pipeline; they were extracted from the
Lexie lexer generator (github.com/pschlump/lexie) and Lexie imports them.

```
pattern text -> regex_ast.Parse -> *Node -> nfa.Build -> *NFA -> dfa.Build -> *DFA
                  (srcpos.Pos on every node/state/error)          \-> nfa.Sim (direct run)
```

## Source-position tracking (the reason these are not stock packages)

* `srcpos.Pos{File,Line,Col,Offset}` is a comparable value stored on
  every `regex_ast.Node` and every `nfa.State`. `Parse(pattern, origin)`
  takes the position of the pattern's first byte; `origin.Within(text,
  off)` maps a pattern offset to file:line:col (newline-aware).
* Parse errors are `*srcpos.Error` already located in the *file*, not at
  a pattern offset. Callers must not re-wrap them with another position
  (Lexie's pipeline used to prepend rule line:col; it no longer does).
* `nfa.Rule.Pos` records where each rule is defined; `NFA.RuleOf[state]`
  gives the owning rule, `NFA.StatePos(id)` the pattern text position.
* `dfa.State.LiveRules/LivePos` record, per DFA state, which rules still
  have a partial match and how far into each pattern (file:line:col) it
  got. They are informational and **not** part of the minimization
  equivalence (only Accept and Errors are).
* `srcpos.ErrorList` collects many located errors (grep prints all bad
  patterns of a `-f` file at once).

## Invariants and traps

* Alphabet = bytes 0-255 + `nfa.EOF` (256). `nfa.NSyms` = 257. `$` is a
  transition on EOF; `^` is a `State.BolEps` edge, followed only when
  the start closure is computed at beginning of input. Anything else
  that adds zero-width assertions needs a similar trick, or new symbols.
* DFA has two starts: `StartBOL` (BOL edges followed) and `Start`. They
  are the same state when the NFA has no `^`. `Minimize` keeps `Start`
  at 0 and `StartBOL` at 0 or 1 — Lexie's tables rely on Start == 0.
* Accept ties break to the lowest rule index. Longest match is inherent.
* `dfa.Options.MaxStates` guards the exponential blow-up (`(a|b)*a(a|b){n}`
  needs 2^(n+1) states); `Build` returns `ErrTooManyStates`.
* `nfa.Sim` is zero-allocation after `NewSim` (test `TestSimNoAllocs`)
  and not goroutine-safe; NFA/DFA values are immutable and shareable.
* `Sim.Find`/`DFA.Find` are O(n^2) worst case (restart at each start).
* Negated classes never match EOF. `.` excludes `\n`.
* `regex_ast.Repeat` expands `{m,n}` by cloning; large counts grow the NFA.

## Tests / examples

`go test ./srcpos ./regex_ast ./nfa ./dfa`. The demos in
`examples/grep` are a differential test of NFA-vs-DFA
(`TestEnginesAgree`) and the benchmark home (see docs/nfa-vs-dfa.md).

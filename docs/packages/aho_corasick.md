# aho_corasick notes

`aho_corasick` compiles literal string patterns into a sparse trie with failure
and terminal-output links. All-match lazy iterators use half-open byte offsets
and include overlaps, nesting, and duplicates. Result order is increasing end,
then longer pattern, then pattern index. Empty patterns are compile errors;
empty pattern sets are valid. `Stream.Write` retains state across chunks and
uses absolute offsets; `Reset` restarts both state and offsets. Construction is
expected O(total pattern bytes), scanning O(text+matches). Matchers are
immutable/concurrent-read safe; streams are deliberately stateful and local.
`thorough_test.go` compares fixed-seed binary and ASCII cases to a naive oracle.

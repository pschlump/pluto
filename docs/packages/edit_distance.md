# edit_distance notes

Two-row Levenshtein distance with explicit `Runes`, `Bytes`, and `ByteStrings`
entry points. O(mn) time and O(min(m,n)) memory. Random Unicode is checked
against a full-matrix oracle. Stateless; no twin. Used as the default metric in
BK-tree examples.

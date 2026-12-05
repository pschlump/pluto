# analysis notes

`analysis` is the M1 token-pipeline package used by `search`. `Token` carries a
string term, UTF-8 byte offsets, position increment, position length, and type.
Offsets are after character filters, not original-input-corrected. Built-in
pipelines are immutable after construction and safe for concurrent use. Custom
functions must provide their own concurrency guarantees.

`Pipeline.AnalyzeInto` reuses token-struct capacity where possible. Lowercase,
stemming, folding, and stop filters work in place. Expanding shingle, n-gram, and
synonym filters allocate separate output slices so they cannot overwrite unread
input tokens. Stop/trim/length removal accumulates position increments into the
next retained token.

UnicodeWords preserves case; Standard adds lowercase. Whitespace and Keyword are
available for other token contracts. ASCIIFold uses explicit common Latin mappings
plus combining-mark removal; it is not full normalization. PorterStem implements
the original Porter algorithm with known stemming vectors.

Synonym rules reject unequal input/output token counts. Multi-token alternatives
are emitted position-major (for example `new, big, york, apple`) so alternative
terms share positions without negative increments. Rule alternatives are sorted
and longest matching input phrases win. Arbitrary token graphs remain deferred.

Shingles do not cross position gaps or zero-increment alternatives. N-grams use
runes and calculate exact UTF-8 byte offsets. Invalid structured-filter settings
return errors. Tests cover offsets, gaps, deterministic synonyms, expansion without
input overwrite, stemming vectors, validation, and token-buffer reuse.

# search notes

`search` is the M0 plus M1-core immutable, in-memory facade for multi-field
lexical, structured, vector, and hybrid retrieval. It complements rather than replaces the
small single-field `bm25` package. `Index[ID]` maps generic comparable IDs to
stable internal integer document numbers. All query ties use indexing order.

Text and keyword postings contain document number, frequency, and sorted
positions. Repeated text values have a one-position gap; lengths and collection
averages count real tokens, not gaps. Keyword values, including empty strings,
have one position. BM25 statistics are per field: `docCount` counts documents
with a field occurrence and average length includes empty field values. A field
boost multiplies independent field BM25 scores; this is not BM25F. Phrase scores
sum participating term contributions and do not claim Lucene score equality.

`Query` is a closed value union rather than an interface, keeping application
values and query evaluation free of interface boxing. Boolean constructors clone
clause slices. Compilation produces per-search mutable iterators over immutable
postings. Iterators emit strictly increasing document IDs; sequential advance is
constant-time and skips use galloping plus binary search. Match merges term
cursors in one scoring pass. Boolean required clauses advance each other to the
next candidate. Primitive term filters/exclusions compile to `[]uint64` bitsets;
the common one-scoring-term plus bitset-filter/exclusion shape has a direct lead-
posting path. Top-level term and match queries use tight collectors. `Search`
uses a typed bounded binary heap, not `container/heap`, with stable final ordering.
Score-needed mode propagates through filters, exclusions, and Count so unused
BM25 calculations are skipped.

Term is raw; Match and Phrase analyze. Match removes duplicate terms; Phrase
retains repeats. Unknown lexical fields are empty, while known wrong-kind fields
return errors. VectorSearch treats unknown fields as errors. Pure-negative
Boolean queries match nothing. Filters require a match without contributing a
score. The default minimum-should rule is one only when no must/filter clause is
present. Numeric positive matches score 1 and match-all scores 1.

Phrase compilation chooses the rarest term as its lead and aligns all other
posting cursors by document. Position offsets for each candidate are monotonic,
so exact-phrase verification is a coordinated linear scan even with repeated
terms and repeated field values. Numeric entries are sorted by value then document
number. A range gathers, sorts, and compacts document IDs, so repeated numeric
values produce one match. Vector fields use `hnsw.Index[int]`; the internal IDs are
document positions. Vector input and stored-vector results are defensively copied.
Hybrid uses weighted RRF through `rank_fusion`, with independent candidate lists;
RRF ties prefer lexical first appearance, then vector first appearance.

M1 adds `analysis.Token` pipelines through `FieldConfig.AnalyzeTokens`; the old
string Analyzer remains consecutive-position and backward compatible. Indexed
positions honor increments, including stop gaps and same-position synonyms.
Phrase analysis becomes bounded multi-phrase combinations when alternatives exist.
Sorted field dictionaries support prefix, wildcard, regexp, fuzzy, and term-range
queries with `MaxExpansions`. Regexp is Go RE2 and fuzzy is rune Levenshtein, not
Lucene automaton/Damerau compatibility. DisMax, ConstantScore, and Boost compile
into the same iterator tree. ParseQuery has bounded depth/clauses and supports
fielded text/keywords, phrases, Booleans, wildcards, fuzzy suffixes, boosts, and
signed numeric or lexical ranges.

A nil index reads as empty. New rejects duplicate IDs, mixed field kinds, empty
names, repeated per-document vectors, non-finite numbers/vectors, and invalid
configuration. Config field maps are copied. Analyzers and distance functions are
retained functions and must be safe for the caller's concurrency.

Tests include checked examples, BM25 differential scores, phrase gaps and repeated
terms, Boolean roles and minimum-should behavior, range boundaries, vector/hybrid
behavior, defensive copies, deterministic model matching over 120 documents,
stable top-k, targeted Explain-versus-iteration checks for every model document,
expanded-query match sets, multi-token synonym phrases, parser success/error cases,
concurrent queries, and a 10,000-document benchmark corpus contract.
The package is immutable and needs no `_ts` twin.

`benchmarks/lucene/` pins Lucene 10.5.1 and JMH 1.37. The generated Go and Java
corpora must change together. At 10,000 documents, term `search` has 5,001 matches,
term `9999` has one match, and phrase `embedded search` has 3,334; both verify
vector document 17 with a wide candidate check. Timed vector search uses k=10 and ef=10. JDK 27 emits a
Lucene vectorization support warning, so smoke results are not release claims.
`benchmarks/lucene/README.md` records the original and optimized numbers. After
optimization, Go led two-term and rare-term queries, roughly tied Boolean/filter,
and trailed common-term, phrase, and vector queries. Lexical allocations dropped
from about 92 KiB to under 1 KiB and Boolean allocations from 277 KiB to 2.7 KiB.

Remaining M1 advanced scoring/span/interval work, M2 live/durable indexing, M3
application retrieval, M4 advanced vector/spatial support, M5 hardening, and M6
performance are detailed in `docs/lucene-replacement-plan.md`. Do not describe the
current M0 + M1 core as a complete Lucene replacement.

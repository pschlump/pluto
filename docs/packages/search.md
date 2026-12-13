# search notes

`search` provides M0/M1 immutable multi-field retrieval plus the M2 live/durable
indexing. It complements rather than replaces the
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

M2 Writer serializes add/update/delete-by-ID and commit under a mutex. Searcher
Refresh builds an immutable index in indexing order and atomically publishes it;
captured snapshots never change. Append-only refreshes reuse unchanged postings and
vector mappings, extend sorted dictionaries incrementally, and lazily rescore queried
terms under new collection statistics. Updates/deletes use the general merge. Inputs are defensively
copied. Durable IDs use caller codecs. WAL commit records include a session base so
abandoned operations from earlier sessions cannot be recovered by a later commit.
Commit fsyncs the WAL and directory before an atomic full-snapshot rename, followed
by another directory fsync. Only committed operations beyond the snapshot/session
base replay. Truncated trailing WAL records are uncommitted; complete checksum or
format errors are fatal. WAL write failures poison the writer until reopen. Snapshot
failures leave the committed WAL replayable. Unix uses flock; non-Unix uses an
exclusive lock file. Close never commits, and existing snapshots remain readable.

Refresh analyzes pending documents only, then `mergeIndexes` reuses lexical
postings, stored fields, and numeric values. Deleted documents are filtered through
per-segment document maps. Vector search retains per-segment HNSW graphs and composes
maps across repeated merges, filtering deleted entries before global top-k. Writer
supports synchronous and interval compaction, atomic batches with in-memory rollback,
delete-by-query, sync policies, safe WAL rotation or optional retention, pending/WAL
limits, and resource statistics. Commit deliberately writes a full snapshot. Format
version 2 persists lexical/numeric data and HNSW graph topology for direct indexed
reopen; spatial fields use version 1 and rebuild. Unchanged graph segments reuse
encoded bytes across commits. Analyzer/scoring configuration is supplied on every open, not serialized.

M3 SearchWith collects with periodic context checks and a match limit, optionally
calls a generic Collector, sorts deterministically, reranks a bounded candidate
prefix, and pages with generation-bound cursors. Original matches are cloned before
reranking so totals/facets survive elimination. Projection copies only selected
stored fields. Sorting uses first stored values and keeps missing values last in
both directions. Facets count distinct documents for text, keyword, and float64
values. Highlighting uses analyzed offsets, merges overlapping spans, and renders
bounded UTF-8-safe fragments. Custom legacy analyzers must migrate to AnalyzeTokens
for offsets. Searcher.SearchWith uses the current immutable snapshot.

M3 completion includes term vectors with best-effort offsets, TF-IDF More-Like-This,
actual-distance spelling suggestions, prefix completion, stored-value top groups,
two-way stored-key joins with source-set exclusion, and atomic document blocks.
KeyCursor stores unique ID, index generation, and a sort fingerprint. QueryCache is
a typed intrusive doubly linked LRU (no `container/list` boxing), generation-scoped
and defensive-copying, with explicit invalidation and eviction.

M4 adds FilteredVectorSearch with exact search for filters no larger than k and
exact fallback when approximate candidates underfill k. VectorRecall compares HNSW
with exact retrieval. MultiVector fields retain repeated copied vectors and use
exact Chamfer scoring. GeoPoint/GeoBox/GeoPolygon values share compatible spatial
fields; R-tree candidates are checked by exact point/box/polygon predicates. Spatial
and vector segment maps compose across writer merges. Antimeridian boxes split into
two rectangles. Convex spherical polygons use great-circle point containment;
Cartesian fields share exact planar predicates. HNSW compact storage, memory limits,
and deletion repair are available. Approximate late interaction generates candidates
then scores exactly. Spherical polygon/box overlap remains unsupported.

M5 adds InspectIndex/RepairIndex, with writer locking and refusal of complete
checksum failures. Repair recommits valid state, rotates WAL, and removes temporary
files. Writer OnEvent callbacks run after locks and may call Stats. Fuzz targets cover
ParseQuery, Standard analysis, wildcard compilation, and snapshot document decoding;
short real fuzz runs passed. Search/HNSW/vector_search cross-compile for linux/386
and linux/s390x; these builds are not runtime claims. `docs/lucene-parity-matrix.md`
records semantic differences. `docs/search-hardening-evidence.md` lists the remaining
M5 evidence, including the completed resumable battery-aware soak campaign and
optional QEMU runs.

M6's first measured pass precomputes immutable posting scores, compiles wildcard
patterns with literal-prefix dictionary restriction, uses bounded zero/one/two-edit
fuzzy matchers with independent differential tests, evaluates Float64 vector distances
without copies, selects exact results with a bounded typed heap, and traverses HNSW
through rejected vertices while retaining accepted results. HNSW candidate heaps are
typed rather than container/heap interfaces. Wildcard and fuzzy fuzzers compare against
regexp and edit_distance oracles. The second pass adds direct term-filter collection,
exact HNSW scans with one outer query validation, precomputed dictionary rune/ASCII
metadata, a specialized two-term phrase scan, and fast sum-of-squares vector norms with
scaled overflow/underflow fallback. The benchmark harness reports approximate recall
curves and exact recall-1.0 comparisons, using fresh Go processes and independent JMH
forks with median/min/max summaries. `benchmarks/lucene/README.md` records measurements
and remaining losses.

The third pass limits HNSW sorting to k results, uses generic candidate sorting and
pooled generation-stamped visited arrays, and generates deduplicated sorted one-edit
ASCII neighborhoods when cheaper than a dictionary scan. The fuzzy fuzzer checks that
generator against edit_distance. Broad filtered vector requests can choose exact scans
when ef reaches at least 100 and roughly one fifth of the filtered document count;
small filters and underfilled approximate pages still use exact fallback.

The fourth pass stores the ten best posting indexes per dictionary term for direct
single-term/expansion results at k<=10; larger pages use the original heap collector.
It also specializes top-level two-term phrase collection, dispatching on compiled kind
so synonym alternatives remain Boolean iterators. Default HNSW Euclidean distance uses
an unrolled finite-input path with the same accumulation order and numerical fallback
as vector_search. Custom distances are unchanged.

A nil index reads as empty. New rejects duplicate IDs, mixed field kinds, empty
names, repeated per-document vectors, non-finite numbers/vectors, and invalid
configuration. Config field maps are copied. Analyzers and distance functions are
retained functions and must be safe for the caller's concurrency.

Tests include checked examples, BM25 differential scores, phrase gaps and repeated
terms, Boolean roles and minimum-should behavior, range boundaries, vector/hybrid
behavior, defensive copies, deterministic model matching over 120 documents,
stable top-k, targeted Explain-versus-iteration checks for every model document,
expanded-query match sets, multi-token synonym phrases, parser success/error cases,
concurrent queries, and a 10,000-document benchmark corpus contract. M2 tests cover
snapshot isolation, update/delete order, durable reopen, abandoned sessions, WAL-only
recovery, snapshot failure, poisoned writers, locking, partial/corrupt persistence,
and concurrent mutation/search/refresh. Additional tests count analyzer calls to
prove incremental refresh, exercise repeated vector deletion/update merges, batch
rollback, delete-by-query, resource limits, sync modes, WAL rotation, and background
compaction. M3 tests cover paging, snapshot cursor mismatch, missing-last sorting,
projection, facets, highlighting, cancellation, limits, collectors, and reranker
elimination. Further tests cover term-vector offsets, MLT, suggestions, groups, joins,
document blocks, search-after validation, cache eviction/invalidation/copies, and
concurrent cache use. M4 tests cover filtered exact fallback, recall bounds, dot
products, multi-vector persistence/ranking, polygon containment/intersection,
antimeridian validation, and spatial deletion through merges.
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

Remaining M1 advanced scoring/span/interval work, spherical polygon/box overlap,
M5 hardening, and M6 performance are detailed in `docs/lucene-replacement-plan.md`. Optional mmap and future format migrations do not
affect the current version-2 durability contract with version-1 fallback. Do not describe the library as a
complete Lucene replacement.

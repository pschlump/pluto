# Pluto Search / Apache Lucene parity matrix

Reference: Apache Lucene 10.5.1 API and the source checkout at `../lucene`.
Status values are **implemented**, **partial**, or **absent**. Implemented means the
Pluto API has checked examples/tests; it does not imply identical Java signatures,
file formats, scoring, or performance.

## Core document and query model

| Capability | Status | Pluto contract / difference |
|---|---|---|
| Generic document IDs | Implemented | Comparable Go generic IDs; typed codecs for durable storage |
| Multi-field documents | Implemented | Typed constructors; repeated text/keyword/numeric values |
| Stored fields | Implemented | Defensive copies and field projection |
| Text analysis | Implemented | Character filters, tokenizers, positioned token filters |
| Default Unicode analysis | Partial | Letter/number boundaries and lowercase, not UAX #29 |
| Stop, trim, length, fold, stem | Implemented | Porter stemmer; explicit common-Latin ASCII folding |
| Synonyms | Partial | Same token-count alternatives; unequal graphs rejected |
| Shingles and n-grams | Implemented | Position/offset-aware filters |
| Term, match, Boolean, match-all | Implemented | Deterministic indexing-order score ties |
| Exact phrase | Implemented | Analyzed positions, stop gaps, synonyms; no slop |
| Multi-phrase | Implemented | Bounded Cartesian combinations |
| Prefix, wildcard, regexp | Implemented | Go RE2 regexp, not Lucene automaton syntax |
| Fuzzy | Partial | Zero-to-two rune Levenshtein edits, not Lucene Damerau defaults |
| Numeric and term ranges | Implemented | Independent inclusive/exclusive bounds |
| DisMax, constant score, boost | Implemented | Iterator-composable scoring |
| Minimum should-match | Implemented | Required-clause-aware default |
| Score explanation | Implemented | BM25 terms and child matches; not Lucene phrase-score equality |
| BM25F | Absent | Fields score independently with boosts |
| Alternate similarities | Absent | BM25 remains the built-in lexical model |
| Span/interval families | Absent | Planned advanced query work |
| Query-string parser | Partial | Bounded Lucene-inspired grammar, not complete QueryParser grammar |

## Live and durable indexing

| Capability | Status | Pluto contract / difference |
|---|---|---|
| Add, update, delete-by-ID | Implemented | Concurrent writer, sequence numbers, defensive copies |
| Atomic batches and document blocks | Implemented | All-or-rollback in memory; committed together |
| Delete-by-query | Implemented | Query and deletion hold one writer lock |
| Near-real-time snapshots | Implemented | Explicit atomic Searcher.Refresh |
| Incremental refresh | Implemented | Analyze pending documents only; reuse existing postings |
| Segment merging | Implemented | Synchronous and interval compaction |
| Vector/spatial merge deletion | Implemented | Composed document maps and live filtering |
| WAL with commit records | Implemented | CRC checks, sequence/session bases, committed-only replay |
| Snapshot commits | Implemented | Versioned checksum, temporary file, fsync, atomic rename |
| Sync policy | Implemented | SyncCommit, SyncWrites, SyncNone |
| WAL compaction/retention | Implemented | Safe rotation by default; RetainWAL option |
| Resource accounting | Implemented | Pending/WAL limits and WriterStats |
| Observability | Implemented | Post-lock commit/refresh/compact events |
| Inspection and repair | Implemented | Validation, fresh snapshot, safe WAL rotation, temp cleanup |
| Lucene file-format compatibility | Absent | Pluto has its own version-1 format |
| mmap directory | Absent | Current durable storage uses normal file I/O |

## Application retrieval

| Capability | Status | Pluto contract / difference |
|---|---|---|
| Stored-field projection | Implemented | Nil selects all; non-nil empty selects none |
| Field sorting | Implemented | First stored value; missing last; deterministic ties |
| Offset cursor pagination | Implemented | Snapshot generation bound |
| Search-after | Implemented | Unique ID plus snapshot and sort fingerprints |
| Total hits and collectors | Implemented | Original query match set |
| Cancellation and limits | Implemented | Context checks and MaxMatches |
| Facets | Implemented | Text terms, keywords, float64 values; distinct documents |
| Highlighting | Implemented | Analyzed offsets, UTF-8-safe bounded fragments |
| Reranking | Implemented | Bounded candidate prefix with elimination |
| Term vectors | Implemented | Frequency/positions; best-effort offsets |
| More-Like-This | Implemented | Ten strongest source TF-IDF terms |
| Spell correction and completion | Implemented | Fuzzy-distance and prefix dictionary suggestions |
| Grouping/top groups | Implemented | Stored values, group totals, bounded documents |
| Parent-child joins | Implemented | Stored keys in both directions; source set excluded |
| Query cache | Implemented | Typed concurrent LRU, generation scope, explicit invalidation |

## Vector and spatial retrieval

| Capability | Status | Pluto contract / difference |
|---|---|---|
| Float64 HNSW | Implemented | Approximate nearest neighbors with configurable breadth |
| Filtered k-NN | Implemented | Exact small-filter search and underfill fallback |
| Recall measurement | Implemented | Mean recall@k against exact search |
| Euclidean, cosine, dot product | Implemented | Checked monotone dot-product distance mapping |
| Float32/int8/uint8 storage | Implemented | Compact HNSW encoding; reconstruct for distance |
| Product quantization | Implemented | Deterministic trained codebooks and one-byte subvector codes |
| Memory limits | Implemented | Pre-mutation graph/vector estimate |
| HNSW deletion repair | Implemented | Link removal, reconnect/prune, tombstones |
| Multi-vector late interaction | Implemented | Exact Chamfer scoring |
| ANN late interaction | Implemented | HNSW candidate generation, exact candidate scoring |
| Geographic point/box/polygon | Implemented | R-tree pruning and exact planar predicates |
| Antimeridian boxes | Implemented | Split at longitude +/-180 |
| Spherical polygons | Partial | Convex great-circle point containment only |
| Cartesian shapes | Implemented | XY point/box/polygon with exact planar predicates |
| Spherical polygon/box overlap | Absent | GeoWithin does not evaluate this relation |

## Performance evidence

`benchmarks/lucene/README.md` contains reproducible Go/JMH commands, environment,
correctness contracts, and recorded smoke results. These are workload-specific
baselines. No blanket claim of superiority is made. M6's second pass includes five
fresh Go processes, three JMH forks on supported JDK 21, approximate recall curves,
and exact recall-1.0 comparisons. The third-pass table records seven Go workload wins,
including fuzzy and broad unfiltered vectors. The fourth pass adds exact vector wins,
bounded impact ordering for common single-term queries, and near-parity phrase latency.
Broad filtered exact recall beats Lucene exact but remains slower than its lower-recall
approximate mode. Interleaved trials, latency tails, indexing/refresh/commit, RSS,
durable/concurrent workloads, and regression budgets remain open.

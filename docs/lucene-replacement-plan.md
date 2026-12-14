# Pluto Search: a Go replacement for embedded Apache Lucene

Date: 2026-12-05

Status: M0 was committed as `c967359`, M1 core as `880ebd7`, M2 as `ff583db`,
M3 as `127d201`, and M4 as `912d495`. M5 hardening core was committed as `e3b95b7`.
M6's first optimization pass is on `feature/lucene-m6`; statistical and matched-recall
release gates remain open. This is a multi-release search-engine project, not a claim
that Lucene has already been replaced. The capability matrix below must be updated
with every release.

## 1. Goal and scope

Build a high-performance, embeddable Go library for lexical, structured, vector,
and hybrid retrieval. Applications should be able to create an index, add and
update documents, open stable search snapshots, execute rich queries, retrieve
stored fields, explain and highlight matches, and persist and recover the index
without running a server.

The target is functional coverage of the embedded use cases served by Apache
Lucene, expressed as idiomatic, generic Go APIs. It is not a class-for-class Java
port and does not require Lucene's on-disk format. A separate compatibility tool
may later read Lucene indexes if a demonstrated migration need justifies it.

Non-goals are a built-in HTTP server, distributed clustering, machine-learning
model hosting, document-format parsers such as PDF readers, and source or binary
compatibility with Java. Those belong in applications or separate packages.

## 2. Reference and evidence

The Apache source checkout is at `../lucene`, pinned for this analysis to commit
`141dd7d501be51ad3d25f7d614d91c0e7744b531` (2026-12-03). The public behavioral
reference is Lucene 10.5.1, especially:

- [Documents and fields](https://lucene.apache.org/core/10_5_1/core/org/apache/lucene/document/package-summary.html)
- [Queries, scoring, collectors, and reranking](https://lucene.apache.org/core/10_5_1/core/org/apache/lucene/search/package-summary.html)
- [IndexWriter update and snapshot semantics](https://lucene.apache.org/core/10_5_1/core/org/apache/lucene/index/IndexWriter.html)
- [BM25Similarity](https://lucene.apache.org/core/10_5_1/core/org/apache/lucene/search/similarities/BM25Similarity.html)
- [Filtered float-vector k-NN](https://lucene.apache.org/core/10_5_1/core/org/apache/lucene/search/KnnFloatVectorQuery.html)

Lucene's modules define the breadth target: core, analysis-common and language
analyzers, queries, queryparser, facet, highlighter, suggest, grouping, join,
spatial-extras, spatial3d, sandbox, codecs, and backward-codecs. Feature claims
will name the exact Lucene version and test vectors used.

## 3. Design principles

1. **Correct retrieval before optimization.** Differential tests compare matches
   with simple models and, where semantics are intended to align, with Lucene.
2. **Idiomatic Go, not translated Java.** Use typed structs, functions,
   `iter.Seq`/`Seq2`, explicit errors, and generic comparable document IDs.
3. **No application-data boxing.** Documents, postings, numeric values, vectors,
   and collectors use typed storage. `container/heap` must not become an
   accidental per-hit `any` allocation path in new engine code.
4. **Stable snapshots.** Searchers see one immutable generation. Writers publish
   atomically; refreshes never mutate a searcher's view under it.
5. **Durability is explicit.** In-memory and durable indexes are separate modes.
   Commit, crash recovery, checksums, and resource ownership are documented.
6. **Composable retrieval.** Lexical and vector indexes can be used separately,
   combined with filters, fused by rank, and reranked in bounded stages.
7. **Zero Go dependencies.** The root module remains standard-library-only.
   Java, JMH, and Lucene jars are benchmark-only tools, never runtime dependencies.
8. **Honest parity.** A feature is marked complete only with documentation,
   examples, boundary tests, randomized/model tests, and relevant benchmarks.

## 4. Public architecture

The initial facade is package `search`:

- `Document[ID]`, typed `Field` constructors, and configurable per-field analysis.
- Immutable `Index[ID]` snapshots with generic IDs and copied stored fields.
- Composable term, match, phrase, Boolean, match-all, and numeric-range queries.
- BM25 lexical scoring with per-field boosts and exact phrase positions.
- Approximate vector search backed by `hnsw`, plus exact-vector validation.
- Reciprocal-rank hybrid retrieval through `rank_fusion`.
- `Explain`, document retrieval, counts, and deterministic tie ordering.

Later milestones add a writer/reader lifecycle rather than forcing persistence
and update machinery into the batch builder. Low-level postings, automata,
codecs, and collectors remain internal until their contracts are stable.

Package `bm25` remains useful as the small single-field algorithm. Package
`search` is the integrated engine; it must not break the existing APIs.

## 5. Delivery milestones and capability matrix

Effort estimates are engineering estimates for implementation plus verification,
not elapsed-time promises. No milestone may call itself a complete replacement
until its explicitly deferred capabilities are understood by users.

### M0: executable foundation (this increment)

Deliver an immutable in-memory multi-field index; text, keyword, float64, and
float64-vector fields; stored fields; per-field analyzers and boosts; exact term
and analyzed match queries; exact phrases; Boolean must/should/filter/must-not;
match-all; inclusive/exclusive numeric ranges; top-k, count, document retrieval,
and score explanation; HNSW vector search; and weighted RRF hybrid retrieval.

Include checked examples, differential/model tests, concurrency tests, package
notes, a benchmark corpus shared with Java, and the first Lucene 10.5.1/JMH
harness. M0 deliberately has no updates, persistence, query-string parser,
facets, highlighting, or claim of Lucene-compatible scores.

Exit gate: `make build`, `make test`, `make vet`, and `make race`; examples and
benchmarks run; Go and Lucene return equivalent match sets on the benchmark
corpus; all unsupported field/query combinations fail explicitly.

### M1: analysis and core query breadth (4–8 weeks)

- Token streams with position increments, offsets, types, and reusable buffers.
- Character filters, tokenizer/token-filter pipelines, synonyms, stop words,
  ASCII folding, normalization, stemming, shingle and n-gram filters.
- Prefix, wildcard, regexp, fuzzy, term-range, multi-phrase, span, interval,
  disjunction-max, constant-score, boost, and function-score queries.
- Combined-field BM25F, additional similarities, query-time boosts, minimum
  should-match, coordinated explanations, and Lucene differential score tests.
- A safe query-string parser with explicit escaping and resource limits.

M1 core now includes token offsets/positions, reusable pipelines, character
filters, lowercase/folding/stop/length/stem/shingle/n-gram/synonym filters,
prefix/wildcard/regexp/fuzzy/term-range expansion, multi-phrase alternatives,
DisMax, constant-score, boosts, and a bounded query-string parser. The parser and
expanded queries have Lucene/JMH benchmark counterparts where semantics align.

Still open within M1: arbitrary-length synonym graphs, original-offset correction
through character filters, span and interval families, function scoring,
combined-field BM25F, alternate similarity models, and complete Lucene query-parser
grammar. Same-length synonyms are supported; unequal lengths return errors.

Exit gate: analysis token/position/offset goldens and query rewrites agree with
published behavior or documented differences; pathological automata and clauses
have hard limits.

### M2: live indexing and durable storage (8–16 weeks)

- `Writer`, atomic batches, add/update/delete-by-query, sequence numbers,
  near-real-time reader refresh, snapshot readers, and single-writer locking.
- Immutable segments, live docs, buffered postings, merge policies, field and
  collection statistics, segment merging, and concurrent search.
- Versioned segment formats with checksummed postings, terms dictionary, stored
  fields, doc values, numeric points, vectors, manifests, and atomic commits.
- Configurable fsync, crash-recovery tests, corruption detection, resource
  accounting, retention, and backward compatibility within supported versions.
- Reusable buffers and typed primitive posting blocks; mmap remains an optional
  platform-specific optimization after portable correctness is established.

M2 includes a synchronized Writer with add/update/delete-by-ID, sequence
numbers, immutable Searcher snapshots with atomic refresh, typed ID codecs,
single-writer locking, checksummed WAL operations and commit records, versioned
checksummed snapshots, atomic rename and fsync, committed-only recovery, abandoned-
session exclusion, and corruption/fault-injection tests. Close does not implicitly
commit.

M2 completion adds incremental segment merging without reanalysis, live-document
filtering and vector map composition, synchronous and interval-based compaction,
atomic batches, delete-by-query, commit/write/no-sync policies, safe WAL rotation
with optional retention, pending/WAL limits, and resource statistics. Refresh only
analyzes pending documents; append-only refresh reuses unchanged postings and graph
mappings with incremental dictionaries and lazy per-term rescoring. Snapshot format
2 persists lexical/numeric data and HNSW topology for direct indexed reopen, with
version-1 source fallback; spatial fields still rebuild. Commit still writes a full
snapshot by design; mmap remains optional.

Exit gate: crash/fault injection, interrupted commit, concurrent refresh, update/
delete, merge, reopen, and corruption suites pass; durability and visibility are
specified separately.

### M3: application-facing retrieval (6–12 weeks)

- Stored-field projections, term vectors, offsets, highlighting, fragments,
  more-like-this, spell correction, completion/suggest, and deterministic sorting.
- Facets and taxonomy, grouping/top groups, parent-child joins, document blocks,
  and bounded multi-stage rescoring.
- Search pagination without unstable deep paging, search-after, total-hit
  accounting, cancellation, timeouts, memory limits, and collector APIs.
- Filter and query caches with explicit invalidation and memory budgets.

M3 core now includes stored-field projections, stored-field sorting with stable
score/document ties and missing-last values, snapshot-bound cursor pagination,
periodic context cancellation, collector callbacks, match limits, text/keyword/
numeric facets, offset-based highlighting and bounded UTF-8 fragments, and bounded
candidate-prefix reranking with elimination. Searcher exposes the same SearchWith
path over immutable snapshots.

M3 completion adds term vectors with best-effort offsets, TF-IDF More-Like-This,
fuzzy spelling and prefix completion, stored-value grouping/top-groups, two-way
parent-child joins with source-set exclusion, atomic document blocks, ID-based
search-after cursors with snapshot/sort fingerprints, and a typed concurrent LRU
query cache with generation scoping and explicit invalidation. Offset pagination
and ID search-after are both valid only for the same immutable index generation.

Exit gate: end-to-end application examples cover retrieval, display, aggregation,
pagination, cancellation, and refresh under concurrent updates.

### M4: spatial and advanced vectors (6–12 weeks)

- Filtered and exact fallback vector search, byte/float32 storage, cosine/dot/
  Euclidean similarity, quantized vectors, multi-vector and late-interaction APIs.
- Recall/latency curves, graph repair after deletion, vector merge support, and
  memory-bounded construction.
- Latitude/longitude points, bounding boxes, polygons, shapes, Cartesian points,
  and spatial relations using `r_tree` where appropriate and point encodings where
  selective queries need them.

M4 core now includes filtered k-NN with exact fallback for selective or underfilled
filters, exact-oracle recall@k, monotone dot-product distance, repeated multi-vector
fields with exact Chamfer late interaction, and mixed geographic point/box/polygon
fields. Spatial queries use R-tree candidate pruning plus exact point, containment,
and edge checks. Writer merges preserve vector/spatial mappings and deletions.
Filtered vector search has a Lucene/JMH counterpart with filter validation.

M4 completion adds compact float32/int8/uint8/product-quantized HNSW storage,
pre-mutation memory limits, graph-repair deletion with live iteration, HNSW candidate
generation with exact late-interaction scoring, antimeridian box splitting, convex
spherical great-circle containment, and Cartesian point/box/polygon queries. Compact
vectors reconstruct for Distance and may trade query speed for memory. Spherical
polygons must be convex and currently exclude spherical polygon/box overlap.

Exit gate: exact-oracle recall reporting, filtered k-NN correctness, geographic
edge cases, and corpus/dimension-specific benchmarks.

### M5: compatibility and production hardening (ongoing)

- Generated parity matrix for Lucene core and supported modules.
- Large public corpora and query logs, relevance judgments, fuzzing, 32-bit and
  big-endian checks, allocation and RSS budgets, and long-running soak tests.
- Index inspection and repair tools, format migration, observability hooks,
  security/resource-limit review, and semantic-versioning policy.
- Optional Lucene index import/read compatibility only as a separately scoped
  project; no implicit promise of wire compatibility.

M5 core includes `docs/lucene-parity-matrix.md`, InspectIndex/RepairIndex with writer
locking and corruption refusal, post-lock commit/refresh/compact observability hooks,
parser/analysis/wildcard/snapshot fuzz targets, short real fuzz runs, and 32-bit plus
big-endian cross-compilation. Repair discards only uncommitted trailing data and
writes a fresh checksummed snapshot before WAL rotation.

Still open within M5: larger public relevance corpora/query logs, automated parity
matrix generation, race-enabled soak coverage, optional 32-bit and big-endian
runtime checks, and a formal semantic-versioning/migration policy. The initial pinned
NFCorpus relevance runner, a completed 6.38-million-case resumable soak campaign,
process RSS measurements, and opt-in laptop regression budgets are implemented.
`docs/search-hardening-evidence.md` lists results and acceptance contracts. CI is not
required; cross-compilation is not presented as runtime evidence.

### M6: dedicated performance phase (4–8 weeks, then every release)

**Goal:** on equivalent, correctness-checked workloads, make Pluto Search faster
than Lucene 10.5.1 on the same host, within a disclosed statistical margin. The
primary gate is query throughput and p95/p99 latency at matched recall; secondary
gates are indexing throughput, refresh/commit latency, RSS, allocations, index
size, and cold-start time. A result that wins one workload but loses another must
be reported as such, never aggregated into a blanket “faster” claim.

Work items:

1. Freeze corpus generators and queries; verify match sets, ranking contracts,
   vector recall, and returned stored fields before timing.
2. Benchmark in-memory and mmap/durable modes separately. Compare analysis,
   indexing, commit, refresh, term/boolean/phrase/range/vector/hybrid queries,
   facets, highlighting, cold starts, and concurrent read/write workloads.
3. Use JMH for Java and Go `testing.B` with repeated process runs. Record CPU,
   OS, Go, JDK, Lucene, flags, heap/RSS, document counts, selectivity, dimensions,
   and HNSW settings. Keep warmup and measurement outside index construction.
4. Publish medians and dispersion, not a single best run. Run interleaved A/B
   trials and investigate variance before claiming an improvement.
5. Profile Go CPU, heap, allocations, lock contention, and block profiles; use
   Lucene async-profiler/JFR where available. Optimize measured bottlenecks.
6. Evaluate dense primitive posting arrays, document-at-a-time iterators,
   skip lists, block-max/WAND, impact ordering, vectorized distance kernels,
   segment parallelism, caches, and merge policy only behind correctness gates.
   For M1 expansion, prioritize compiled wildcard/regexp/fuzzy automata,
   prefix-restricted expansion, reusable edit-distance scratch, and immutable
   compiled-query caches; the initial fuzzy benchmark allocates about 1.2 MiB.
   For filtered vectors, remove exact-fallback vector copies, reuse exact-search
   buffers, and evaluate accept-filtered HNSW traversal; the M4 smoke path uses
   about 1.33 MiB and 2.026 ms versus Lucene's 12.5 µs on the fixture.
7. Add performance regression budgets on a stable local runner; CI trends are optional.
   GitHub shared runners do not provide authoritative cross-language speed claims.

M6 first pass precomputes posting scores, removes per-query IDF arrays, compiles
wildcards with literal-prefix dictionary restriction, adds bounded zero/one/two-edit
fuzzy matching, eliminates Float64 distance copies, uses typed HNSW/exact-result heaps,
and implements accept-filtered HNSW traversal with exact underfill fallback. Wildcard
and fuzzy fuzzers have independent semantic oracles. On the recorded smoke fixture,
wildcard fell from 192.3 to 9.77 microseconds, fuzzy from 552.2 to 81.2, and filtered
vectors from 2.026 milliseconds to 38.2 microseconds. Go led rare-term, two-term, and
Boolean/filter cases but still trailed on common-term, phrase, fuzzy, vector, and
filtered-vector workloads. These are not release-level claims: JDK 27 is unsupported
by Lucene's vectorization provider, vector recall was not matched, and repeated-process
statistics and resource budgets remain open. See `benchmarks/lucene/README.md`.

The second pass adds direct term filters for vectors, exact HNSW scans, precomputed
fuzzy dictionary metadata, a specialized two-term phrase scan, and fast vector norms
with scaled numerical fallback. The harness now runs native supported JDK 21 with
Lucene's vector module, reports approximate recall at ef/candidate settings 10, 100,
and 1000, checks exact vector results against an independent oracle, launches fresh Go
processes for repetitions, and summarizes independent JMH forks with median/min/max.
Approximate runs with unequal recall are called recall-curve points, not matched-recall
comparisons; exact scans provide the recall-1.0 comparison.

The recorded second-pass full run used five fresh Go processes and three JMH forks on
native JDK 21 with Lucene vectorization enabled. Median Go/Lucene latencies were 2.889/
7.447 microseconds for ordinary vectors and 6.442/11.862 for filtered vectors; rare-term,
two-term, and Boolean/filter queries also led. Exact recall-1.0 vector search trailed at
151.44/129.65 microseconds, fuzzy at 66.21/27.20, and broad filtered vectors at 310.30/
34.60. Approximate recall was higher for Go but unequal, so it is not called matched.
Common-term, phrase, prefix, wildcard, fuzzy, broad, and exact workloads remain targets.
The run was not interleaved and lacks durable/concurrent/latency-tail/RSS coverage. Full
ranges and environment details are in `benchmarks/lucene/README.md`.

The third pass limits HNSW sorting to k results, replaces reflection-based sorting with
generic slices, replaces visited maps with pooled generation-stamped arrays, generates
short ASCII one-edit neighborhoods when cheaper than scans, and chooses exact filtered
searches for broad high-ef requests. These changes preserve the existing model,
differential, exact-oracle, recall, race, and fuzz gates. Pooled buffer memory is an
explicit tradeoff for lower allocation and hashing costs.

The third full run measured Go/Lucene medians of 15.38/27.39 microseconds for fuzzy,
1.652/7.094 for ordinary vectors, 4.876/12.393 for filtered vectors, and 61.84/168.44
for broad unfiltered vectors. Broad filtered improved to 92.72 microseconds but remained
slower than Lucene's 34.60 approximate result; Go deliberately uses exact recall there.
Exact recall-1.0 vector paths also remained slightly slower. Seven measured workloads
now lead, but common-term, phrase, prefix, wildcard, broad filtered, and exact vector
work remain open. See `benchmarks/lucene/README.md` for ranges and allocation tradeoffs.

The fourth pass adds bounded top-10 impact ordering for single-term queries, direct
two-term phrase collection, and a four-accumulator default-Euclidean HNSW path with
checked numerical fallback. Ranked indexes add at most ten integer indexes per unique
term and do not replace general collection for larger pages, Boolean queries, or multi-
term matches. A separate three-run index-build comparison measured about 187 ms versus
199 ms for the previous commit, with approximately 0.85 MiB additional allocation on the
10,000-document fixture; construction did not regress in that check.

The fourth full run reduced common-term/prefix/wildcard medians to 0.165/0.238/0.302
microseconds, fuzzy to 5.955, exact vectors to 98.70, and exact filtered vectors to 66.06,
all below the corresponding Lucene measurements. Phrase was near parity at 53.32/52.75.
Broad filtered exact recall took 68.13 microseconds, below Lucene exact's 76.79 but above
its unequal-recall approximate 34.48. Twelve fixture medians favor Go, with the stated
phrase and broad-filter qualifications. This remains workload-specific evidence, not a
blanket replacement or performance claim.

The first interleaved lifecycle/latency run adds three alternating fresh-process
pairs with p95/p99, durable build/commit/refresh, cold open, four-reader/one-writer
concurrency, and whole-process peak RSS. On the same 10,000-document fixture, Go
led durable build at 272.3/385.9 ms but trailed cold open at 200.1/16.3 ms and
single-add commit at 28.4/17.8 ms. Mean durable refresh was 4.87/3.41 ms, while Go
had lower measured tail values. Concurrent in-memory add+refresh was 6.41/0.309 ms;
concurrent common-term reads were 0.295/19.61 microseconds. Whole-process peak RSS
was 109.1/855.6 MiB, including JMH and all setup/workloads rather than measuring
steady-state index RSS. The harness uses `NIOFSDirectory`, keeps OS caches warm for
cold-open tests, and does not add mmap or matched-recall evidence. These results
make incremental persisted-index loading, commit serialization, and refresh/merge
contention the next profiling targets. Full contracts, ranges, and query tails are
in `benchmarks/lucene/README.md`.

The lifecycle optimization pass adds append-only snapshot reuse, lazy per-term BM25
scores, incremental dictionaries, version-2 indexed snapshots, HNSW topology restore,
preallocated/direct snapshot writes, and unchanged-graph encoding caches. The final
three-trial run measured concurrent add+refresh at 462.5/309.0 microseconds (previously
6,410 microseconds for Go), durable refresh at 0.306/3.379 ms, and cold open at
12.427/16.176 ms (previously 200.1). Commit remains slower at 30.895/18.165 ms but
its focused benchmark allocations fell from 49.7 to 13.9 MiB. Exact recall-1.0 vector
latency/tails were 99.0/139.7 microseconds mean and 104.4/150.5 at p95. Post-
construction query-workload RSS was 120.5/153.8 MiB. These remain fixture-specific,
non-mmap results. Pinned NFCorpus relevance, the completed resumable soak campaign,
and opt-in laptop budgets are documented in `docs/search-hardening-evidence.md`.

The performance hypothesis is that generic typed storage, compact immutable
snapshots, low-allocation query paths, and no JNI/service overhead can win useful
workloads. The counterevidence is Lucene's mature primitive codecs, block-max
scoring, JIT compilation, and modern Java vector APIs. Avoiding boxing is useful
but is not itself proof of superior performance.

## 6. Benchmark contract

`benchmarks/lucene/` contains the Java/JMH reference and scripts. The initial
benchmark uses Lucene 10.5.1 on JDK 21+, an in-memory directory, the same
lower-case ASCII corpus and StandardAnalyzer-compatible token stream, equivalent
term/Boolean/phrase operations, and the same top-k. Vector comparisons additionally
require equal distance semantics, graph parameters where meaningful, candidate
counts, and measured recall.

The fast script is a smoke check. Release comparisons use fixed heaps, sufficient
warmup, multiple forks/processes, pinned power/performance settings where
possible, and archived raw output. Network time spent downloading jars and corpus
generation is never included in measurements.

## 7. Verification strategy

- Table tests for empty/nil indexes, invalid fields, dimensions, duplicate IDs,
  empty queries, unknown fields, boundary ranges, tie scores, and copied storage.
- Model tests compare Boolean, phrase, range, and lexical results against naive
  per-document evaluation over deterministic randomized corpora.
- Lucene differential fixtures compare term sets and scores where exact alignment
  is promised; approximate scores are not rounded into false equivalence.
- HNSW tests compare recall with `vector_search`; hybrid tests use a naive RRF
  oracle and stable tie cases.
- Race tests run searches while shared immutable snapshots are queried. Writer
  races are added with M2.
- Fuzzing covers analyzers, query parsing, persistence decoding, and malformed
  external data as those features arrive.

## 8. Initial explicit limitations

M0 scores each field independently and sums boosted BM25 contributions; it is not
BM25F. Exact phrases require consecutive analyzed tokens and do not implement
slop. Numeric ranges use a sorted in-memory representation, not Lucene points.
Vector search is approximate and currently has no pre-filtered k-NN. All M0 data
is process-local and immutable after batch construction. These limitations are
part of the API documentation, not hidden in this roadmap.

# Proposed additions to Pluto: practical algorithms and data structures

Status: P0 and P1 are merged in PRs #1/#2 and tagged `v0.1.29`/`v0.1.30`.
The P2 packages are implemented on `feature/p2-spatial-and-vector-indexes`.

Date: 2026-12-05

## 1. Executive recommendation

Pluto already has unusually strong coverage of textbook containers, exact string
search, graph algorithms, compression, caches, and probabilistic membership and
cardinality. The best additions are therefore **new capabilities**, not more
heap, tree, sorting, or shortest-path variants.

The highest-value next additions are:

1. **An inverted index with BM25 ranking** (`bm25`). This adds full-text
   retrieval, a major capability absent from the library. BM25 is important
   enough to implement, but it should be a small, composable retrieval package,
   not the beginning of an Apache Lucene port.
2. **Aho–Corasick multi-pattern search** (`aho_corasick`). This is the natural
   multi-pattern counterpart to `substring`, with clear uses in log scanning,
   dictionaries, security signatures, and lexical processing.
3. **A\* heuristic search** (`astar`). This adds goal-directed pathfinding to
   the existing graph algorithms and is small enough to deliver at high quality.
4. **Roaring bitmaps** (`roaring`). These add compressed integer sets and fast
   set algebra for analytics and indexing. The existing `bitmap` package is an
   operation set over raw buffers, not a compressed dynamic set.

The next tier is rendezvous hashing, edit distance plus BK-trees, cuckoo
filters, MinHash/LSH, and DDSketch. R-trees and HNSW are valuable but larger
projects; they should follow demonstrated demand rather than displace the first
group.

**Lucene decision:** build a Lucene-inspired `examples/search` application over
`bm25`, with exact lexical retrieval and score explanations. Do not port Lucene.
Its analysis pipelines, query types, codecs, persistent index formats, update
model, spatial indexes, vector search, and concurrency semantics constitute a
separate search-engine project, not one library module or example.

The P0 implementation includes `bm25` and `examples/search`, `aho_corasick`,
`astar`, `roaring`, and `roaring_ts`. Package READMEs are authoritative for the
final APIs. Roaring follows the planned core-first milestone: array/bitset
containers and algebra are included; run containers and portable serialization
remain deferred. The other APIs closely follow the sketches, with `astar.Search`
returning `(path, found, error)` to distinguish an unreachable goal from invalid
input.

The P1 implementation includes rendezvous hashing, byte/rune edit distance,
BK-trees, cuckoo filters and their `_ts` twin, MinHash plus banded LSH, DDSketch,
Count-Min, reciprocal rank fusion, and exact vector k-NN. Package READMEs define
final APIs, approximation contracts, error behavior, and concurrency boundaries.

The P2 implementation includes a dynamic generic 2-D R-tree and `r_tree_ts`,
plus incremental HNSW with exact-vector recall verification. R-tree deletion uses
balanced underflow reinsertion. HNSW recall benchmarks use a deterministic
clustered corpus committed as code rather than an external dataset download.

All APIs below are sketches for discussion, not promised signatures. Effort
means implementation plus package notes, checked examples, model/differential
tests, benchmarks, and any justified `_ts` twin:

- **S:** 1–3 days
- **M:** 4–8 days
- **L:** 2–4 weeks
- **XL:** 1–3 months or more

## 2. Baseline and selection criteria

This analysis used the committed package index and package documentation. The
uncommitted files under `verification/` were left untouched and were not used
to determine the library surface. The older
`docs/additional-algorithms-to-implment.md` remains the algs4-specific backlog;
this document addresses the broader practical landscape.

Important existing boundaries are:

- `substring` compiles and searches **one exact pattern**; tries provide prefix
  and wildcard lookup but do not scan text for many patterns in one pass.
- `dijkstra`, `bellman_ford`, and `floyd_warshall` find shortest paths without a
  goal-directed heuristic.
- `bitmap` applies Redis-style operations to raw `[]byte` buffers. It does not
  provide sparse compressed containers, dynamic set objects, or portable
  Roaring serialization.
- `bloom` and `bloom_filter` provide approximate membership without general
  deletion. `cuckoo` is an exact hash table, not a cuckoo filter.
- `hyperloglog` estimates distinct counts. `tiny_lfu.FrequencySketch` is a
  public but specialized four-bit, aging, cache-admission sketch capped at 15;
  it is not a general mergeable event-count sketch.
- `stats` provides exact Type-7 quantiles over retained samples, not bounded-
  memory, mergeable quantile summaries.
- `hashing.ConsistentHash` is jump consistent hashing over numbered buckets,
  not highest-random-weight selection over named nodes.
- `kd_tree` indexes 2-D points. `interval_tree` indexes closed 1-D intervals.
  Neither is a dynamic index of multidimensional bounding boxes or an
  approximate high-dimensional vector index.
- `suffix_array`, the tries, and the NFA/DFA packages do not rank documents,
  estimate set similarity, or provide typo-tolerant dictionary search.

Candidates were scored on practical use, capability added, fit with pure-Go
value semantics and zero dependencies, implementation and verification cost,
and synergy with existing packages. A familiar algorithm was rejected when it
would only duplicate an existing capability with different constants.

### Priority summary

| Priority | Proposed package/change | New capability | Impact | Effort |
|---|---|---|---|---|
| P0 | `bm25` | Ranked full-text retrieval over an inverted index | Very high | M/L |
| P0 | `aho_corasick` | One-pass exact search for many patterns | High | M |
| P0 | `astar` | Goal-directed least-cost pathfinding | High | M |
| P0 | `roaring` (+ twin if mutable) | Compressed `uint32` sets and set algebra | Very high | L |
| P1 | `hashing.Rendezvous*` | Minimal-remap placement on named nodes | Medium/high | S |
| P1 | `edit_distance`, `bk_tree` | Typo tolerance and metric-radius search | High | M/L |
| P1 | `cuckoo_filter` (+ twin if mutable) | Approximate membership with deletion | High | M/L |
| P1 | `minhash` | Jaccard sketches and LSH candidate generation | High | M/L |
| P1 | `ddsketch` | Mergeable relative-error streaming quantiles | High | M |
| P1 | `count_min` | General mergeable stream-frequency estimation | Medium/high | S/M |
| P1 | `rank_fusion` | Scale-independent fusion of ranked results | Medium/high | S |
| P1 | `vector_search` | Exact k-NN baseline and HNSW oracle | Medium | S |
| P2 | `r_tree` (+ twin if mutable) | Dynamic spatial bounding-box queries | Medium/high | L |
| P2 | `hnsw` | Approximate high-dimensional nearest neighbors | High, specialized | XL |

P0 means the strongest library fit, not that all four should be started at
once. The recommended delivery order is in section 7.

## 3. P0: build next

### 3.1 `bm25`: inverted index and ranked lexical retrieval

**What it is.** An inverted index maps each term to postings containing a dense
document number and term frequency. BM25 ranks matching documents using inverse
document frequency, saturating term frequency, and document-length
normalization. For document `D`, query term `t`, collection size `N`, document
frequency `df(t)`, term frequency `f`, and average document length `avgdl`, a
useful Lucene-compatible form is:

```text
IDF(t) = log(1 + (N - df(t) + 0.5) / (df(t) + 0.5))

score(D, t) = IDF(t) * f * (k1 + 1) /
              (f + k1 * (1 - b + b * length(D) / avgdl))
```

Sum term scores over query terms. Defaults `k1 = 1.2` and `b = 0.75` match
[Lucene's `BM25Similarity`](https://lucene.apache.org/core/10_5_1/core/org/apache/lucene/search/similarities/BM25Similarity.html).
The `+1` in the IDF expression keeps weights nonnegative; the older raw
probabilistic IDF can become negative for terms occurring in more than half the
documents. The [Stanford information-retrieval text](https://nlp.stanford.edu/IR-book/html/htmledition/okapi-bm25-a-non-binary-model-1.html)
explains why both term frequency and length matter.

**Why it belongs.** Exact substring search answers “where is this byte string?”
BM25 answers “which documents best match these words?” That enables package
documentation search, source-code and log retrieval, mail archives, knowledge
bases, site search, and the lexical side of retrieval-augmented generation. It
is deterministic, inspectable, requires no model or service, and handles exact
identifiers and unusual terms well. BM25 also remains a robust baseline in the
heterogeneous [BEIR retrieval benchmark](https://arxiv.org/abs/2104.08663), and
is the default ranking function behind [SQLite FTS5's `rank`](https://www.sqlite.org/fts5.html#the_bm25_function).
It is useful independently of current vector-search fashion.

**Recommended first release.** An immutable, single-field, in-memory index built
from a document batch. Support generic comparable document IDs, a replaceable
analyzer, OR-of-terms candidate generation, top-k hits, stable tie-breaking,
and per-term score explanations. Return IDs and scores; do not retain original
documents unless the caller asks for that separately.

```go
docs := []bm25.Document[string]{
    {ID: "generics", Text: "Generic data structures in Go"},
    {ID: "graphs", Text: "Graph search and shortest paths"},
    {ID: "search", Text: "Ranked search over a document collection"},
}
index, err := bm25.New(docs, bm25.Config{
    K1: 1.2, B: 0.75, Analyze: bm25.UnicodeWords,
})
if err != nil {
    log.Fatal(err)
}
for _, hit := range index.Search("generic search", 2) {
    fmt.Printf("%s %.4f\n", hit.ID, hit.Score)
}
// index.Explain("generics", "generic search") reports each term's contribution.
```

The default analyzer can split on Unicode letter/number boundaries and lowercase
with Go's `unicode`/`strings` packages. It must not claim full UAX #29 word
segmentation, language-specific stemming, or locale-sensitive folding. Custom
analyzers cover those needs without adding dependencies. Define duplicate query
term handling, empty documents, duplicate IDs, invalid parameters, and equal-
score ordering explicitly.

Building is `O(total tokens)` expected time. A disjunctive query is
`O(sum of selected postings lengths + matches*log k)` for top-k, with index
memory proportional to documents, vocabulary, and postings. An immutable index
needs no `_ts` twin and supports concurrent queries.

**Deliberately deferred.** Mutable updates/deletes, phrase positions, Boolean
query parsing, stored fields, highlighting, facets, BM25F field weighting,
persistence, distributed search, and Lucene file-format compatibility. Those
are separate milestones. Roaring may later compress filterable document sets,
but `bm25` must work without waiting for `roaring`.

**Verification.** Pin hand-computed scores and ranking behavior for rare/common
terms, repeated terms, long/short documents, empty corpora, and `b = 0/1`.
Differential-test against a naive scorer that scans every document and against
a pinned Lucene or independent BM25 oracle using the same tokens. Benchmark
indexing and query latency by vocabulary and posting-list skew. Evaluate small
relevance fixtures with recall and nDCG, not only throughput.

### 3.2 `aho_corasick`: many exact patterns in one scan

**What and why.** Aho–Corasick builds a trie of all patterns, adds failure links
to the longest usable suffix, and scans each input byte once. Construction is
`O(total pattern bytes)` and matching is `O(text bytes + reported matches)`.
The original [Aho–Corasick paper](https://dl.acm.org/doi/10.1145/360825.360855)
notes that scanning cost is independent of the number of keywords.

This is the right tool for keyword filters, log-alert rules, virus or intrusion
signatures, entity dictionaries, tokenization, redaction, and bioinformatics
motifs. Running every pattern through `substring` repeats the input scan;
rewriting hundreds of literals as a regular expression obscures literal-match
semantics and can create a much larger automaton.

```go
matcher, err := aho_corasick.Compile([]string{"error", "timeout", "503"})
if err != nil {
    log.Fatal(err)
}
for m := range matcher.FindAllString("timeout after 30s: error 503") {
    fmt.Printf("pattern=%d [%d:%d]\n", m.Pattern, m.Start, m.End)
}
```

Return pattern index and half-open **byte** offsets. Define overlapping and
nested matches, duplicate patterns, empty patterns, streaming/chunk boundaries,
and whether a separate leftmost-longest mode is worth adding. Start with all
matches and a lazy iterator so callers can stop early. A compiled matcher is
immutable and needs no twin. Sparse transitions save memory; a complete DFA can
be a benchmark-driven option rather than the only representation.

**Verification.** Compare with a naive oracle that checks every pattern at every
byte offset. Include failures through long suffix chains, patterns that are
suffixes of other patterns, overlaps, binary input, chunk splits inside matches,
and early iterator termination. Benchmark against repeated `substring` searches
and the existing DFA path on large pattern sets.

### 3.3 `astar`: goal-directed shortest paths

**What and why.** A\* orders frontier nodes by `g(n) + h(n)`, where `g` is the
known cost from the start and `h` estimates remaining cost. With an admissible
heuristic (never overestimates), it preserves least-cost answers while usually
exploring fewer nodes than Dijkstra on problems with useful geometry. With a
consistent heuristic, already-settled nodes need no reopening. See Hart,
Nilsson, and Raphael's [original A\* paper](https://doi.org/10.1109/TSSC.1968.300136).

Applications include road and grid routing, robot motion planning, games,
puzzle solving, workflow planning, and least-cost configuration changes. A zero
heuristic should make the implementation behave as Dijkstra.

```go
path, ok := astar.Search(start, goal, grid.Neighbors, astar.Manhattan(goal))
if ok {
    fmt.Println(path.Cost, path.Nodes, path.Expanded)
}
```

`Neighbors` should yield `(node, nonNegativeCost)` pairs lazily. Generic node
values belong in a function-based API, with an adapter for
`generic_graph.ValueGraph[N,float64]`; do not duplicate every existing integer-
graph container. Return path, exact cost, and expansion count. Reopen a node
when a cheaper route arrives so correctness does not silently depend on
heuristic consistency. Reject negative/NaN edge costs and invalid heuristic
values. Document that an overestimating heuristic voids optimality and that a
bad heuristic can make A\* slower than Dijkstra.

**Verification.** Differential-test cost and path validity against Dijkstra on
random nonnegative graphs using zero and admissible heuristics, including
inconsistent admissible cases that force reopening. Include unreachable goals,
parallel edges, overflow/non-finite costs, and heuristic-guided expansion-count
benchmarks. A\* is a stateless query and needs no twin.

### 3.4 `roaring`: compressed integer sets

**What and why.** Roaring partitions `uint32` values by their high 16 bits.
Each chunk uses an appropriate container: sorted array for sparse data, an 8
KiB bitset for dense data, and runs where consecutive values compress well.
Set operations merge high-bit keys and operate only on corresponding containers.
The [Roaring paper](https://arxiv.org/abs/1402.6407) explains the layout and
its time/space tradeoffs; the [portable format specification](https://github.com/RoaringBitmap/RoaringFormatSpec/)
defines interoperable serialization and golden test data.

Use cases include analytics predicates, user/tenant segments, permission sets,
database column indexes, faceting, event selection, graph adjacency for dense
integer IDs, and document-ID filters. Example: intersect “active account” with
“premium tier” and “seen this week” without allocating a bitmap as large as the
maximum account ID or a hash entry per member.

```go
var active, premium roaring.Bitmap
active.Add(7)
active.Add(9_000_000)
premium.Add(7)
both := active.Intersection(&premium)
fmt.Println(both.Cardinality()) // 1
for id := range both.All() {
    fmt.Println(id)
}
```

Core operations are add/remove/contains, cardinality, ordered iteration, rank
and select, and/and-not/or/xor, clone, and frozen snapshots. Start with array
and bitset containers, then add run containers and the standard wire codec as a
separate compatibility milestone. Do not change `bitmap`'s Redis bit ordering
or buffer semantics to accommodate this type.

Roaring is not automatically smaller: extremely sparse sets can be cheaper as
sorted slices or hash sets, dense sets can favor raw bitmaps, and long runs
need run containers for the best representation. Benchmark those honest
baselines by density, clustering, universe size, and mutation rate. A mutable
set should follow the `_ts` convention; a builder-plus-immutable design can
avoid a twin but must not pretend to offer mutable semantics.

**Verification.** Model every operation against `map[uint32]struct{}` and sorted
slices. Test container conversion at 4096, run fragmentation, `uint32` limits,
aliasing, empty results, and algebra laws. Decode the specification's golden
files, round-trip all container types, reject malformed lengths/offsets, and
cross-check encoded output with an independent implementation during fixture
generation (not as a runtime dependency).

## 4. P1: strong second-wave additions

### 4.1 Rendezvous/highest-random-weight hashing in `hashing`

For a key and each named node, compute a deterministic pair hash and select the
node with greatest weight. Lookup is `O(nodes)` time and `O(1)` auxiliary space.
Removing a node remaps only keys assigned to that node; adding one remaps only
keys for which it wins. This is useful for cache clients, shard selection,
load balancing, task ownership, and replicated-read ordering.

The [HRW paper](https://www.microsoft.com/en-us/research/wp-content/uploads/2017/02/HRW98.pdf)
formalizes minimal disruption and independent client agreement. Jump consistent
hash already in Pluto is preferable for dense sequential bucket IDs and `O(log
buckets)` lookup; rendezvous hashing handles arbitrary stable node identities
without a ring or virtual-node table.

```go
nodes := []string{"cache-a.example", "cache-b.example", "cache-c.example"}
i := hashing.RendezvousString("user:42", nodes, hashing.Murmur3_128())
fmt.Println(nodes[i])
```

Use unambiguous length framing for key/node bytes, a stable 64-bit hash, and a
documented tie rule. Return `-1` or `(index, false)` for no nodes; duplicate
node identities need an explicit policy. Add ranked successors for failover
and capacity weighting only after the basic contract. Verification should pin
vectors, independence from input node order (or deliberately specify otherwise),
minimal remapping, and distribution across representative key sets.

### 4.2 `edit_distance` and `bk_tree`: typo-tolerant retrieval

Levenshtein distance counts insertions, deletions, and substitutions. It is
useful for “did you mean?”, fuzzy command and filename matching, record linkage,
and approximate dictionary lookup. A two-row dynamic program takes `O(mn)` time
and `O(min(m,n))` memory; a maximum-distance band can substantially reduce work
for small radii. Provide explicit rune-based and byte-based functions rather
than silently treating UTF-8 bytes as characters.

A BK-tree indexes arbitrary values under a metric. During radius search, the
triangle inequality prunes children whose distance interval cannot contain a
match. The structure originates in Burkhard and Keller's
[best-match file searching paper](https://dl.acm.org/doi/10.1145/362003.362025).
It complements exact tries and BM25 rather than replacing them.

```go
fmt.Println(edit_distance.Runes("kitten", "sitting")) // 3
words := bk_tree.New[string](edit_distance.Runes)
words.Add("kitten")
words.Add("sitting")
for _, match := range words.Search("kitcen", 2) {
    fmt.Println(match.Value, match.Distance)
}
```

Make the metric-law precondition explicit. BK-tree search is data-dependent and
can still be `O(n)`; poor metrics, large radii, and degenerate insertion order
can erase the benefit. Test distances against a full matrix oracle and BK
results against brute force, including Unicode, empty strings, radius zero,
and deeply skewed trees. Ship `edit_distance` first as an S/M package, then the
BK-tree if its benchmarks justify the additional mutable container.

### 4.3 `cuckoo_filter`: approximate membership with deletion

A cuckoo filter stores short fingerprints in a bucketed partial-key cuckoo
hash table. Lookup inspects two candidate buckets; insertion may evict and
relocate fingerprints; deletion removes one matching fingerprint. Unlike
Pluto's Bloom filters, it supports dynamic removal without storing full keys.
The [original cuckoo-filter paper](https://www.cs.cmu.edu/~dga/papers/cuckoo-conext2014.pdf)
also establishes the capacity, false-positive, and duplicate-insertion
tradeoffs.

Applications include cache admission, database negative lookups, network
filters, synchronization, and expiring-set membership where rebuilding a Bloom
filter is too expensive.

```go
filter, err := cuckoo_filter.New[string](1_000_000, 0.01)
if err != nil {
    log.Fatal(err)
}
ok := filter.Insert("session:42") // false/error when capacity cannot be found
fmt.Println(ok, filter.Contains("session:42"))
fmt.Println(filter.Delete("session:42"))
```

`Insert` must expose fullness instead of losing an existing fingerprint.
Deleting an item never inserted can delete a colliding item's fingerprint and
create a false negative, so the legal-use contract is crucial. Duplicate
insertions are bounded by two bucket capacities. Initial release should not
promise iteration or merge; those are not natural operations on partial-key
filters. Use `hashing.Funnel` or the established custom-hash constructor
pattern, and make any serialized hash choice stable and versioned.

Test no false negatives after every legal operation sequence, forced kick
exhaustion, duplicates, and measured false-positive rates against disjoint query
sets. A `Delete` result can mean only that a fingerprint was removed, never that
the original key was present; tests must pin that distinction and the rule that
callers delete only keys they successfully inserted. Compare with
`bloom_filter` on memory, lookup, insert, and delete; do not claim universal
superiority.

### 4.4 `minhash`: set-similarity sketches and LSH candidates

MinHash compresses a set into a fixed-length signature. The fraction of equal
signature positions estimates Jaccard similarity because one ideal minhash
collision has probability `|A ∩ B| / |A ∪ B|`. Banding signatures for locality-
sensitive hashing (LSH) then finds likely similar pairs without comparing all
`O(n²)` pairs. The [Mining of Massive Datasets chapter](https://infolab.stanford.edu/~ullman/mmds/ch3n.pdf)
derives the method and covers shingles and candidate generation.

Use it for near-duplicate pages, mirrored documents, repeated training samples,
similar customer/item sets, and clustering candidate generation. Shingling is a
caller policy: word shingles capture different similarity from byte shingles,
and neither captures semantic meaning.

```go
signature := minhash.New(128, 42)
for _, shingle := range wordShingles(text, 5) {
    signature.AddString(shingle)
}
fmt.Println(signature.Jaccard(otherSignature))
candidates := lshIndex.Candidates(otherSignature) // verify exact Jaccard next
```

Keep three layers separate: set/shingle ingestion, immutable signatures, and an
LSH index over generic comparable IDs. Define empty-set behavior, deterministic
seeds, signature compatibility, bands/rows, and threshold selection. LSH can
produce both false candidates and false negatives; the API should return
candidates, not claim exact similar pairs. Differential-test estimates against
exact Jaccard over seeded set families, measure error distributions, and test
candidate recall for known similar pairs. MinHash alone is useful before the
mutable LSH index ships.

### 4.5 `ddsketch`: distributed streaming quantiles

DDSketch maps values to logarithmically sized buckets with a chosen relative
accuracy and stores bucket counts. Sketches with the same mapping merge by
adding counts. This directly addresses latency and size distributions spanning
orders of magnitude, where retaining every sample is expensive and averaging
per-host percentiles is incorrect. The [DDSketch paper](https://arxiv.org/abs/1908.10693)
provides fully mergeable relative-error guarantees; the
[implementation discussion](https://www.datadoghq.com/blog/engineering/computing-accurate-percentiles-with-ddsketch/)
explains the distinction from rank-error guarantees.

```go
sketch, err := ddsketch.New(0.01) // 1% relative accuracy
if err != nil {
    log.Fatal(err)
}
sketch.Add(12.4)
sketch.Add(183.0)
err = sketch.Merge(otherShard)
p99, err := sketch.Quantile(0.99)
```

Use sparse positive and negative bucket maps plus a zero count initially; dense
or bounded stores are later optimizations. Specify NaN/infinity handling,
invalid quantiles, empty results, counter overflow, mapping compatibility, and
accuracy around zero. Follow `stats.Accumulator`: no internal synchronization
and no `_ts` twin.

Verification must use `stats.Quantile` as an exact oracle across sorted,
random, skewed, signed, and merge-shaped inputs. Check the actual relative-
error contract rather than only approximate equality, and verify that every
merge tree has the same accuracy behavior as direct ingestion. Benchmark add,
quantile, merge, allocation, and bucket count against retaining and sorting all
samples.

## 5. P2: valuable, larger, demand-driven projects

### 5.1 `r_tree`: dynamic multidimensional bounding boxes

An R-tree groups entries under nested minimum bounding rectangles and descends
only into branches overlapping the query. R\*-tree split and reinsertion rules
usually improve real-world quality. Unlike `kd_tree`, entries have area/volume
and can be updated or deleted. Unlike `interval_tree`, dimensions are
independent axes. [SQLite's R\*Tree documentation](https://www.sqlite.org/rtree.html)
describes the common overlap/containment use and the important fact that a
bounding-box index produces candidates for exact geometry checks.

Use it for GIS features, viewport queries, CAD, collision broad phases,
multidimensional time/space ranges, and spatial joins.

```go
tree := r_tree.New[string]()
tree.Insert(g_lib.RectHV{Xmin: 0, Ymin: 0, Xmax: 10, Ymax: 8}, "depot")
for bounds, id := range tree.Overlaps(viewport) {
    fmt.Println(id, bounds) // exact shape test, if needed, remains caller work
}
```

Start in 2-D over `g_lib.RectHV`, with generic values and an equality strategy
for deletion. A packed immutable STR builder is a useful lower-risk first
release; dynamic R\* insertion/deletion and a twin can follow. Invariants must
check balanced leaves, parent bounds, entry counts, and NaN coordinates. Model
queries against a linear scan and benchmark overlap-heavy adversarial data as
well as uniformly distributed rectangles. Do not advertise guaranteed `O(log n)`
for every R-tree query: overlap can force broad traversal.

### 5.2 `hnsw`: approximate vector nearest neighbors

Hierarchical Navigable Small World graphs are multi-layer proximity graphs for
approximate k-nearest-neighbor search. They are widely useful for embeddings,
image and audio features, recommendation, and semantic retrieval. The
[HNSW paper](https://arxiv.org/abs/1603.09320) describes incremental insertion,
scale-separated layers, and heuristic neighbor selection.

```go
index, err := hnsw.New[string](hnsw.Config{
    Dim: 128, M: 16, EfConstruction: 200,
    Distance: hnsw.CosineDistance, Seed: 42,
})
if err != nil {
    log.Fatal(err)
}
err = index.Add("doc-1", embedding)
hits := index.Search(queryEmbedding, 10, 50) // k=10, efSearch=50
```

This belongs in Pluto only as a focused algorithm package: caller-provided
vectors and distances, generic IDs, insertion, and approximate top-k. It is not
an embedding model, vector database, persistence layer, filter language, or
distributed service. Deletion and concurrent rebuild/snapshot semantics should
be explicit later milestones.

HNSW is P2 because correct neighbor selection, graph maintenance, parameter
guidance, memory use, and meaningful recall evaluation are substantially harder
than a basic graph search. Test against exact brute-force k-NN on small inputs,
then publish recall@k versus latency on public ANN datasets with dimensions,
seed, metric, `M`, `efConstruction`, and `efSearch` recorded. Throughput without
recall is not a valid benchmark. A simple exact vector-search helper is a useful
prerequisite and oracle.

## 6. Small additions and deliberate exclusions

### Useful small companions

- **General `count_min` (P1, S/M):** unsigned event counts, configurable
  `(epsilon, delta)`, merge, and stable seeded hashes would support telemetry,
  traffic accounting, and approximate frequencies without the four-bit cap and
  aging behavior of `tiny_lfu.FrequencySketch`. Keep the packages separate:
  cache-admission recency and general stream frequency are different contracts.
  The reference is Cormode and Muthukrishnan's
  [Count-Min paper](https://doi.org/10.1016/j.jalgor.2004.04.003).
- **`rank_fusion` (P1 with BM25, S):** reciprocal rank fusion combines ranked
  lists without requiring scores to share a scale. For rank positions starting
  at one, add `weight / (k + rank)` per list; `k = 60` is a conventional
  starting point, not a universal optimum. This is particularly useful for
  combining BM25 and vector results. Define duplicate IDs, missing ranks,
  weights, and ties. See the [RRF paper](https://dl.acm.org/doi/10.1145/1571941.1572114).
- **Exact brute-force vector k-NN (P1 prerequisite to HNSW, S):** a small
  `vector_search` helper gives users a correct low-scale option and supplies
  the HNSW oracle. It should return distances and IDs and reject mismatched
  dimensions and NaN according to one documented policy.

### Do not prioritize

- **A full or partial Lucene API port.** Even “core” Lucene spans analysis,
  documents, indexing, queries, codecs, storage, spatial and vector structures,
  and utilities, as shown in the [official overview](https://lucene.apache.org/core/10_5_1/core/overview-summary.html).
  Mechanical Java API translation would also fight Pluto's generic value-
  oriented design. Reuse algorithms and differential oracles, not Java shapes.
- **A search server, query language, or persistence system.** These deserve
  their own requirements. `examples/search` should remain a runnable demo,
  consistent with Pluto's existing example exception.
- **More sorting, priority-queue, balanced-tree, or shortest-path variants**
  without a new behavioral contract. Current coverage is already deep; a new
  name and different constants are not enough.
- **Suffix automata/DAWGs and finite-state transducers merely to imitate
  Lucene.** They are worthwhile only with a concrete memory or automaton
  requirement that `suffix_array`, `patricia_trie`, and `dfa` do not satisfy.
- **Lock-free collections as a blanket next step.** They add substantial memory-
  ordering and validation risk, not a new general algorithmic capability. Add
  one only for a measured workload that the existing `_ts` designs cannot meet.
- **t-digest before DDSketch.** t-digest is useful, especially for extreme
  quantiles, but DDSketch's explicit relative-error and merge contract is a
  cleaner first streaming-quantile addition alongside exact `stats` quantiles.

## 7. Suggested delivery sequence and acceptance bar

1. **`bm25` plus `examples/search`.** Highest new user-visible capability. The
   example should index a small directory or built-in corpus, run lexical
   queries, print IDs and scores, and optionally explain a score. It should be
   recognizably Lucene-inspired in workflow, not a Lucene API clone.
2. **`aho_corasick` and `astar`.** Independent, well-bounded algorithms with
   strong oracles and checked examples. They broaden both string and graph use
   without changing existing APIs.
3. **`roaring`.** Deliver core containers and algebra first; portable wire
   compatibility and run containers form a separately testable milestone.
   Revisit compressed filter/postings integration only after measurements.
4. **Rendezvous hashing, RRF, and DDSketch.** Small-to-medium packages with
   clear distributed-systems value and excellent independent oracles.
5. **Cuckoo filter, edit distance/BK-tree, and MinHash/LSH.** Each adds a real
   capability but needs careful probabilistic or worst-case documentation.
6. **R-tree and HNSW after a concrete consumer.** Build the exact/oracle
   versions first, then the advanced indexes with recall/quality benchmarks.

Every new package should preserve the house contract: stdlib only; elements by
value; no `any` boxing; natural and function-based construction where ordering,
equality, or hashing requires it; `iter.Seq`/`Seq2` for lazy traversal; explicit
panic/error rules; no twin for immutable values or stateless queries; and a
snapshot-disciplined `_ts` twin for mutable structures genuinely intended for
goroutine sharing.

A candidate is done only when it has:

- package README, root package entry, and `docs/packages/<name>.md` notes;
- checked examples demonstrating the motivating use case;
- deterministic model or differential tests, structural invariants where
  applicable, and malformed-input tests for any codec;
- probabilistic tests that measure error/recall distributions rather than
  asserting one lucky random outcome;
- benchmarks against the simplest honest baseline (linear scan, sorted slice,
  raw bitmap, built-in map, Dijkstra, or exact k-NN);
- complexity and worst-case documentation, including approximation and legal-
  use preconditions; and
- `make build`, `make test`, `make vet`, and `make race` when shared mutable
  state is involved.

The central principle is to add capabilities that compose: Aho–Corasick for
multi-pattern scanning, BM25 for lexical candidate ranking, MinHash for set
similarity, HNSW for vector candidates, and RRF for combining ranked evidence.
That provides much more long-term value than reproducing a large search-engine
API surface in one monolithic package.

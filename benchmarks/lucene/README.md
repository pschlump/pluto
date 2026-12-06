# Lucene comparison benchmark

This harness compares package `search` with Apache Lucene 10.5.1 on the same
10,000-document generated corpus. Both implementations index an ASCII text body,
an exact category, and a 16-dimensional Euclidean vector. Both verify 5,001 common-term
matches, one rare-term match, 3,334 exact-phrase matches, and document 17 as its own
nearest vector before running benchmarks.

The measured operations are top-10 common and rare terms, prefix, wildcard,
one-edit fuzzy, two-term disjunction, Boolean with a keyword filter, exact phrase,
HNSW vector search, and filtered HNSW vector search. The filtered query validates
that every returned document has category `even`. The expanded queries all verify
5,001 matches on the default
corpus. Go fuzzy uses Unicode Levenshtein distance; Lucene uses its automaton and
Damerau-Levenshtein behavior, so only the shared corpus match set is asserted.
Go uses HNSW M=16 and
EfConstruction=100; Lucene uses its corresponding defaults. Different graph
implementations can have different recall, so throughput alone is not a valid
vector-quality comparison. The M6 performance phase adds recall-at-k curves.

## Run

Requirements: Go 1.27+, JDK 21+ (Lucene 10 requires Java 21), `curl`, and
`shasum`. On this macOS checkout the script automatically selects Homebrew's
current JDK when `JAVA_HOME` is unset.

```sh
./benchmarks/lucene/run.sh
```

For a short smoke run:

```sh
QUICK=1 ./benchmarks/lucene/run.sh
```

`DOCS`, `GO_BENCHTIME`, and `GO_COUNT` are configurable. Full runs default to five Go
process repetitions and three JMH forks; `JMH_WARMUPS`, `JMH_ITERATIONS`,
`JMH_WARMUP_TIME`, `JMH_MEASUREMENT_TIME`, and `JMH_FORKS` are configurable. The script
downloads version-pinned Maven Central jars into `.cache/`, verifies their published
SHA-1 files, compiles the Java/JMH benchmark, and stores raw output plus revision,
host, toolchain, and settings metadata under `.cache/results/`. Downloads and
compilation are outside the measured regions. The cache is ignored by Git.

## Recorded M0 smoke comparison

Measured on 2026-12-05 on an Apple M4 Max (darwin/arm64), Go 1.27.4,
Lucene 10.5.1, JMH 1.37, and JDK 27.0.1.1 with 10,000 documents. `QUICK=1` used
200 ms Go measurement and one 500 ms JMH warmup plus two 500 ms measurements in
one fork. “Original Go” is the initial dense-array M0 evaluator. “Optimized Go”
uses compiled posting iterators, bitset filters, and specialized term/disjunction
and phrase paths.

| Workload | Original Go | Optimized Go | Lucene |
|---|---:|---:|---:|
| Common term | 22.9 µs | 14.5 µs | 7.21 µs |
| Two-term match | 28.6 µs | **23.3 µs** | 31.6 µs |
| Boolean/filter | 52.8 µs | 44.9 µs | 44.3 µs |
| Exact phrase | 754.8 µs | 75.0 µs | 55.8 µs |
| Rare term | not measured | **0.124 µs** | 1.53 µs |
| Vector (unchanged algorithm) | 9.08 µs | 9.55 µs | 6.48 µs |

Typical lexical-query allocations fell from approximately 92 KiB to under 1 KiB;
Boolean/filter allocations fell from approximately 277 KiB to 2.7 KiB. Lucene
reported that its vectorization path was unavailable on JDK 27. Vector recall was
not matched, so vector throughput is not a quality-controlled comparison.

These are short, workload-specific smoke results, not release-level evidence.
The optimized engine is faster in two measured lexical cases, at rough Boolean
parity, and slower on common terms, phrases, and vectors.

## Recorded M1 expanded-query smoke comparison

Same host and quick-run methodology, after adding analysis and query expansion:

| Workload | Go | Lucene |
|---|---:|---:|
| Prefix | 14.5 µs | 7.58 µs |
| Wildcard | 192.3 µs | 7.60 µs |
| One-edit fuzzy | 552.2 µs | 29.2 µs |

Before M6, wildcard compiled a Go regexp and scanned the sorted dictionary. Fuzzy
additionally ran dynamic-programming edit distance for terms passing the length
filter, causing about 1.2 MiB and 36,000 allocations per query on this corpus. These
were intentional correctness-first implementations and are the baseline for the M6
comparison below.

## Recorded M4 filtered-vector smoke comparison

| Workload | Go | Lucene |
|---|---:|---:|
| Filtered vector, k=10 | 2.026 ms | 12.5 µs |

Both returned ten documents satisfying category `even`. The pre-M6 Go path underfilled
its approximate filtered candidates and triggered exact fallback, then copied filtered
vectors before calling the generic exact-search package. That allocated about
1.33 MiB and 5,097 objects per query. This was the correctness baseline for the M6
no-copy and accept-filtered traversal work below.

## Recorded M6 first-pass smoke comparison

Measured with the same host, versions, corpus, and `QUICK=1` settings after
precomputed posting scores, prefix-restricted compiled wildcards, bounded fuzzy
matching, no-copy Float64 distances, typed HNSW heaps, and accept-filtered graph
traversal. Lucene throughput is converted to mean latency with `1 / score`.

| Workload | Previous Go | M6 Go | Lucene this run |
|---|---:|---:|---:|
| Common term | 14.5 µs | 9.32 µs | 7.24 µs |
| Two-term match | 23.3 µs | **19.4 µs** | 32.8 µs |
| Boolean/filter | 44.9 µs | **40.5 µs** | 44.7 µs |
| Exact phrase | 75.0 µs | 69.5 µs | 54.9 µs |
| Rare term | 0.124 µs | **0.114 µs** | 1.51 µs |
| Prefix | 14.5 µs | 9.83 µs | 7.53 µs |
| Wildcard | 192.3 µs | 9.77 µs | 7.60 µs |
| One-edit fuzzy | 552.2 µs | 81.2 µs | 28.5 µs |
| Vector | 9.55 µs | 9.15 µs | 7.03 µs |
| Filtered vector | 2.026 ms | 38.2 µs | 11.8 µs |

Wildcard allocations fell to 1.1 KiB/10 objects. Fuzzy fell from about 1.2 MiB and
36,000 objects to 1.05 KiB/7 objects. Ordinary vector search uses 3.18 KiB/13 objects;
filtered vector search uses 15.2 KiB/18 objects instead of about 1.33 MiB/5,097.
Filtered-vector improvement is approximately 53× against the prior Go baseline, but
it remains about 3.2× slower than this Lucene run.

This remains a short smoke run on unsupported JDK 27, not a statistically valid M6
release claim. Vector recall has not been matched, and the table deliberately keeps
wins and losses separate. Common-term, phrase, fuzzy, vector, and filtered-vector
performance still need work. A supported JDK, repeated process/fork runs, recall@k,
and indexing/refresh/commit and resource measurements remain required.

## Interpretation

Go output is nanoseconds per operation; Java output is operations per
millisecond. Convert Java throughput to mean milliseconds with `1 / score`.
JMH reports confidence intervals; a single Go process does not provide equivalent
cross-run dispersion. For release claims use `GO_COUNT=5` or more, three or more
JMH forks, a quiescent host, and the full M6 methodology in
`docs/lucene-replacement-plan.md`.

This initial comparison deliberately uses Lucene's `ByteBuffersDirectory` and an
immutable Go index. It does not measure durable storage, segment merging, live
refresh, or Lucene's mmap implementation. No general “Go is faster” conclusion is
valid from the smoke run.

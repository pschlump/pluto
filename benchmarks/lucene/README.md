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
implementations have different recall, so throughput alone is not a valid vector-quality
comparison. Sixteen deterministic queries measure recall@10 at Go ef=10/100/1000 and
Lucene k=10/100/1000. Separate exact benchmarks use Go's exhaustive HNSW scan and
Lucene's direct `VectorScorer`, returning ten results with primitive top-k storage.
The Java exact path is checked against an independent brute-force oracle. Approximate
recall-curve results are not called matched unless their measured recall actually agrees.

## Run

Requirements: Go 1.27+, JDK 21+ (Lucene 10 requires Java 21), `curl`, and
`shasum`. On this macOS checkout the script automatically selects Homebrew's
current JDK when `JAVA_HOME` is unset. Prefer a supported JDK LTS release and set
`JAVA_HOME` explicitly. The recorded second-pass run uses native Temurin 21.0.13.1+2;
Java is compiled with `--release 21`, and the harness enables `jdk.incubator.vector`.
The JDK archive used for that run is in ignored `.cache/` storage, not a project dependency.

```sh
./benchmarks/lucene/run.sh
```

For a short smoke run:

```sh
QUICK=1 ./benchmarks/lucene/run.sh
```

To check contracts and recall without JMH timing (Go benchmark timing still runs):

```sh
QUICK=1 VERIFY_ONLY=1 ./benchmarks/lucene/run.sh
```

`DOCS`, `GO_BENCHTIME`, and `GO_COUNT` are configurable. Full runs default to five Go
process repetitions and three JMH forks; `JMH_WARMUPS`, `JMH_ITERATIONS`,
`JMH_WARMUP_TIME`, `JMH_MEASUREMENT_TIME`, and `JMH_FORKS` are configurable. The script
downloads version-pinned Maven Central jars into `.cache/`, verifies their published
SHA-1 files, compiles the Java/JMH benchmark, and stores raw output plus revision,
host, toolchain, and settings metadata under `.cache/results/`. `summary.md` reports
median/min/max latency across the independent Go processes and JMH forks. Downloads
and compilation are outside the measured regions. The cache is ignored by Git.

For durable lifecycle, concurrency, tail-latency, cold-open, and resource evidence, run:

```sh
./benchmarks/lucene/run-workloads.sh
```

`QUICK=1 DOCS=1000 ./benchmarks/lucene/run-workloads.sh` is a contract smoke test,
not a performance result. Full workload runs default to three interleaved process
pairs: Go runs first in odd trials and Lucene runs first in even trials. `TRIALS`,
`QUERY_SAMPLES`, `LIFECYCLE_OPS`, `CONCURRENT_OPS`, and `WORKLOAD_RESULTS` are
configurable. The runner writes per-trial JSON, JMH output, environment metadata,
external peak-RSS measurements, and `summary.md`. JMH failures are fatal rather
than silently omitting a workload. Lucene durable tests use `NIOFSDirectory`;
neither implementation claims mmap coverage here.

For the pinned public relevance contract:

```sh
go run ./benchmarks/lucene/relevance
```

To enforce the named laptop's generous local workload budgets, set
`BUDGETS=benchmarks/lucene/laptop-budgets.json` when running workloads.

## Resumable soak

Start an opt-in campaign from the repository root:

```sh
./benchmarks/lucene/run-soak.sh
```

A new campaign defaults to a fixed seed, a seven-day deadline, and 100 cases per
bounded process. Cases are deterministic functions of the campaign seed and case
number. The runner checkpoints progress and completed-case journals under
`benchmarks/lucene/.cache/soak/`; restarting resumes the existing campaign without
extending its deadline. A live-PID lock prevents two runners from sharing one state
directory.

Request a clean stop with:

```sh
touch benchmarks/lucene/.cache/soak/stop
```

The stop file is checked between cases. After the current case and checkpoint finish,
the runner exits. Remove `stop` and invoke `run-soak.sh` again to resume before the
campaign deadline. To start a separate campaign, use a different `SOAK_STATE`
directory rather than copying an existing campaign.

The watchdog requires 50% battery before starting a chunk, resumes charging at 60%,
and polls every 30 seconds. Battery waits are not active soak time. On macOS,
unavailable battery status pauses the runner unless `BATTERY_ALLOW_UNKNOWN=1` is set.
`SOAK_STATE`, `SOAK_CASES`, `SOAK_CAMPAIGN_HOURS`, `SOAK_PAUSE_AT`,
`SOAK_RESUME_AT`, `SOAK_POLL_SECONDS`, and `SOAK_BATTERY_HELPER` are configurable.
Changing `SOAK_CAMPAIGN_HOURS` does not extend an existing campaign.

`soak.json` contains completed cases, the next case, active execution seconds, and the
last checkpoint. `campaign.json` records the seed, fixed deadline, and source revision.
Failures are persisted immediately as deduplicated JSON files in `findings/`, each
with the failing cases, error, revision, and a reproduction command. Replay any case
without changing campaign state:

```sh
go run ./benchmarks/lucene/soak -seed 344878044239 -replay-case 6382431
```

Preserve every finding before cleaning a campaign. Once a clean run is summarized and
its detailed journals are no longer needed, remove its ignored state and helper to
reclaim disk space and make the next run a fresh campaign:

```sh
rm -rf benchmarks/lucene/.cache/soak
rm -f benchmarks/lucene/.cache/bin/pluto-soak
```

The completed initial campaign and its limitations are recorded in
`docs/search-hardening-evidence.md`.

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

## Recorded M6 second-pass repeated comparison

Measured on 2026-12-05 local time on the same Apple M4 Max with Go 1.27.4,
Lucene 10.5.1, JMH 1.37, and native Temurin 21.0.13.1+2. Lucene's supported vector
module was enabled (`preferredBitSize=128`). Go values are medians over five fresh
processes. Lucene values are medians of three per-fork measurement means. Ranges are
minimum–maximum across those process/fork samples, not confidence intervals.

| Workload | Go median (range) | Lucene median (range) |
|---|---:|---:|
| Common term | 8.86 µs (8.86–9.00) | 7.16 µs (6.61–7.51) |
| Two-term match | **19.22 µs** (18.68–19.54) | 31.01 µs (30.80–31.24) |
| Boolean/filter | **40.17 µs** (39.87–40.47) | 42.78 µs (42.54–43.33) |
| Exact phrase | 56.64 µs (56.51–56.73) | 53.39 µs (51.71–56.56) |
| Rare term | **0.114 µs** (0.110–0.115) | 1.603 µs (1.598–1.615) |
| Prefix | 9.30 µs (9.25–9.35) | 7.03 µs (6.93–7.22) |
| Wildcard | 9.33 µs (9.26–9.38) | 7.09 µs (7.05–7.22) |
| One-edit fuzzy | 66.21 µs (64.66–67.09) | 27.20 µs (26.88–27.23) |
| Vector, ef/k=10 | **2.889 µs** (2.823–2.909) | 7.447 µs (7.057–7.540) |
| Filtered vector, ef/k=10 | **6.442 µs** (6.317–6.495) | 11.862 µs (11.695–12.205) |
| Vector, broad ef/k=1000 | 232.23 µs (230.82–232.87) | 159.71 µs (148.10–162.60) |
| Filtered vector, broad ef/k=1000 | 310.30 µs (307.58–312.03) | 34.60 µs (34.56–35.37) |
| Exact vector, recall 1.0 | 151.44 µs (151.23–152.10) | 129.65 µs (127.85–129.93) |
| Exact filtered vector, recall 1.0 | 91.27 µs (91.05–91.65) | 76.57 µs (75.87–81.04) |

At ef/k=10, Go recall@10 was 1.0000 for both vector modes; Lucene was 0.9188
unfiltered and 0.9563 filtered. At 100, Lucene reached 0.9500/0.9875, unchanged at
1000; Go remained 1.0000. These approximate speed comparisons therefore have unequal
recall and are labeled as such even where Go is both faster and higher-recall on this
fixture. Exact modes are the recall-1.0 comparison.

The second pass's fast norm, exact-scan, direct-filter, dictionary-metadata, and
specialized phrase work improved all these Go baselines. Five paths lead Lucene, but
common-term, phrase, prefix, wildcard, fuzzy, broad vector, and exact vector cases still
lose. Broad filtered vector performance is particularly poor and remains a priority.
The comparison was not interleaved A/B and does not cover p95/p99, durable storage,
indexing/refresh/commit, RSS, cold start, or concurrent read/write workloads. It is
stronger repeated evidence, not a general replacement or blanket performance claim.

## Recorded M6 third-pass repeated comparison

Same host, toolchain, corpus, and five-Go-process/three-JMH-fork methodology as the
second pass. This table focuses on changed paths; all values are fresh medians from
this run, not reuse of the earlier Java measurements.

| Workload | Second-pass Go | Third-pass Go | Third-pass Lucene |
|---|---:|---:|---:|
| One-edit fuzzy | 66.21 µs | **15.38 µs** | 27.39 µs |
| Vector, ef/k=10 | 2.889 µs | **1.652 µs** | 7.094 µs |
| Filtered vector, ef/k=10 | 6.442 µs | **4.876 µs** | 12.393 µs |
| Vector, broad ef/k=1000 | 232.23 µs | **61.84 µs** | 168.44 µs |
| Filtered vector, broad ef/k=1000 | 310.30 µs | 92.72 µs | 34.60 µs |
| Exact vector, recall 1.0 | 151.44 µs | 150.05 µs | 128.86 µs |
| Exact filtered vector, recall 1.0 | 91.27 µs | 90.61 µs | 78.73 µs |

Result limiting, generic sorting, and pooled generation-stamped visited arrays produced
the HNSW gains. Ordinary vector allocation fell to 1.28 KiB; filtered vector uses 13.0 KiB.
Broad filtered requests now select exact scanning when `ef>=100` and `ef` reaches roughly
one fifth of the filtered population, trading approximate traversal for exact recall and
lower measured cost. Its 92.72 µs result is therefore recall 1.0, while Lucene's broad
filtered approximate result remained 0.9875. This is not a matched-recall win; the exact
Lucene comparison is the separate 78.73 µs row.

One-edit ASCII candidate generation reduced fuzzy latency below Lucene on this corpus.
It uses 3.43 KiB/360 allocations instead of the scan path's 1.05 KiB/7, an explicit
allocation-versus-latency tradeoff. Non-ASCII, longer, two-edit, and cost-unfavorable
queries retain the general matcher/scan. Generation is covered by exhaustive differential
tests and fuzzing against `edit_distance`.

Go now leads seven measured paths: rare term, two-term, Boolean/filter, fuzzy, ordinary
vector, broad unfiltered vector, and filtered vector. Common-term, phrase, prefix,
wildcard, broad filtered, and exact vector workloads remain slower. Pool memory,
noninterleaved execution, durable/concurrent workloads, tail latency, and RSS remain
outside the completed evidence.

## Recorded M6 fourth-pass repeated comparison

Same host, toolchain, corpus, and five-Go-process/three-JMH-fork methodology. These are
fresh medians from the fourth-pass run.

| Workload | Third-pass Go | Fourth-pass Go | Fourth-pass Lucene |
|---|---:|---:|---:|
| Common term | 8.951 µs | **0.165 µs** | 7.179 µs |
| Prefix | 9.429 µs | **0.238 µs** | 7.098 µs |
| Wildcard | 9.497 µs | **0.302 µs** | 7.024 µs |
| One-edit fuzzy | 15.38 µs | **5.955 µs** | 27.459 µs |
| Exact phrase | 56.88 µs | 53.32 µs | 52.75 µs |
| Vector, ef/k=10 | 1.652 µs | **1.265 µs** | 7.274 µs |
| Vector, broad ef/k=1000 | 61.84 µs | **62.96 µs** | 161.74 µs |
| Filtered vector, ef/k=10 | 4.876 µs | **4.561 µs** | 11.648 µs |
| Filtered vector, broad ef/k=1000 | 92.72 µs | 68.13 µs | 34.48 µs |
| Exact vector, recall 1.0 | 150.05 µs | **98.70 µs** | 129.76 µs |
| Exact filtered vector, recall 1.0 | 90.61 µs | **66.06 µs** | 76.79 µs |

Bounded impact ordering stores ten ranked indexes per unique term and produces the
common-term/prefix/wildcard gains. Fuzzy gains come from avoiding the general collector
for its single expansion. Direct two-term phrase collection removes generic iterator
dispatch; its 53.32/52.75 µs result is near parity with overlapping ranges, not a claimed
win. Default Euclidean HNSW uses four accumulators and skips redundant finite checks on
indexed vectors, producing exact recall-1.0 wins over Lucene's exact scorer.

Broad filtered Go deliberately uses exact recall and takes 68.13 µs. That is faster than
Lucene's exact filtered 76.79 µs but slower than Lucene's lower-recall broad approximate
34.48 µs. These must not be presented as a matched approximate loss or win. Across the
fixture, twelve Go medians are lower, phrase is near parity, and broad filtered remains
slower only against Lucene's unequal-recall approximate mode.

The separate three-run index-build check measured about 187 ms versus 199 ms for the
previous commit, with approximately 0.85 MiB additional allocation from ranked indexes.
This is one generated in-memory fixture, not a general indexing-throughput guarantee.
Tail latency, durable/concurrent workloads, RSS, cold starts, and interleaved trials
remained outside that mean-only pass and are addressed in the next section.

## Recorded M6 interleaved workload comparison

Measured on 2026-12-05 local time on the Apple M4 Max with Go 1.27.4,
Lucene 10.5.1, JMH 1.37, and native Temurin 21.0.13.1+2. Three fresh process
pairs alternated execution order (Go/Lucene, Lucene/Go, Go/Lucene). Values are
medians of per-trial statistics; parentheses are the range of trial means.
Go query workloads used 10,000 measured operations after 1,000 warmups. JMH query
workloads used three 200 ms warmups and five 500 ms measurements. Go lifecycle
workloads used 20 samples and concurrent writers used 200 operations. Concurrent
readers ran throughout the writer phase; Go tail percentiles used bounded 100,000-
sample reservoirs per reader while means and counts included every read. JMH used
the method-specific warmups and five 500 ms measurements in the source.
Build and cold-open are single-shot per process, so their displayed p95/p99 is only
the single observation.

The durable build includes adding all documents, constructing the searchable index,
committing, opening a reader, and checking the common-term count. Commit measures
one add plus commit with Go `SyncCommit`; refresh measures one add plus published
reader refresh. Concurrent workloads use an in-memory index, four readers, and one
writer that adds and refreshes on every operation. Cold open includes writer and
reader construction, a checked query, and close in a fresh process. OS caches were
not dropped, so this is a cold engine/open measurement with warm file caches, not
a cold-disk claim. Go reopen decodes source records and rebuilds its index; Lucene
opens its persisted segments. Durable Lucene uses `NIOFSDirectory`, not mmap.

| Workload | Go mean (range) | Go p95 / p99 | Lucene mean (range) | Lucene p95 / p99 |
|---|---:|---:|---:|---:|
| Concurrent reader | **0.295 µs** (0.292–0.305) | 0.625 / 1.500 µs | 19.614 µs (19.518–19.885) | 27.136 / 60.480 µs |
| Concurrent writer add+refresh | 6.410 ms (6.337–6.428) | 7.046 / 7.262 ms | **0.309 ms** (0.308–0.314) | 0.793 / 1.596 ms |
| Durable build | **272.281 ms** (271.245–277.125) | single shot | 385.868 ms (382.904–395.127) | single shot |
| Durable cold open | 200.054 ms (188.867–200.967) | single shot | **16.311 ms** (15.896–16.505) | single shot |
| Durable add+commit | 28.414 ms (27.008–29.420) | 29.928 / 32.085 ms | **17.753 ms** (17.353–18.126) | 24.566 / 29.850 ms |
| Durable add+refresh | 4.874 ms (4.664–4.904) | **5.197 / 5.236 ms** | **3.413 ms** (3.364–3.415) | 7.362 / 8.791 ms |
| Common-term query | **0.178 µs** (0.169–0.213) | 0.291 / 0.334 µs | 6.778 µs (6.748–6.814) | 7.080 / 8.704 µs |
| Boolean/filter query | **40.395 µs** (40.365–40.546) | 42.833 / 48.708 µs | 42.846 µs (42.807–43.539) | 45.568 / 52.345 µs |
| Exact-phrase query | 52.990 µs (52.922–53.111) | 55.500 / 61.250 µs | **49.784 µs** (49.709–50.970) | 55.232 / 60.544 µs |
| Approximate vector query | **1.237 µs** (1.232–1.276) | 1.500 / 1.709 µs | 6.764 µs (6.496–6.787) | 7.208 / 8.790 µs |

The durable-build result favors Go, but cold open is about 12.3 times slower and
single-document commit about 1.60 times slower. Full-snapshot serialization and
rebuilding every vector graph on open are therefore major lifecycle costs, not
offset by a blanket durability win. Mean durable refresh favors Lucene, while Go's
p95/p99 were lower in this run; only 20 Go lifecycle samples make those tail values
indicative rather than a strong distribution estimate.

Concurrent readers retained low latency, but the Go writer was about 21 times
slower than Lucene's in-memory add+refresh path. This is the clearest new workload
target. Phrase latency slightly favored Lucene in this run and was near parity in
the fourth-pass mean-only run; there is no demonstrated Go phrase advantage.
Approximate vector recall remains unequal as documented above, so its latency is
a recall-curve point, not matched-recall evidence.

External `/usr/bin/time` measured median whole-process peak RSS of 109.062 MiB for
Go (103.812–112.422) and 855.562 MiB for Lucene/JMH (853.625–862.734). Java used a
64 MiB initial and 2 GiB maximum heap. These peaks include JMH, corpus setup, all
workloads, and runtime overhead; they are not steady-state index RSS or an index-
size comparison. The median final Go heap allocation was 52.091 MiB.

The next performance investigations should profile incremental persisted-index
loading, commit serialization, and refresh/merge contention before changing hot
paths. No mmap, matched-recall vector, public-corpus, or blanket Lucene superiority
claim follows from this fixture.

## Recorded lifecycle optimization comparison

Same host, toolchain, corpus, and three-interleaved-trial methodology as the previous
section. Append-only refresh reuses immutable data and lazily rescores queried terms;
format-2 durable snapshots restore lexical/numeric/HNSW structures. Spatial fields
still use source rebuilds.

| Workload | Go mean | Go p95 / p99 | Lucene mean | Lucene p95 / p99 |
|---|---:|---:|---:|---:|
| Concurrent writer add+refresh | 462.5 µs | 1,244.5 / 1,398.9 µs | **309.0 µs** | 797.2 / 1,740.4 µs |
| Durable add+refresh | **0.306 ms** | 0.862 / 1.025 ms | 3.379 ms | 7.413 / 8.464 ms |
| Durable cold open | **12.427 ms** | single shot | 16.176 ms | single shot |
| Durable add+commit | 30.895 ms | 32.989 / 33.124 ms | **18.165 ms** | 25.081 / 26.595 ms |
| Exact vector, recall 1.0 | **99.033 µs** | 104.375 / 112.417 µs | 139.675 µs | 150.528 / 166.400 µs |

Concurrent Go refresh was 6.410 ms before this pass; cold open was 200.054 ms.
Focused sequential refresh fell from 4.63 ms/22 MiB to 0.40 ms/4.66 MiB. Focused
commit allocations fell from 49.7 MiB/50,900 objects to 13.9 MiB/20,200 objects.
Commit remains a measured loss and full-snapshot design cost. Post-construction
query-workload RSS was 120.516 MiB Go and 153.828 MiB Lucene; whole-process peaks
were 121.062 and 851.016 MiB. These process samples are not serialized index sizes.

The pinned NFCorpus run oracle-checked all 323 judged queries: nDCG@10 0.3081,
MRR 0.5187, recall@10 0.1491, recall@100 0.2369, indexing 0.130 seconds, and
engine-only query latency 34.8 microseconds. This is one small public corpus, not a
broad relevance claim. `relevance.json` contains the pinned source/digest. Exact
vector rows are matched recall 1.0; approximate vector rows elsewhere remain unequal-
recall curve points.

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

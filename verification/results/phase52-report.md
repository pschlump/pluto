# Phase 52 verification report

Scope: `analysis` and `search`, the new packages introduced by the Lucene M6
merge. Phase 44 (`vector_search`) and Phase 50 (`hnsw`) were re-verified first
because their production sources changed in the same merge.

## Proofs and checks

- `verification/dafny/analysis_search.dfy` verifies 22 declarations. It proves
  token position advance and retained-stopword gaps, Boolean required/excluded
  acceptance, stable hit-order laws, bounded top-k, committed-only recovery,
  complete-frame progress and cursor-generation compatibility.
- `verification/gobra/analysis_search/analysis_search.gobra` independently
  checks token, stable-order, recovery and frame arithmetic.
- The Dafny differential test compares token positions, Boolean acceptance,
  stable results and committed operation visibility with real pipelines and a
  durable writer. Package-internal and external regressions cover Unicode byte
  offsets, shingle/ngram/synonym behavior, immutable old snapshots, stale
  offset/key cursors, stored-vector ownership and exact filtered-vector oracles.
- Existing analysis standard vectors and Porter tests, search Boolean/phrase and
  concurrent-query suites, writer refresh/commit/isolation suites, and snapshot,
  corruption and partial-WAL tests all run with the new coverage.
- Fifteen exact-source mutations cover filter ownership, accumulated gaps,
  structured-filter adjacency and offsets, synonym positions, pure-negative
  queries, stable ties, three-term phrases, stored copies, both cursor kinds,
  WAL checksums/commit bounds/trailing frames and filtered-vector membership.
  All 15 were killed. Mutants run package suites under the race detector.

## Integration defect corrected

The merged search race suite exposed `hnsw: snapshot degree exceeds graph cap`
when restoring an index configured with zero-value `M`. `hnsw.Restore` normalized
the configuration in `New` but validated links with the raw configuration. It
now uses the normalized cap consistently for degree validation and memory
accounting. A package regression and a twenty-sixth Phase 50 mutation pin this
behavior; both pass.

## Claim boundary

The proofs concern the listed arithmetic and protocol laws, not every concrete
Go statement. UTF-8 tokenization, Porter stemming, BM25 scoring, HNSW approximate
recall, filesystem rename/sync behavior, CRC32 and Go runtime/scheduler behavior
are exercised in real Go. WAL recovery claims cover committed visibility,
complete-frame bounds and rejection of corrupt complete frames; an incomplete
trailing frame is intentionally ignored as a torn write.

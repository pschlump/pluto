# Phase 31 — LZ4 and bzip2

- Branch: `verify/phase-31-lz4-and-bzip2`
- Packages: `lz4`, `bzip2`
- Production behavior changes: none

## Evidence

- `verification/dafny/lz4_bzip2.dfy`: 34 verified units, 0 errors.
- `verification/dafny/phase31_driver.dfy`: 4 verified units, 0 errors.
- `verification/dafny/phase31_diff_test.go`: 2,000 bijective zero-run cases and 100 randomized BWT/overlap-copy cases passed.
- `verification/phase31_regression_test.go`: LZ4 whole/streaming round trips, checksum and truncation handling, zero and maximum 65,535-byte offsets; bzip2 deterministic/random corpora, levels 1/5/9, standard-library interoperability, and streaming writes passed.
- `verification/phase31_mutations.py`: 31/31 exact-source mutations killed.
- SHA-256 manifests pin all nine production source files.

The Dafny model proves valid-offset overlap copying, RLE1's 259-byte chunk limit, bijective RUNA/RUNB expansion, move-to-front inversion, and bounded inverse-BWT traversal. Complete framing, checksums, streaming state, and hostile inputs are pinned by real-Go tests. Equivalent mutation candidates were replaced with observable boundary defects, including an invalid 260-byte RLE1 chunk and rejection of valid two-table bzip2 streams.

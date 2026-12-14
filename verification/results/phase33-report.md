# Phase 33 — Zstandard

Status: verified on 2026-12-13.

## Scope

`zstd`: RFC 8878 frame descriptors and window arithmetic, block headers, offset/repeat semantics, normalized counts, Huffman table construction, streaming and concatenated frames, and malformed inputs.

## Evidence

- `verification/dafny/zstd.dfy`: 23 verified declarations, zero errors.
- `verification/dafny/phase33_driver.dfy`: verified executable model.
- Differential test: 256 frame windows, 40 block headers, and 996 offset values compared with independent arithmetic.
- Real-Go tests: deterministic random and structured round trips, streaming, concatenation, every truncation, reserved descriptors, direct frame-window/offset checks, and invalid Huffman weights.
- `python3 verification/phase33_mutations.py`: 6/6 mutants killed; production sources restored.
- SHA-256 manifest and package Formal Verification section added.

## Bounds and assumptions

The model proves arithmetic, round-trip, positivity, normalized-total, and Huffman-weight validity properties. Executable differentials and the existing system-zstd golden suite bind these rules to the implementation. Dictionary-compressed frames remain outside the package API and are rejected.

## Checklist

- [x] manifests
- [x] Dafny model and executable differential
- [x] regression, streaming, golden, and hostile-input tests
- [x] mutation testing
- [x] documentation and roadmap

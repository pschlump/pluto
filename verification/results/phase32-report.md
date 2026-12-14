# Phase 32 — LZMA and XZ

Status: verified on 2026-12-13.

## Scope

`lzma`, `xz`, and `internal/lzmacore`, including LZMA properties, range normalization, VLI limits, LZMA2 unpacked sizes and end markers, XZ check validation, concatenated streams, and hostile/truncated inputs.

## Evidence

- `verification/dafny/lzma_xz.dfy`: 12 verified declarations, zero errors.
- `verification/dafny/phase32_driver.dfy`: 4 verified declarations, zero errors.
- `go test -count=1 ./verification/dafny`: differential comparisons against `internal/lzmacore` and independent integer arithmetic for distance slots, properties, VLI, and LZMA2 framing.
- `go test -count=1 ./verification`: LZMA/XZ round trips, buffered and streaming APIs, concatenation, termination, and all truncations passed.
- `python3 verification/phase32_mutations.py`: 8/8 mutants killed; every source restored.
- SHA-256 manifests and Formal Verification sections added for all three packages.

## Production defect fixed

`internal/lzmacore/core.go:Normalize` read only the already-buffered byte slice and bypassed `Next`, so a streaming range decoder could starve even when its source had more bytes. Normalization now uses `Next`, preserving refill and truncation accounting. The regression covers byte-at-a-time reads, including the valid empty stream.

## Bounds and assumptions

The Dafny model proves the specified arithmetic and validity properties. Differential and regression tests pin those properties to the Go implementation; they do not constitute a memory-safe proof of the complete codec. Decoded output remains subject to the package's 1 GiB limit.

## Checklist

- [x] make manifests / manifest validation
- [x] Dafny and real-Go differential evidence
- [x] regression and hostile-input tests
- [x] mutation testing
- [x] package documentation and roadmap

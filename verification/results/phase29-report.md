# Phase 29 — classic codecs

## Scope

`run_length`, `huffman`, `lzw`, and `compress_z`.

## Evidence

- `verification/dafny/codecs.dfy`: 24 verified units, zero errors. The model proves the full-tree `2*leaves-1` node identity and 511-node cap, run-length expansion lengths, bounded bit conversion, encoder/decoder widening lockstep, and CLEAR reset behavior.
- `verification/dafny/phase29_driver.dfy`: four verified units, zero errors. Its executable model was differentially checked against production run decoding and LZW width transitions over 200 deterministic run-count trials and boundary code values.
- Direct-source go2lean wrappers: `run_length_int`, `huffman_int`, `lzw_int`, and `compress_z_int`. All compile/properties/hunt routes completed without a counterexample. Run length checked 2,000 random plus 25,260 exhaustive trials; Huffman checked 2,000 random trials with exhaustive budgeting; LZW checked about 90 random trials under its fuel/time budget; compress-z checked 2,000 random trials (1,974 specs checked, 26 out of fuel). Generated mutation sensitivity was 4/12, 4/12, 4/12, and 4/16 respectively. Heap callbacks and streaming `io.Reader` refill remain partial/havoc areas; whole-buffer codec routes and wrapper control flow compiled completely.
- `verification/phase29_regression_test.go`: deterministic round trips, run polarity and long-run splitting, Huffman tie order/511-node cap/truncation, LZW KwKwK and width boundaries through a 500,000-byte 16-bit corpus, compress-z widths 9–16, CLEAR streams, streaming equivalence, and malformed/truncated inputs.
- `verification/phase29_mutations.py`: 39 exact-source one-at-a-time mutations, all killed after adding the 16-bit encoded-length fixture that distinguishes a consistent 15-bit encoder/decoder cap from the specified 16-bit format.

## Result

The phase gate passes with production source restored byte-for-byte. SHA-256 manifests pin the covered production files and state the bounded-search limits. No production defect was found in this phase.

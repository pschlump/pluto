# Phase 34 — PPMd-H and PPMd-I

Status: verified on 2026-12-13.

## Scope

`ppmd` and `ppmd8`: context/property packing, range coder, SEE updates, exact output size, restoration, hostile/truncated inputs, and existing 7-Zip byte-parity goldens.

## Evidence

- `verification/dafny/ppmd.dfy`: property encode/decode round trip and range-coder invariants.
- Differential test: all 7,680 valid `(order, memory, restore)` property triples.
- Real-Go tests: random and structured round trips for both variants, both restore modes, invalid properties, wrong output size for variant I, and truncations; existing external 7-Zip goldens.
- `python3 verification/phase34_mutations.py`: 5/5 mutants killed; production sources restored.
- SHA-256 manifests and Formal Verification sections added.

## Production fix

`ppmd8.ParseProps` previously accepted restore method 2 although `Props.ParseProps` rejected it. Both now accept only methods 0 and 1, matching the documented API.

## Bounds and assumptions

Variant H has a caller-specified output count and no end marker; variant I additionally proves termination and output-size behavior through end-marker regression tests. Complex context-state transitions are bounded by byte-identical 7-Zip goldens and mutation coverage rather than a full PPM state-machine formalization.

## Checklist

- [x] manifests
- [x] Dafny model and executable differential
- [x] regression, golden, and hostile-input tests
- [x] mutation testing
- [x] documentation and roadmap

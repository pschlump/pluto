# Phase 60: buddy allocation

## Deductive and bounded models

- `verification/dafny/buddy_allocator.dfy`: 20 verified obligations, 0 errors. The model proves power-of-two descent, split/coalesce byte coverage and geometry, allocation partitioning, and disjoint allocation leftovers. Split alignment is checked separately by the real-Go model and bounded protocols.
- `verification/specs/buddy_allocator_protocol.tla`: TLC checked the eight-byte/six-operation model with no errors: 549 generated states, 232 distinct states, maximum depth 7. Invariants cover power-of-two sizes, alignment, bounds, disjointness, allocation uniqueness, and exact free-plus-allocated byte conservation.
- `verification/gobra/buddy_allocator/buddy_allocator.gobra`: Gobra found 0 errors for a bounded four-block direct-source model, including ownership, bounds, allocation, free, and storage/block separation.

## Real Go evidence

- `verification/phase60_regression_test.go` compares 100 seeded allocators over 250 operations each with an independent exact-offset buddy model. It checks allocation sizes, power-of-two rounding, alignment, non-overlap, statistics, out-of-memory atomicity, invalid/double frees, and complete coalescing after alternating free orders.
- Race-enabled Phase 60 regressions passed.
- `verification/phase60_mutations.py`: 12/12 exact-source mutants killed.

## Scope

Dafny verifies recursive sequence geometry rather than the production maps and slices. TLC uses eight bytes and six operations; Gobra uses four unit blocks. The independent real-Go model exercises the production allocator directly.

# Phase 58 verification report

## Scope

Minimax/alpha-beta game search, apply/undo cancellation, and circle-method round-robin scheduling.

## Dafny

`verification/dafny/game_search.dfy` verifies **15 obligations with 0 errors** for minimax negation, alpha-beta equivalence under explicit bounds/separation assumptions, and finite search. `verification/dafny/round_robin.dfy` verifies **24 obligations with 0 errors** for rotations, rounds, exact counts, and unique unordered pairs.

## TLA+

`verification/specs/game_search_protocol.tla` models bounded apply/undo, depth, completion, and cancellation. TLC completed with **14,000 generated states, 5,614 distinct states, and depth 5**, with no errors.

## Gobra

`verification/gobra/game_search/game_search.gobra` verifies with **0 errors**. The bounded direct-source model proves history ownership, apply/undo position restoration, bounded depth, and cancellation preserving state.

## Real Go and mutation evidence

`go test -race -run Phase58 -count=1 .` passes. Tests compare minimax and alpha-beta with an independent negamax implementation over random games, check outcomes and cancellation, and exercise round-robin orders, exact pair counts, and uniqueness.

`python3 phase58_mutations.py` kills **13/13** exact one-at-a-time source mutants.

## Scope limits

Alpha-beta equivalence uses the stated bounds and score-separation assumptions. TLC and Gobra use bounded models; real-Go differential tests exercise the production APIs directly.

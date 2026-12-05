# astar notes

`astar.Search` is function-based A* over generic comparable nodes with lazy
`iter.Seq` neighbors. It returns start-inclusive path nodes, exact cost, and
neighbor-expansion count; equal-f entries prefer larger g, then discovery order.
Nil heuristic is
zero (Dijkstra with early goal exit). Invalid/non-finite/negative edges,
invalid heuristics, overflow, and nil neighbor functions return sentinel-wrapped
errors; unreachable goals return found=false without error. Cheaper discoveries
reopen nodes, so admissible inconsistent heuristics remain optimal. `Manhattan`
supports `GridPoint`; `ValueGraphNeighbors` adapts live
`generic_graph.ValueGraph[N,float64]`. Search is stateless and has no `_ts` twin.
Random differential tests compare against `dijkstra`; a pinned inconsistent-
heuristic case forces reopening.

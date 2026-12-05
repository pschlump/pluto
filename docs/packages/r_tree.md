# r_tree notes

Dynamic generic 2-D R-tree over g_lib.RectHV with natural/custom equality,
duplicates, exact-entry deletion, and insertion-ordered snapshot All/Overlaps.
Finite ordered bounds only. Quadratic splits target 6..16 children; underflow
reinserts entries and root condensation preserves balance, with documented O(n)
deletion/query worst cases. Structural tests check bounds and common leaf depth;
random queries use a linear oracle. `r_tree_ts` is the mutex twin.

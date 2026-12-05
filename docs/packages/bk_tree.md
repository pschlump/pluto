# bk_tree notes

Generic integer-metric BK-tree with duplicate-by-distance-zero insertion,
insertion metadata, distance/insertion-ordered radius search snapshots, and
insertion-order All. Metric laws are mandatory and negative distances panic.
Worst cases remain O(n). Mutable without internal synchronization. Random Unicode
queries use edit_distance.Runes and a brute-force oracle; benchmarks compare a
linear scan.

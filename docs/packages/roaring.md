# roaring notes

`roaring.Bitmap` is a mutable compressed uint32 set with sorted high-16-bit
chunks, array containers through 4096 members, and 1024-word bitsets above the
threshold. Both mutation and algebra normalize representations. Operations:
add/remove/contains, O(1) cardinality, ordered snapshot `All`/`ToSlice`, inclusive
rank, zero-based select, min/max, intersection/union/difference/xor, equality,
deep clone, and immutable deep `Frozen` snapshots with `Thaw`. Zero values are
usable; nil reads are empty and nil mutation panics. This is not the existing
raw-buffer `bitmap` API. `roaring_ts` is the mutex twin. Run containers and the
portable Roaring wire format are intentionally deferred. Deterministic model
tests cover random mutation/algebra, boundaries, aliasing, and uint32 extremes;
benchmarks compare map and raw-bitmap baselines.

# roaring_ts notes

`roaring_ts.Bitmap` is the `sync.RWMutex` twin of `roaring.Bitmap`, with usable
zero value and the same mutable/read API. Iterators/slices/clones/frozen values
are snapshots. Algebra clones operands separately rather than holding two locks,
so self and opposite-way operations avoid lock-order deadlocks; operands may be
observed at different instants. `Lock`/`Unlock` plus NlAdd/NlRemove/NlContains/
NlCardinality support caller-managed compounds. Immutable snapshots are
`roaring.Frozen`. The race test runs concurrent duplicate adds, membership,
rank, and iterator snapshot creation.

# count_min notes

Generic unsigned Count-Min sketch using stable Murmur3-128 double hashing and
caller funnels. Configurable epsilon/delta dimensions, upper-biased estimates,
exact total count, atomic overflow-safe additions and compatible merges, and
clear. No aging, four-bit cap, synchronization, or codec. Tests check exact
counts, probabilistic error bounds, shape errors, overflow atomicity, and merge.

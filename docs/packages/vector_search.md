# vector_search notes

Exact stable brute-force k-NN over generic IDs and float64 vectors, with checked
Euclidean, cosine, and monotone nonnegative dot-product Distance functions.
Dot product uses `1/(1+dot)` for nonnegative dot and `1-dot` for negative dot,
accepts zero vectors, and rejects overflow. Dimension, non-finite input/distance,
zero-cosine, and nil-function errors are explicit. Euclidean and cosine norms use a
four-accumulator sum-of-squares path with scaled overflow/underflow fallback rather
than a square root per dimension. HNSW default Euclidean search shares the accumulation
order and avoids redundant finite checks on previously validated vectors. O(nd+n log n) time and O(n) space. It is the small-scale exact option and HNSW recall oracle, not an
approximate index or vector database. ProductQuantizer provides deterministic
Lloyd-trained equal-width subvector codebooks with 2..256 centers, one-byte codes,
Encode/Decode, and asymmetric distance. Invalid/non-finite input and malformed codes
return errors.

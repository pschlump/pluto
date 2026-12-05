# vector_search notes

Exact stable brute-force k-NN over generic IDs and float64 vectors, with checked
Euclidean and cosine Distance functions. Dimension, non-finite input/distance,
zero-cosine, and nil-function errors are explicit. O(nd+n log n) time and O(n)
space. It is the small-scale exact option and HNSW recall oracle, not an
approximate index or vector database.

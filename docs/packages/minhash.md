# minhash notes

Deterministic seeded MinHash Builder -> immutable Signature flow, stable
Murmur3-128 element hashes and splitmix coefficients, defensive Values, explicit
empty similarity, and compatibility-checked Jaccard estimates. Banded mutable LSH
supports add/replace/get/remove and stable-order candidates. Candidates require
verification; false candidates and false negatives are documented. Tests measure
estimate error over exact seeded families and high-overlap candidate recall.

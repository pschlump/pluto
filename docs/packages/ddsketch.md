# ddsketch notes

Sparse signed DDSketch with exact zero count and nearest-rank quantiles over
logarithmic bucket representatives. Configured alpha is the nonzero relative
error bound. NaN/infinity and invalid q are rejected; compatible merges precheck
all counter overflow. Tests use exact nearest-rank and stats Type-7 oracles,
signed/zero data, and merge equivalence. No internal locking or twin.

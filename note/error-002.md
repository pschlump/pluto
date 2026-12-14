 The new Phase 32 regression found a real streaming bug: range normalization bypassed the pull-based input refill, so readers returning short chunks could be treated as exhausted. I’ll route normalization through the existing refill-aware byte reader and rerun the codec suite.


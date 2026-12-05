# cuckoo_filter notes

Generic four-slot partial-key cuckoo filter using stable Murmur3-128, bounded
500-kick insertion, eight-duplicate bound, and reverse-swap rollback on failure.
Delete only successfully inserted keys; Delete true reports fingerprint removal,
not original-key proof. Count includes duplicates. No iteration/merge/codec.
`cuckoo_filter_ts` supplies locking and Nl compounds. Tests measure false-positive
rates and legal-operation false negatives, force fullness, and check rollback.

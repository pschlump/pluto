# cuckoo_filter_ts notes

RWMutex wrapper preserving cuckoo_filter semantics and metadata. Supports
concurrent reads, synchronized writes, clear, and Lock/Nl compounds. Race tests
run duplicate insertion and membership from multiple goroutines followed by
compound deletion and clear.

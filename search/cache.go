/*
Copyright (C) Philip Schlump, 2012-2026.

BSD 3 Clause Licensed.
*/

package search

import (
	"fmt"
	"slices"
	"sync"
)

type queryCacheKey struct {
	generation uint64
	query      string
	k          int
}

type queryCacheEntry[ID comparable] struct {
	key          queryCacheKey
	hits         []Hit[ID]
	older, newer *queryCacheEntry[ID]
}

// QueryCache is a thread-safe typed LRU for immutable search results. Entries are
// scoped by index generation, query, and k. A nonpositive capacity selects 128.
type QueryCache[ID comparable] struct {
	mu       sync.Mutex
	entries  map[queryCacheKey]*queryCacheEntry[ID]
	newest   *queryCacheEntry[ID]
	oldest   *queryCacheEntry[ID]
	capacity int
	hits     uint64
	misses   uint64
}

// NewQueryCache constructs a query cache. A nonpositive capacity selects 128.
func NewQueryCache[ID comparable](capacity int) *QueryCache[ID] {
	if capacity <= 0 {
		capacity = 128
	}
	return &QueryCache[ID]{capacity: capacity}
}

// QueryCacheStats reports hit/miss and current entry counts.
type QueryCacheStats struct {
	Hits    uint64
	Misses  uint64
	Entries int
}

// Stats returns cache counters.
func (c *QueryCache[ID]) Stats() QueryCacheStats {
	if c == nil {
		return QueryCacheStats{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return QueryCacheStats{Hits: c.hits, Misses: c.misses, Entries: len(c.entries)}
}

// Invalidate removes every cached query and generation.
func (c *QueryCache[ID]) Invalidate() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = nil
	c.newest, c.oldest = nil, nil
}

// InvalidateQuery removes query for every index generation and k.
func (c *QueryCache[ID]) InvalidateQuery(query Query) {
	if c == nil {
		return
	}
	text := fmt.Sprintf("%#v", query)
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.entries {
		if key.query == text {
			c.remove(entry)
			delete(c.entries, key)
		}
	}
}

func (c *QueryCache[ID]) remove(entry *queryCacheEntry[ID]) {
	if entry.newer != nil {
		entry.newer.older = entry.older
	} else {
		c.newest = entry.older
	}
	if entry.older != nil {
		entry.older.newer = entry.newer
	} else {
		c.oldest = entry.newer
	}
	entry.newer, entry.older = nil, nil
}

func (c *QueryCache[ID]) moveFront(entry *queryCacheEntry[ID]) {
	if c.newest == entry {
		return
	}
	c.remove(entry)
	c.linkFront(entry)
}

func (c *QueryCache[ID]) linkFront(entry *queryCacheEntry[ID]) {
	entry.older = c.newest
	if c.newest != nil {
		c.newest.newer = entry
	}
	c.newest = entry
	if c.oldest == nil {
		c.oldest = entry
	}
}

func (c *QueryCache[ID]) get(key queryCacheKey) ([]Hit[ID], bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := c.entries[key]
	if entry == nil {
		return nil, false
	}
	c.moveFront(entry)
	return slices.Clone(entry.hits), true
}

func (c *QueryCache[ID]) add(key queryCacheKey, hits []Hit[ID]) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.capacity <= 0 {
		c.capacity = 128
	}
	if c.entries == nil {
		c.entries = make(map[queryCacheKey]*queryCacheEntry[ID])
	}
	if entry := c.entries[key]; entry != nil {
		entry.hits = slices.Clone(hits)
		c.moveFront(entry)
		return
	}
	entry := &queryCacheEntry[ID]{key: key, hits: slices.Clone(hits)}
	c.entries[key] = entry
	c.linkFront(entry)
	for len(c.entries) > c.capacity {
		oldest := c.oldest
		delete(c.entries, oldest.key)
		c.remove(oldest)
	}
}

// SearchCached returns cached or newly computed hits. Returned slices are copies
// and safe for caller mutation. Cache hits and misses are counted.
func (i *Index[ID]) SearchCached(cache *QueryCache[ID], query Query, k int) ([]Hit[ID], error) {
	if cache == nil {
		return nil, fmt.Errorf("%w: nil query cache", ErrInvalidConfig)
	}
	generation := uint64(0)
	if i != nil {
		generation = i.generation
	}
	key := queryCacheKey{generation: generation, query: fmt.Sprintf("%#v", query), k: k}
	if hits, found := cache.get(key); found {
		cache.mu.Lock()
		cache.hits++
		cache.mu.Unlock()
		return hits, nil
	}
	cache.mu.Lock()
	cache.misses++
	cache.mu.Unlock()
	hits, err := i.Search(query, k)
	if err != nil {
		return nil, err
	}
	cache.add(key, hits)
	return hits, nil
}

// SearchCached executes against the current immutable snapshot.
func (s *Searcher[ID]) SearchCached(cache *QueryCache[ID], query Query, k int) ([]Hit[ID], error) {
	return s.Index().SearchCached(cache, query, k)
}

// Package sharded provides a concurrent map that spreads its keys over 256
// shards, each with its own mutex, to cut lock contention.
//
// Each call is safe on its own. A Get followed by a Set is two calls, between
// which another goroutine may change the key.
package sharded

import "sync"

const (
	// numShards is the number of independent map+lock partitions.
	// It must be a power of two so the shard index is a cheap bitmask
	// (h & (numShards-1)) of the key hash.
	numShards = 1 << 8
	// cacheLineSize is used for padding. 64 bytes is a common CPU cache line size;
	// the exact value is not critical.
	cacheLineSize = 64
)

// HashFunc returns a 64-bit hash of a key, always the same for the same key.
// It should be fast and spread the keys well over its low 8 bits, which alone
// pick the shard. NewStringMap uses FNV-1a.
type HashFunc[K comparable] func(K) uint64

// Map is a sharded concurrent map. It partitions the key space across
// multiple independent maps, each protected by its own mutex.
//
// Keys are routed to a shard via hashing. This design scales well with
// core count and provides high throughput under uniform access patterns.
// Skewed (Zipfian) workloads can cause imbalance as hot keys collide on
// fewer shards.
//
// Create one with NewMap or NewStringMap: the zero Map panics when used.
type Map[K comparable, V any] struct {
	shards [numShards]*shard[K, V]
	hash   HashFunc[K]
}

// shard holds one partition of the map.
type shard[K comparable, V any] struct {
	m  map[K]V
	mu sync.Mutex
	// pad keeps each shard's mutex on its own cache line to avoid
	// false sharing with neighboring shards.
	_ [cacheLineSize]byte
}

// NewMap creates a new sharded map using the provided hash function.
func NewMap[K comparable, V any](hf HashFunc[K]) *Map[K, V] {
	s := &Map[K, V]{hash: hf}
	for i := range s.shards {
		s.shards[i] = &shard[K, V]{m: map[K]V{}}
	}

	return s
}

// NewStringMap creates a sharded map specialized for string keys
// using an inlined FNV-1a hash.
func NewStringMap[V any]() *Map[string, V] {
	return NewMap[string, V](fnv1a)
}

// fnv1a is an inlined FNV-1a hash optimized for string keys.
// It avoids allocations compared to hash/fnv.
func fnv1a(s string) uint64 {
	const (
		offset uint64 = 14695981039346656037
		prime  uint64 = 1099511628211
	)

	h := offset
	for i := range len(s) {
		h ^= uint64(s[i])
		h *= prime
	}

	return h
}

// shardFor returns the shard responsible for the given key.
func (m *Map[K, V]) shardFor(key K) *shard[K, V] {
	return m.shards[m.hash(key)&(numShards-1)]
}

// Get returns the value for a key and whether it exists.
func (m *Map[K, V]) Get(key K) (V, bool) {
	p := m.shardFor(key)
	p.mu.Lock()
	v, ok := p.m[key]
	p.mu.Unlock() // explicit, not defer (+8% here, see article)

	return v, ok
}

// Set stores or overwrites a key-value pair.
func (m *Map[K, V]) Set(key K, value V) {
	p := m.shardFor(key)
	p.mu.Lock()
	p.m[key] = value
	p.mu.Unlock()
}

// Delete removes a key if it exists.
func (m *Map[K, _]) Delete(key K) {
	sh := m.shardFor(key)
	sh.mu.Lock()
	delete(sh.m, key)
	sh.mu.Unlock()
}

// Len returns the total number of items in the map.
// It takes every shard's lock, one after the other, so it is relatively
// expensive, and counts no single moment while others write.
func (m *Map[_, _]) Len() int {
	n := 0
	for _, sh := range m.shards {
		sh.mu.Lock()
		n += len(sh.m)
		sh.mu.Unlock()
	}

	return n
}

// Range calls yield for each key-value pair, in no particular order, until it
// returns false. Use it as an iterator: for k, v := range m.Range.
//
// It holds the lock of the shard it is in while yield runs, so yield must not
// use the map: that can deadlock. Collect the keys first to change them.
func (m *Map[K, V]) Range(yield func(K, V) bool) {
	for _, sh := range m.shards {
		if !sh.each(yield) {
			return
		}
	}
}

// each calls yield for each pair of the shard and reports whether to go on.
func (sh *shard[K, V]) each(yield func(K, V) bool) bool {
	sh.mu.Lock()
	defer sh.mu.Unlock() // yield may panic

	for k, v := range sh.m {
		if !yield(k, v) {
			return false
		}
	}

	return true
}

// Clear removes all entries from the map, one shard after the other.
func (m *Map[K, V]) Clear() {
	for _, sh := range m.shards {
		sh.mu.Lock()
		clear(sh.m)
		sh.mu.Unlock()
	}
}

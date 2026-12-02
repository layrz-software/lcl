package lcl

import (
	"container/list"
	"hash/maphash"
	"sync"

	"github.com/layrz-software/lcl/internal/evalctx"
)

const (
	// DefaultCacheSize is the capacity of the cache behind [Compile]: the
	// number of distinct (source, options) pairs it keeps, successes and
	// failures together.
	DefaultCacheSize = 1024

	// maxShards bounds how many independently locked LRU lists a cache uses.
	maxShards = 16
	// minShardSize is the smallest per-shard capacity worth sharding for;
	// smaller caches use a single shard and therefore a strict LRU order.
	minShardSize = 64
)

// defaultCache backs [Compile]. It is the only mutable package-level state.
var defaultCache = NewCache(DefaultCacheSize)

// DefaultCache returns the cache used by [Compile], so a service can inspect
// ([Cache.Len]) or clear ([Cache.Purge]) it.
func DefaultCache() *Cache { return defaultCache }

// cacheKey identifies a compilation: the formula source and every option that
// changes the compiled program.
type cacheKey struct {
	src      string
	maxSteps uint64
	compat   evalctx.Compat
}

// cacheEntry is one cached outcome of a compilation: either a program or the
// compile error the source produced (negative caching).
type cacheEntry struct {
	key  cacheKey
	prog *Program
	err  error
}

// cacheShard is one independently locked LRU list.
type cacheShard struct {
	mu    sync.Mutex
	items map[cacheKey]*list.Element
	order *list.List // front is the most recently used
	max   int
}

// Cache is a bounded, concurrency-safe LRU cache of compiled formulas.
//
// A *Program is immutable and safe for concurrent use, so a cached program
// can be shared by every goroutine, and by every tenant of a multi-tenant
// service, without copying. Formulas that fail to compile are cached too: the
// same *[CompileError] is returned each time, so callers must treat it as
// read-only.
//
// Memory: measured on amd64, a cached program retains about 1.2 KiB for a
// short formula such as SUM(GET_SENSOR("a", 0), 1) and about 1.8 KiB for a
// 230-character nested one, plus the formula text kept as the key and about
// 150 bytes of bookkeeping per entry; the default capacity of 1024 therefore
// stays in the low megabytes. Programs that use REGEX or UNIX_TO_STR also hold
// small bounded regex and time zone caches of their own. Size the cache for
// the number of distinct formulas you expect.
//
// For capacities of 1024 and above the cache splits into up to 16 shards to
// avoid a global lock, so eviction is then per-shard least recently used
// rather than strictly global; smaller caches are strict LRU.
type Cache struct {
	shards []*cacheShard
	seed   maphash.Seed
}

// NewCache returns an empty cache that holds at most capacity entries
// (minimum 1).
func NewCache(capacity int) *Cache {
	capacity = max(capacity, 1)
	n := min(maxShards, max(1, capacity/minShardSize))
	c := &Cache{shards: make([]*cacheShard, n), seed: maphash.MakeSeed()}
	for i := range c.shards {
		per := capacity / n
		if i < capacity%n {
			per++
		}
		c.shards[i] = &cacheShard{items: make(map[cacheKey]*list.Element), order: list.New(), max: per}
	}
	return c
}

// Compile is [Compile] through this cache: it returns the cached program (or
// compile error) for src and the options, compiling and storing it on a miss.
// With [WithoutCache] it compiles directly and leaves the cache untouched.
func (c *Cache) Compile(src string, opts ...CompileOption) (*Program, error) {
	cfg := newConfig(opts)
	if cfg.noCache {
		return compileUncached(src, cfg)
	}
	key := cacheKey{src: src, maxSteps: cfg.maxSteps, compat: cfg.compat}
	sh := c.shardFor(key)
	if e, ok := sh.get(key); ok {
		return e.prog, e.err
	}
	prog, err := compileUncached(src, cfg)
	sh.put(&cacheEntry{key: key, prog: prog, err: err})
	return prog, err
}

// Len returns the number of cached entries.
func (c *Cache) Len() int {
	n := 0
	for _, sh := range c.shards {
		sh.mu.Lock()
		n += sh.order.Len()
		sh.mu.Unlock()
	}
	return n
}

// Purge removes every entry. Programs already handed out stay valid.
func (c *Cache) Purge() {
	for _, sh := range c.shards {
		sh.mu.Lock()
		clear(sh.items)
		sh.order.Init()
		sh.mu.Unlock()
	}
}

// shardFor picks the shard that owns key.
func (c *Cache) shardFor(key cacheKey) *cacheShard {
	if len(c.shards) == 1 {
		return c.shards[0]
	}
	h := maphash.String(c.seed, key.src) ^ key.maxSteps
	return c.shards[h%uint64(len(c.shards))]
}

// get returns the entry for key and marks it most recently used.
func (s *cacheShard) get(key cacheKey) (*cacheEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	el, ok := s.items[key]
	if !ok {
		return nil, false
	}
	s.order.MoveToFront(el)
	return el.Value.(*cacheEntry), true
}

// put stores e as most recently used, evicting the least recently used
// entries beyond the shard capacity. A concurrent duplicate compile keeps the
// entry that landed first.
func (s *cacheShard) put(e *cacheEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if el, ok := s.items[e.key]; ok {
		s.order.MoveToFront(el)
		return
	}
	s.items[e.key] = s.order.PushFront(e)
	for s.order.Len() > s.max {
		oldest := s.order.Back()
		s.order.Remove(oldest)
		delete(s.items, oldest.Value.(*cacheEntry).key)
	}
}

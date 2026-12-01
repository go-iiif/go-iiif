package source

import (
	"crypto/sha256"
	"fmt"
	_ "log/slog"
	"sync"

	"github.com/dgraph-io/ristretto/v2"
)

// memory_cache is the process-wide cache backing all MemorySource instances. It is created lazily.
var memory_cache *ristretto.Cache[string, []byte]

// memory_cache_mu guards the lazy creation of memory_cache.
var memory_cache_mu sync.Mutex

// MemorySource implements Source for image data held in an in-process cache.
type MemorySource struct {
	Source
	key string
}

// NewMemorySource stores 'body' in the in-memory cache, keyed by its SHA-256 checksum,
// and returns a Source for it.
func NewMemorySource(body []byte) (Source, error) {

	sum := sha256.Sum256(body)
	key := fmt.Sprintf("%x", sum)

	return NewMemorySourceWithKey(key, body)
}

// NewMemorySourceWithKey stores 'body' in the in-memory cache under 'key' and returns a Source
// for it, creating the shared cache if necessary.
func NewMemorySourceWithKey(key string, body []byte) (Source, error) {

	memory_cache_mu.Lock()

	if memory_cache == nil {

		cache, err := ristretto.NewCache(&ristretto.Config[string, []byte]{
			NumCounters: 1e7,     // number of keys to track frequency of (10M).
			MaxCost:     1 << 30, // maximum cost of cache (1GB).
			BufferItems: 64,      // number of keys per Get buffer.
		})

		if err != nil {
			memory_cache_mu.Unlock()
			return nil, fmt.Errorf("Failed to create source memory cache, %w", err)
		}

		memory_cache = cache
	}

	cache := memory_cache
	memory_cache_mu.Unlock()

	// The cost is the size of the body so that MaxCost bounds memory use.
	if !cache.Set(key, body, int64(len(body))) {
		return nil, fmt.Errorf("Failed to store '%s' in source memory cache", key)
	}

	cache.Wait()

	bs := &MemorySource{
		key: key,
	}

	return bs, nil
}

// String returns a memory:// URI containing the cache key.
func (bs *MemorySource) String() string {
	return fmt.Sprintf("memory://%s", bs.key)
}

// Read returns the cached bytes stored under 'key', or an error if there are none.
func (bs *MemorySource) Read(key string) ([]byte, error) {

	memory_cache_mu.Lock()
	cache := memory_cache
	memory_cache_mu.Unlock()

	if cache == nil {
		return nil, fmt.Errorf("%s not found", key)
	}

	v, exists := cache.Get(key)

	if !exists {
		return nil, fmt.Errorf("%s not found", key)
	}

	return v, nil
}

// Close is a no-op; cached data is left in place.
func (bs *MemorySource) Close() error {
	return nil
}

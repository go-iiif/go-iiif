package cache

import (
	"context"
	"fmt"
)

// NullCache is a Cache that stores nothing: writes are discarded and reads always miss.
type NullCache struct {
	Cache
}

// NewNullCache returns a new NullCache. Both arguments are ignored.
func NewNullCache(ctx context.Context, uri string) (Cache, error) {
	c := NullCache{}
	return &c, nil
}

// String returns "null://".
func (c *NullCache) String() string {
	return "null://"
}

// Exists always returns false.
func (c *NullCache) Exists(rel_path string) bool {
	return false
}

// Get always returns a nil value and an error.
func (c *NullCache) Get(rel_path string) ([]byte, error) {
	return nil, fmt.Errorf("Null cache is null")
}

// Set discards 'body' and returns nil.
func (c *NullCache) Set(rel_path string, body []byte) error {

	return nil
}

// Unset does nothing and returns nil.
func (c *NullCache) Unset(rel_path string) error {
	return nil
}

// Close does nothing and returns nil.
func (c *NullCache) Close() error {
	return nil
}

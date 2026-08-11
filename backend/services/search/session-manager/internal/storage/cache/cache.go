package cache

import (
	"context"
	"sync"
	"time"
)

// TODO: migrate to Redis

type Cache struct {
	mu *sync.Mutex

	cache       map[string][]byte
	expirations map[string]time.Time
}

func NewCache() *Cache {
	return &Cache{
		mu:          &sync.Mutex{},
		cache:       make(map[string][]byte),
		expirations: make(map[string]time.Time),
	}
}

func (c *Cache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = value
	c.expirations[key] = time.Now().Add(ttl)

	return nil
}

func (c *Cache) Get(ctx context.Context, key string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	expiration, ok := c.expirations[key]
	if ok && time.Now().After(expiration) {
		delete(c.cache, key)
		delete(c.expirations, key)
		return nil, false, nil
	}

	value, ok := c.cache[key]
	return value, ok, nil
}

func (c *Cache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.cache, key)
	delete(c.expirations, key)

	return nil
}

func (c *Cache) Clear(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache = make(map[string][]byte)
	c.expirations = make(map[string]time.Time)

	return nil
}

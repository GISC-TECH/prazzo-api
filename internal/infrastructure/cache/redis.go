package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"prazzo-api/pkg/config"
	"prazzo-api/pkg/logger"

	"github.com/redis/go-redis/v9"
)

// RedisCache wraps a Redis client for caching operations
type RedisCache struct {
	client  *redis.Client
	enabled bool
}

// CacheStats holds cache statistics for monitoring
type CacheStats struct {
	Hits       int64 `json:"hits"`
	Misses     int64 `json:"misses"`
	Keys       int64 `json:"keys"`
	Memory     int64 `json:"memory_bytes"`
	HitRate    float64 `json:"hit_rate"`
}

var (
	// Global cache instance
	cache *RedisCache
	// Stats counters
	cacheHits   int64
	cacheMisses int64
)

// Connect establishes connection to Redis
func Connect(cfg config.RedisConfig) (*RedisCache, error) {
	if !cfg.Enabled {
		logger.Info("Redis cache is disabled")
		cache = &RedisCache{
			client:  nil,
			enabled: false,
		}
		return cache, nil
	}

	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		logger.Warnf("Failed to connect to Redis at %s: %v. Cache will be disabled.", addr, err)
		cache = &RedisCache{
			client:  nil,
			enabled: false,
		}
		return cache, nil
	}

	logger.Infof("Successfully connected to Redis at %s", addr)

	cache = &RedisCache{
		client:  client,
		enabled: true,
	}

	return cache, nil
}

// GetInstance returns the global cache instance
func GetInstance() *RedisCache {
	return cache
}

// IsEnabled returns whether the cache is enabled
func (c *RedisCache) IsEnabled() bool {
	return c != nil && c.enabled && c.client != nil
}

// Get retrieves a value from cache and unmarshals it into dest
func (c *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	if !c.IsEnabled() {
		return fmt.Errorf("cache is disabled")
	}

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			cacheMisses++
			return fmt.Errorf("key not found: %s", key)
		}
		cacheMisses++
		return fmt.Errorf("failed to get key %s: %w", key, err)
	}

	cacheHits++
	logger.Debugf("Cache HIT: %s", key)

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return fmt.Errorf("failed to unmarshal cached value: %w", err)
	}

	return nil
}

// Set stores a value in cache with the specified TTL
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if !c.IsEnabled() {
		return nil // Silently skip if cache is disabled
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	if err := c.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set key %s: %w", key, err)
	}

	logger.Debugf("Cache SET: %s (TTL: %v)", key, ttl)
	return nil
}

// Delete removes one or more keys from cache
func (c *RedisCache) Delete(ctx context.Context, keys ...string) error {
	if !c.IsEnabled() || len(keys) == 0 {
		return nil
	}

	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("failed to delete keys: %w", err)
	}

	logger.Debugf("Cache DELETE: %v", keys)
	return nil
}

// Invalidate removes all keys matching a pattern (e.g., "tasks:*")
func (c *RedisCache) Invalidate(ctx context.Context, pattern string) error {
	if !c.IsEnabled() {
		return nil
	}

	var cursor uint64
	var keysDeleted int64

	for {
		keys, nextCursor, err := c.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return fmt.Errorf("failed to scan keys with pattern %s: %w", pattern, err)
		}

		if len(keys) > 0 {
			if err := c.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("failed to delete keys: %w", err)
			}
			keysDeleted += int64(len(keys))
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	logger.Debugf("Cache INVALIDATE: pattern=%s, deleted=%d keys", pattern, keysDeleted)
	return nil
}

// InvalidateByTags invalidates all cache entries associated with given tags
func (c *RedisCache) InvalidateByTags(ctx context.Context, tags ...string) error {
	if !c.IsEnabled() || len(tags) == 0 {
		return nil
	}

	for _, tag := range tags {
		pattern := fmt.Sprintf("*:%s:*", tag)
		if err := c.Invalidate(ctx, pattern); err != nil {
			logger.Warnf("Failed to invalidate cache for tag %s: %v", tag, err)
		}
	}

	return nil
}

// GetStats returns cache statistics
func (c *RedisCache) GetStats(ctx context.Context) (*CacheStats, error) {
	if !c.IsEnabled() {
		return &CacheStats{}, nil
	}

	info, err := c.client.Info(ctx, "memory", "stats").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get redis info: %w", err)
	}

	dbSize, err := c.client.DBSize(ctx).Result()
	if err != nil {
		dbSize = 0
	}

	total := cacheHits + cacheMisses
	var hitRate float64
	if total > 0 {
		hitRate = float64(cacheHits) / float64(total) * 100
	}

	_ = info // Info contains memory usage details if needed

	return &CacheStats{
		Hits:    cacheHits,
		Misses:  cacheMisses,
		Keys:    dbSize,
		HitRate: hitRate,
	}, nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	if !c.IsEnabled() {
		return nil
	}

	if err := c.client.Close(); err != nil {
		return fmt.Errorf("failed to close Redis connection: %w", err)
	}

	logger.Info("Successfully disconnected from Redis")
	return nil
}

// Close closes the global cache instance
func Close() error {
	if cache != nil {
		return cache.Close()
	}
	return nil
}

// HealthCheck verifies the Redis connection is alive
func (c *RedisCache) HealthCheck(ctx context.Context) error {
	if !c.IsEnabled() {
		return nil // Not an error if disabled
	}

	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Redis health check failed: %w", err)
	}

	return nil
}

// HealthCheck performs health check on global cache instance
func HealthCheck() error {
	if cache == nil || !cache.IsEnabled() {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return cache.HealthCheck(ctx)
}

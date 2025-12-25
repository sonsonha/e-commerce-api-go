package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sonsonha/e-commerce-api-go/internal/config"
)

// Client is the Redis client instance
// Redis client is thread-safe and can be shared across multiple goroutines
var Client *redis.Client

// Connect initializes Redis client
func Connect(cfg *config.RedisConfig) error {
	Client = redis.NewClient(&redis.Options{
		Addr:     cfg.GetRedisAddr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		// Connection pool settings
		PoolSize:     10, // Number of connections in pool
		MinIdleConns: 5,  // Minimum number of idle connections
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return nil
}

// Close closes Redis connection
func Close() error {
	if Client != nil {
		return Client.Close()
	}
	return nil
}

// HealthCheck checks Redis connection
func HealthCheck(ctx context.Context) error {
	return Client.Ping(ctx).Err()
}

// CacheService provides methods to work with cache
// Uses interface for easy testing and mocking
type CacheService struct{}

func NewCacheService() *CacheService {
	return &CacheService{}
}

// Get retrieves value from cache by key
// Uses context to allow operation cancellation
func (s *CacheService) Get(ctx context.Context, key string) (string, error) {
	val, err := Client.Get(ctx, key).Result()
	if err == redis.Nil {
		// Key does not exist - this is not an error, just a cache miss
		return "", ErrCacheMiss
	}
	if err != nil {
		return "", fmt.Errorf("redis get error: %w", err)
	}
	return val, nil
}

// Set stores value in cache with TTL
// TTL (Time To Live) ensures cache automatically expires after a period
// This is important to ensure data doesn't become stale
func (s *CacheService) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return Client.Set(ctx, key, value, ttl).Err()
}

// Delete removes key from cache
func (s *CacheService) Delete(ctx context.Context, key string) error {
	return Client.Del(ctx, key).Err()
}

// SetNX sets value only if key does not exist (NX = Not eXists)
// Useful for distributed locking or ensuring idempotency
func (s *CacheService) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	return Client.SetNX(ctx, key, value, ttl).Result()
}

// Increment increases the value of key (for counters, rate limiting)
func (s *CacheService) Increment(ctx context.Context, key string) (int64, error) {
	return Client.Incr(ctx, key).Result()
}

// ZAdd adds member to Sorted Set with score
// Sorted Set is useful for leaderboards and rankings
// Score is used to sort members
func (s *CacheService) ZAdd(ctx context.Context, key string, score float64, member string) error {
	return Client.ZAdd(ctx, key, redis.Z{
		Score:  score,
		Member: member,
	}).Err()
}

// ZRange retrieves range of members from Sorted Set by rank
// Start and stop are indices (0-based), -1 means to the end
func (s *CacheService) ZRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return Client.ZRange(ctx, key, start, stop).Result()
}

// ZRevRange retrieves range of members from Sorted Set in reverse rank order (descending)
func (s *CacheService) ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return Client.ZRevRange(ctx, key, start, stop).Result()
}

// ZScore retrieves score of member in Sorted Set
func (s *CacheService) ZScore(ctx context.Context, key string, member string) (float64, error) {
	return Client.ZScore(ctx, key, member).Result()
}

// ErrCacheMiss is the error when key does not exist in cache
var ErrCacheMiss = fmt.Errorf("cache miss")

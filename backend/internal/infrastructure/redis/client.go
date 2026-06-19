package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const (
	keyDBQueries = "stats:db_queries"
)

type Client struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewClient(addr, password string, ttlSeconds int) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("connect redis: %w", err)
	}
	return &Client{rdb: rdb, ttl: time.Duration(ttlSeconds) * time.Second}, nil
}

func (c *Client) Raw() *redis.Client {
	return c.rdb
}

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) Get(ctx context.Context, key string, dest interface{}) (bool, error) {
	val, err := c.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return false, err
	}
	return true, nil
}

func (c *Client) Set(ctx context.Context, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, data, c.ttl).Err()
}

func (c *Client) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return c.rdb.Del(ctx, keys...).Err()
}

func (c *Client) DeleteByPattern(ctx context.Context, pattern string) error {
	iter := c.rdb.Scan(ctx, 0, pattern, 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.rdb.Del(ctx, keys...).Err()
	}
	return nil
}

func (c *Client) GetDBQueryCount(ctx context.Context) (int64, error) {
	val, err := c.rdb.Get(ctx, keyDBQueries).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return val, err
}

func (c *Client) IncrCacheHit(ctx context.Context) {
	_ = c.rdb.Incr(ctx, "stats:cache_hits").Err()
}

func (c *Client) IncrCacheMiss(ctx context.Context) {
	_ = c.rdb.Incr(ctx, "stats:cache_misses").Err()
}

func CacheKey(prefix string, parts ...interface{}) string {
	key := "cache:" + prefix
	for _, p := range parts {
		key += fmt.Sprintf(":%v", p)
	}
	return key
}

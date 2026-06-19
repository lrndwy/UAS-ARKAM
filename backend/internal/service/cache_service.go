package service

import (
	"context"
	"encoding/json"

	redisinfra "github.com/uas-arkam/infrastructure-monitoring/internal/infrastructure/redis"
)

type CacheService struct {
	redis *redisinfra.Client
}

func NewCacheService(redis *redisinfra.Client) *CacheService {
	return &CacheService{redis: redis}
}

func (s *CacheService) GetOrLoad(ctx context.Context, key string, dest interface{}, loader func() (interface{}, error)) (hit bool, err error) {
	found, err := s.redis.Get(ctx, key, dest)
	if err != nil {
		return false, err
	}
	if found {
		s.redis.IncrCacheHit(ctx)
		return true, nil
	}

	s.redis.IncrCacheMiss(ctx)
	data, err := loader()
	if err != nil {
		return false, err
	}

	// Copy loaded data into dest via JSON round-trip
	bytes, err := json.Marshal(data)
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal(bytes, dest); err != nil {
		return false, err
	}

	if err := s.redis.Set(ctx, key, data); err != nil {
		return false, err
	}
	return false, nil
}

func (s *CacheService) Invalidate(ctx context.Context, keys ...string) {
	_ = s.redis.Delete(ctx, keys...)
}

func (s *CacheService) InvalidatePattern(ctx context.Context, pattern string) {
	_ = s.redis.DeleteByPattern(ctx, pattern)
}

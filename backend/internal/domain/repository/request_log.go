package repository

import (
	"context"

	"github.com/uas-arkam/infrastructure-monitoring/internal/domain/entity"
)

type RequestLogRepository interface {
	Create(ctx context.Context, log *entity.RequestLog) error
	Count(ctx context.Context) (int64, error)
	RequestDistribution(ctx context.Context) ([]ServerRequestCount, error)
	RequestsPerHour(ctx context.Context, hours int) ([]HourlyRequestCount, error)
	CacheAnalytics(ctx context.Context) ([]CacheStatusCount, error)
}

type ServerRequestCount struct {
	ServerName string `json:"server_name"`
	Count      int64  `json:"count"`
}

type HourlyRequestCount struct {
	Hour  string `json:"hour"`
	Count int64  `json:"count"`
}

type CacheStatusCount struct {
	CacheStatus string `json:"cache_status"`
	Count       int64  `json:"count"`
}
